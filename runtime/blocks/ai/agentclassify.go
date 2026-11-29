// The memory classifier: a model call per message the person sends that decides
// what about them is worth keeping, instead of leaving it to the agent. Each call
// runs alongside the agent's own turns and is applied when the run answers.
package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"sync"

	"github.com/juancavallotti/octo/runtime/core"
	"github.com/juancavallotti/octo/runtime/types"
)

// purposeMemoryClassification marks the classifier's model call in the trace:
// billed to the agent's block, but not one of the turns its loop took.
const purposeMemoryClassification = "memory-classification"

// The classifier's results are bracketed in events like compaction is: the join
// can still wait on a call that has not come back, and a panel that has finished
// streaming the answer would otherwise show a stall it cannot explain.
const (
	eventMemoryStart = "memory_start"
	eventMemoryEnd   = "memory_end"
)

// classifierContextTurns bounds the earlier conversation the classifier is shown.
// It is there to resolve what the new message refers to — and to show what an
// answer like "yes, that's right" confirms — not to be mined again: every earlier
// message already went through the classifier when it arrived.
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
// salient facts from the newest message, reading recent turns only as context, and
// reconciles each against what is already stored as add, update, delete or nothing.
// A-MAC (arXiv 2603.04549) found that the strongest signal for admitting a memory
// is whether the information is durable rather than transient, followed by whether
// it is useful later, supported by what was actually said, and new.
//
//nolint:lll // prose the model reads; hard-wrapping it would change what it reads
const defaultClassifierPrompt = `You maintain long-term memory about one person for an assistant that talks to them across many conversations. You are shown the facts already kept about them, some earlier conversation for context, and the newest message from them. Decide what, if anything, in that message should change what is kept.

Keep a fact only when all of these hold:
- It is about the person: who they are, what they prefer or dislike, constraints they live under, people and things that matter to them, ongoing projects and goals, commitments and dates.
- It stays true beyond this conversation. A standing preference is durable; a passing mood, a one-off request or the details of the task at hand are not.
- The person said it or plainly confirmed it. A confirmation answers something the assistant said earlier in the conversation; something only the assistant said, suggested or inferred is not a fact about them.
- It is not already kept, in the same or other words.

Never keep greetings, thanks or small talk, and never keep a password, key, token, card number or any other secret, even if the person asks.

How to write each fact:
- One fact per entry, self-contained, readable with no conversation around it. Replace pronouns with what they refer to and relative dates ("tomorrow", "last week") with the date, when the conversation gives it.
- name is a short kebab-case handle naming the subject, such as "diet" or "partner-name". Reuse the existing name when the fact is about the same subject.
- value is the fact in one sentence.

How to change what is kept:
- add: a new fact.
- update: the newest message corrects or refines a kept fact. Use that fact's name and give the whole new value.
- delete: the person retracts a kept fact or asks for it to be forgotten, or it is plainly no longer true and nothing replaces it.

Most messages change nothing. Answer with an empty list rather than keeping something weak.`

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

// classifierRun is one run's classifications in flight: one per message the
// person sent, started when the message arrived and applied when the run answers.
//
// The forks only compute. Writing and reporting stay on the run's own goroutine,
// in the join, so the store sees writes in the order the messages arrived, the
// events path is never called from two goroutines at once, and a run that never
// answers writes nothing.
type classifierRun struct {
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
	mu     sync.Mutex
	// ops holds each fork's operations at the index of the message it read.
	ops [][]classifierOperation
}

// startClassifier opens the run's classifications and forks the first, over the
// opening message, with the conversation before it as history. It does nothing
// for an agent that does not classify.
//
// The forks run on a context detached from the run's: a stop cancels the run, and
// it is stopClassifier — deferred by the run whatever way it ends — that cancels
// these, after the join has had its chance.
func (a *aiAgent) startClassifier(
	ctx context.Context, msg *types.Message, sess *memorySession, history []core.LLMMessage,
) {
	if !a.userMemory.classifies() || !sess.active() || sess.ref.UserID == "" {
		return
	}
	forkCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	sess.classifier = &classifierRun{ctx: forkCtx, cancel: cancel}
	a.forkClassification(msg, sess, history, sess.opening)
}

// stopClassifier cancels whatever is still in flight. After a join there is
// nothing left; on a run that never answered, the calls are abandoned and their
// results never applied.
func (s *memorySession) stopClassifier() {
	if s != nil && s.classifier != nil {
		s.classifier.cancel()
	}
}

// forkClassification starts classifying one message the person sent.
//
// What the fork reads is taken here, before it starts: the earlier conversation
// rendered to text and a clone of the message for the trace. The transcript and
// the message are the run's, and they keep changing while the fork runs.
func (a *aiAgent) forkClassification(
	msg *types.Message, sess *memorySession, history []core.LLMMessage, said string,
) {
	run := sess.classifier
	if run == nil || strings.TrimSpace(said) == "" {
		return
	}
	earlier := textTurns(history)
	if len(earlier) > classifierContextTurns {
		earlier = earlier[len(earlier)-classifierContextTurns:]
	}
	traced := msg.Clone()
	run.mu.Lock()
	slot := len(run.ops)
	run.ops = append(run.ops, nil)
	run.mu.Unlock()
	run.wg.Add(1)
	go func() {
		defer run.wg.Done()
		ops, err := a.classify(run.ctx, traced, sess, earlier, said)
		if err != nil {
			slog.Warn("ai-agent memory classifier failed", "block", a.name, "error", err)
			return
		}
		run.mu.Lock()
		run.ops[slot] = ops
		run.mu.Unlock()
	}()
}

// classify makes one classifier call and returns what it decided.
func (a *aiAgent) classify(
	ctx context.Context, msg *types.Message, sess *memorySession, earlier []string, said string,
) ([]classifierOperation, error) {
	ctx, done := context.WithTimeout(ctx, memorySaveTimeout)
	defer done()
	known, err := sess.store.Memories(sess.with(ctx), sess.ref)
	if err != nil {
		return nil, fmt.Errorf("read user memory: %w", err)
	}
	resp, err := a.caller.complete(ctx, msg, core.LLMRequest{
		System:     a.classifierPrompt,
		Messages:   []core.LLMMessage{{Role: core.LLMRoleUser, Text: classifierInput(known, earlier, said)}},
		Tools:      []core.LLMTool{recordMemoriesTool()},
		ToolChoice: core.LLMToolChoice{Mode: core.LLMToolChoiceTool, Name: recordMemoriesToolName},
	}, turnLabel{purpose: purposeMemoryClassification})
	if err != nil {
		return nil, err
	}
	return classifierOperations(resp)
}

// joinClassifications waits for the run's classifications and applies what they
// decided, in the order the messages arrived, through the same write path the
// tools use.
//
// Nothing here can fail the run. The answer is already final, and a person does
// not lose an answer because a fact about them could not be kept: a failed fork
// was logged where it failed and contributes nothing.
func (a *aiAgent) joinClassifications(ctx context.Context, msg *types.Message, sess *memorySession, iter int) {
	run := sess.classifier
	if run == nil {
		return
	}
	a.report(ctx, msg, iter, eventMemoryStart, map[string]any{})
	// Bounded without a timer of its own: every fork bounds its own call.
	run.wg.Wait()
	run.mu.Lock()
	batches := run.ops
	run.ops = nil
	run.mu.Unlock()
	kept := 0
	for _, ops := range batches {
		for _, op := range ops {
			if a.applyClassified(ctx, msg, sess, iter, op) {
				kept++
			}
		}
	}
	a.report(ctx, msg, iter, eventMemoryEnd, map[string]any{"count": kept})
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
	}
	if err != nil {
		slog.Warn("ai-agent could not apply a classified memory",
			"block", a.name, "op", op.Op, "name", op.Name, "error", err)
		return false
	}
	return true
}

// validate checks one operation against the contract the tool describes.
func (op classifierOperation) validate() error {
	if strings.TrimSpace(op.Name) == "" {
		return fmt.Errorf("a %q operation with no name", op.Op)
	}
	switch op.Op {
	case classifierAdd, classifierUpdate:
		if strings.TrimSpace(op.Value) == "" {
			return fmt.Errorf("%s %q with no value", op.Op, op.Name)
		}
	case classifierDelete:
	default:
		return fmt.Errorf("unknown operation %q", op.Op)
	}
	return nil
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
		// All or nothing: an operation outside the contract says the answer did not
		// follow it, and the rest of that answer is not to be trusted either.
		for _, op := range args.Operations {
			if err := op.validate(); err != nil {
				return nil, err
			}
		}
		return args.Operations, nil
	}
	return nil, fmt.Errorf("no %s call in the answer", recordMemoriesToolName)
}

// classifierInput lays out what the classifier reads: what is already kept, the
// conversation before the message as context, and the message itself as the
// thing to judge.
func classifierInput(known []core.UserMemory, earlier []string, said string) string {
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
	if len(earlier) > 0 {
		b.WriteString("\nEarlier conversation, for context only:\n")
		b.WriteString(strings.Join(earlier, ""))
	}
	b.WriteString("\nNewest message from the person:\n")
	b.WriteString(said)
	b.WriteString("\n")
	return b.String()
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
