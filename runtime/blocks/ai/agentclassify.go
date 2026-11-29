// The memory classifier: a model call after a finished exchange that decides
// what about the person is worth keeping, instead of leaving it to the agent.
package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/juancavallotti/octo/runtime/core"
	"github.com/juancavallotti/octo/runtime/types"
)

// purposeMemoryClassification marks the classifier's model call in the trace:
// billed to the agent's block, but not one of the turns its loop took.
const purposeMemoryClassification = "memory-classification"

// The classifier is bracketed in events like compaction is, because it is a model
// call the answer has to wait for, and a panel that has finished streaming the
// answer would otherwise show a stall it cannot explain.
const (
	eventMemoryStart = "memory_start"
	eventMemoryEnd   = "memory_end"
)

// classifierContextTurns bounds the earlier conversation the classifier is shown.
// It is there to resolve what the new exchange refers to, not to be mined again:
// every earlier exchange already went through the classifier on its own run.
const classifierContextTurns = 10

// recordMemoriesToolName is the tool the classifier is forced to answer through.
// A forced call is the one structured-output channel every connector supports.
const recordMemoriesToolName = "record_memories"

// The operations the classifier may ask for. There is no explicit no-op: an
// empty list is the answer most exchanges deserve.
const (
	classifierAdd    = "add"
	classifierUpdate = "update"
	classifierDelete = "delete"
)

// defaultClassifierPrompt is the policy when the author gives none.
//
// It follows two lines of work on agent memory. Mem0 (arXiv 2504.19413) extracts
// salient facts from the newest exchange, reading recent turns only as context, and
// reconciles each against what is already stored as add, update, delete or nothing.
// A-MAC (arXiv 2603.04549) found that the strongest signal for admitting a memory
// is whether the information is durable rather than transient, followed by whether
// it is useful later, supported by what was actually said, and new.
//
//nolint:lll // prose the model reads; hard-wrapping it would change what it reads
const defaultClassifierPrompt = `You maintain long-term memory about one person for an assistant that talks to them across many conversations. You are shown the facts already kept about them, some earlier conversation for context, and the newest exchange. Decide what, if anything, from the newest exchange should change what is kept.

Keep a fact only when all of these hold:
- It is about the person: who they are, what they prefer or dislike, constraints they live under, people and things that matter to them, ongoing projects and goals, commitments and dates.
- It stays true beyond this conversation. A standing preference is durable; a passing mood, a one-off request or the details of the task at hand are not.
- The person said it or plainly confirmed it. Something only the assistant said, suggested or inferred is not a fact about them.
- It is not already kept, in the same or other words.

Never keep greetings, thanks or small talk, and never keep a password, key, token, card number or any other secret, even if the person asks.

How to write each fact:
- One fact per entry, self-contained, readable with no conversation around it. Replace pronouns with what they refer to and relative dates ("tomorrow", "last week") with the date, when the exchange gives it.
- name is a short kebab-case handle naming the subject, such as "diet" or "partner-name". Reuse the existing name when the fact is about the same subject.
- value is the fact in one sentence.

How to change what is kept:
- add: a new fact.
- update: the newest exchange corrects or refines a kept fact. Use that fact's name and give the whole new value.
- delete: the person retracts a kept fact or asks for it to be forgotten, or it is plainly no longer true and nothing replaces it.

Most exchanges change nothing. Answer with an empty list rather than keeping something weak.`

// recordMemoriesTool is the shape the classifier answers in.
func recordMemoriesTool() core.LLMTool {
	return core.LLMTool{
		Name:        recordMemoriesToolName,
		Description: "Record the changes to what is kept about the person. Pass an empty list when nothing should change.",
		InputSchema: json.RawMessage(`{"type":"object","properties":{"operations":{"type":"array","items":{` +
			`"type":"object","properties":{` +
			`"op":{"type":"string","enum":["add","update","delete"]},` +
			`"name":{"type":"string","description":"Short kebab-case handle for the fact."},` +
			`"value":{"type":"string","description":"The fact in one sentence. Omit for delete."},` +
			`"reason":{"type":"string","description":"Why this change, in a few words."}},` +
			`"required":["op","name"]}}},"required":["operations"]}`),
	}
}

// classifierOperation is one change the classifier asked for.
type classifierOperation struct {
	Op     string `json:"op"`
	Name   string `json:"name"`
	Value  string `json:"value"`
	Reason string `json:"reason"`
}

// classifyMemory runs the classifier over the exchange this run just finished and
// applies what it decides through the same write path the tools use.
//
// Nothing it does can fail the run. The answer is already final, and a person
// does not lose an answer because a fact about them could not be kept: a failure
// is logged, reported as a memory_end that kept nothing, and the run goes on.
func (a *aiAgent) classifyMemory(
	ctx context.Context, msg *types.Message, sess *memorySession,
	messages []core.LLMMessage, answer string, iter int,
) {
	if !a.userMemory.classifies() || !sess.active() || sess.ref.UserID == "" {
		return
	}
	ctx, done := context.WithTimeout(ctx, memorySaveTimeout)
	defer done()
	a.report(ctx, msg, iter, eventMemoryStart, map[string]any{})
	kept := 0
	defer func() { a.report(ctx, msg, iter, eventMemoryEnd, map[string]any{"count": kept}) }()

	known, err := sess.store.Memories(sess.with(ctx), sess.ref)
	if err != nil {
		slog.Warn("ai-agent classifier could not read user memory", "block", a.name, "error", err)
		return
	}
	resp, err := a.caller.complete(ctx, msg, core.LLMRequest{
		System:     a.classifierPrompt,
		Messages:   []core.LLMMessage{{Role: core.LLMRoleUser, Text: classifierInput(known, messages, sess.opening, answer)}},
		Tools:      []core.LLMTool{recordMemoriesTool()},
		ToolChoice: core.LLMToolChoice{Mode: core.LLMToolChoiceTool, Name: recordMemoriesToolName},
	}, turnLabel{purpose: purposeMemoryClassification})
	if err != nil {
		slog.Warn("ai-agent memory classifier failed", "block", a.name, "error", err)
		return
	}
	ops, err := classifierOperations(resp)
	if err != nil {
		slog.Warn("ai-agent memory classifier answered out of shape", "block", a.name, "error", err)
		return
	}
	for _, op := range ops {
		if a.applyClassified(ctx, msg, sess, iter, op) {
			kept++
		}
	}
}

// applyClassified applies one operation and says whether it changed anything.
// add and update are one write: keep replaces by name, so the difference is only
// in what the classifier meant, and the event reports what actually happened.
func (a *aiAgent) applyClassified(
	ctx context.Context, msg *types.Message, sess *memorySession, iter int, op classifierOperation,
) bool {
	var err error
	switch op.Op {
	case classifierAdd, classifierUpdate:
		err = sess.keep(ctx, msg, iter, memorySourceClassifier, op.Name, op.Value)
	case classifierDelete:
		err = sess.drop(ctx, msg, iter, memorySourceClassifier, op.Name)
	default:
		err = fmt.Errorf("unknown operation %q", op.Op)
	}
	if err != nil {
		slog.Warn("ai-agent could not apply a classified memory",
			"block", a.name, "op", op.Op, "name", op.Name, "error", err)
		return false
	}
	return true
}

// classifierOperations reads the forced tool call out of the classifier's answer.
func classifierOperations(resp *core.LLMResponse) ([]classifierOperation, error) {
	for _, call := range resp.ToolCalls {
		if call.Name != recordMemoriesToolName {
			continue
		}
		var args struct {
			Operations []classifierOperation `json:"operations"`
		}
		if err := json.Unmarshal(call.Input, &args); err != nil {
			return nil, fmt.Errorf("%s arguments: %w", recordMemoriesToolName, err)
		}
		return args.Operations, nil
	}
	return nil, fmt.Errorf("no %s call in the answer", recordMemoriesToolName)
}

// classifierInput lays out what the classifier reads: what is already kept, the
// conversation before this run as context, and this run's exchange as the thing
// to judge. The run's exchange is everything the person said since the opening —
// a follow-up signalled mid-run included — and the final answer.
func classifierInput(known []core.UserMemory, messages []core.LLMMessage, opening, answer string) string {
	start := openingIndex(messages, opening)
	var b strings.Builder
	b.WriteString("Facts already kept:\n")
	if len(known) == 0 {
		b.WriteString("(none)\n")
	}
	// Bounded exactly as the preamble is, so the classifier reconciles against the
	// facts the agent itself is shown and a person with a long memory cannot push
	// every later classification past the model's window.
	if shown := writeMemoryList(&b, known); shown < len(known) {
		fmt.Fprintf(&b, "(%d more are kept and not shown.)\n", len(known)-shown)
	}
	earlier := textTurns(messages[:start])
	if len(earlier) > classifierContextTurns {
		earlier = earlier[len(earlier)-classifierContextTurns:]
	}
	if len(earlier) > 0 {
		b.WriteString("\nEarlier conversation, for context only:\n")
		b.WriteString(strings.Join(earlier, ""))
	}
	b.WriteString("\nNewest exchange:\n")
	b.WriteString(strings.Join(newestExchange(messages[start:], opening, answer), ""))
	return b.String()
}

// openingIndex finds where this run's exchange starts: the last user turn that is
// the opening. A transcript that does not carry it starts the exchange at its end.
func openingIndex(messages []core.LLMMessage, opening string) int {
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role == core.LLMRoleUser && messages[i].Text == opening {
			return i
		}
	}
	return len(messages)
}

// newestExchange renders this run's turns. The final answer is usually already
// the last of them; it is added only when the transcript stops short of it.
func newestExchange(run []core.LLMMessage, opening, answer string) []string {
	now := textTurns(run)
	if len(now) == 0 && opening != "" {
		now = []string{"user: " + opening + "\n"}
	}
	if last := "assistant: " + answer + "\n"; answer != "" && (len(now) == 0 || now[len(now)-1] != last) {
		now = append(now, last)
	}
	return now
}

// textTurns renders the user and assistant text of a stretch of conversation.
// Tool traffic is left out: it is the assistant's working, not anything the person
// said, and it is where most of a transcript's bulk is.
func textTurns(messages []core.LLMMessage) []string {
	var out []string
	for i := range messages {
		m := messages[i]
		if m.Text == "" || (m.Role != core.LLMRoleUser && m.Role != core.LLMRoleAssistant) {
			continue
		}
		out = append(out, fmt.Sprintf("%s: %s\n", m.Role, m.Text))
	}
	return out
}
