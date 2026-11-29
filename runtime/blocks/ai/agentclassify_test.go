package ai

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/juancavallotti/octo/runtime/core"
	"github.com/juancavallotti/octo/runtime/types"
)

// classifierAgentConfig builds an agent whose user memory is kept by the
// classifier, reporting to an events path.
func classifierAgentConfig(mode string, path *types.FlowConfig) types.BlockConfig {
	cfg := storeAgentConfig("support")
	cfg.Settings["userId"] = `"alice"`
	cfg.Settings["userMemory"] = mode
	cfg.Settings["events"] = path
	// thread_title is left out: naming the conversation happens after done and is
	// not what these tests are about.
	cfg.Settings["emit"] = []string{
		eventTurnStart, eventTurnEnd, eventMemoryStart, eventMemory, eventMemoryEnd, eventDone,
	}
	return cfg
}

// classifyingLLM answers the agent's turns and the classifier's calls from two
// scripts. The classifier now runs alongside the agent, so one script consumed in
// call order would hand each side the other's answers depending on who asked
// first.
type classifyingLLM struct {
	mu         sync.Mutex
	agent      scriptedLLM
	classifier scriptedLLM
}

func (c *classifyingLLM) Start(context.Context, types.ConnectorConfig) error { return nil }
func (c *classifyingLLM) Stop(context.Context) error                         { return nil }
func (c *classifyingLLM) Complete(ctx context.Context, req core.LLMRequest) (*core.LLMResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if req.ToolChoice.Name == recordMemoriesToolName {
		return c.classifier.Complete(ctx, req)
	}
	return c.agent.Complete(ctx, req)
}

// runClassifierAgent runs cfg once over a scripted model against a fresh store
// seeded with known, and returns what the model was sent, what is stored after,
// and what the events path saw.
func runClassifierAgent(
	t *testing.T, cfg types.BlockConfig, known map[string]string, agent, classifier []*core.LLMResponse,
) (*classifyingLLM, []core.UserMemory, []map[string]any) {
	t.Helper()
	var seen []any
	var events []map[string]any
	conn := &classifyingLLM{
		agent:      scriptedLLM{responses: agent},
		classifier: scriptedLLM{responses: classifier},
	}
	block := mustBuildAI(t, eventsRegistry(&seen, &events), depsLLM(conn), cfg)
	ctx, mem, _ := withFakeMemory(context.Background())
	ref := core.MemoryRef{AgentID: "support", UserID: "alice"}
	for name, value := range known {
		if _, err := mem.PutMemory(ctx, ref, name, value, 0); err != nil {
			t.Fatalf("seed memory: %v", err)
		}
	}
	if _, err := block.Process(ctx, aiMessage(t)); err != nil {
		t.Fatalf("process: %v", err)
	}
	stored, err := mem.Memories(ctx, ref)
	if err != nil {
		t.Fatalf("read memories: %v", err)
	}
	return conn, stored, events
}

// storedValues reduces memories to name → value.
func storedValues(memories []core.UserMemory) map[string]string {
	out := make(map[string]string, len(memories))
	for _, m := range memories {
		out[m.Name] = m.Value
	}
	return out
}

func TestMemoryClassifierAppliesOperations(t *testing.T) {
	path := eventsPath(nil)
	conn, stored, events := runClassifierAgent(t, classifierAgentConfig("classifier", &path),
		map[string]string{"city": "Lives in Lisbon.", "pet": "Has a cat named Miso."},
		[]*core.LLMResponse{endTurnResp("Noted.")},
		[]*core.LLMResponse{toolCallResp(recordMemoriesToolName, `{"operations":[`+
			`{"op":"add","name":"diet","value":"Is vegetarian.","reason":"stated"},`+
			`{"op":"update","name":"city","value":"Lives in Porto.","reason":"moved"},`+
			`{"op":"delete","name":"pet","reason":"retracted"}]}`)},
	)

	want := map[string]string{"city": "Lives in Porto.", "diet": "Is vegetarian."}
	if got := storedValues(stored); !reflect.DeepEqual(got, want) {
		t.Fatalf("stored = %v, want %v", got, want)
	}

	if len(conn.agent.calls) != 1 || len(conn.classifier.calls) != 1 {
		t.Fatalf("want one agent turn and one classifier call, got %d and %d",
			len(conn.agent.calls), len(conn.classifier.calls))
	}
	classify := conn.classifier.calls[0]
	if classify.System != defaultClassifierPrompt {
		t.Error("with no prompt configured the classifier should run on the default policy")
	}
	if classify.ToolChoice.Mode != core.LLMToolChoiceTool || classify.ToolChoice.Name != recordMemoriesToolName {
		t.Errorf("tool choice = %+v, want the record tool forced", classify.ToolChoice)
	}
	input := classify.Messages[0].Text
	for _, part := range []string{"- city: Lives in Lisbon.", "Newest message from the person:"} {
		if !strings.Contains(input, part) {
			t.Errorf("classifier input is missing %q:\n%s", part, input)
		}
	}

	wantTypes := []string{
		"turn_start", "turn_end", "memory_start", "memory", "memory", "memory", "memory_end", "done",
	}
	if got := eventTypes(events); !reflect.DeepEqual(got, wantTypes) {
		t.Fatalf("event types = %v, want %v", got, wantTypes)
	}
	if events[4]["action"] != memoryUpdated || events[4]["source"] != memorySourceClassifier {
		t.Errorf("update event = %+v, want an update from the classifier", events[4])
	}
	if events[6]["count"] != 3 {
		t.Errorf("memory_end count = %v, want 3", events[6]["count"])
	}
}

// TestMemoryClassifierFailureKeepsTheAnswer pins that a classifier answering out
// of shape costs the memory and nothing else.
func TestMemoryClassifierFailureKeepsTheAnswer(t *testing.T) {
	path := eventsPath(nil)
	_, stored, events := runClassifierAgent(t, classifierAgentConfig("classifier", &path), nil,
		[]*core.LLMResponse{endTurnResp("Noted.")},
		[]*core.LLMResponse{endTurnResp("I would rather chat than call a tool.")},
	)
	if len(stored) != 0 {
		t.Errorf("nothing should be kept from a failed classification, got %v", stored)
	}
	last := events[len(events)-1]
	if last["type"] != eventDone || last["text"] != "Noted." {
		t.Errorf("last event = %+v, want done with the agent's answer", last)
	}
	if end := events[len(events)-2]; end["type"] != eventMemoryEnd || end["count"] != 0 {
		t.Errorf("memory_end = %+v, want one that kept nothing", end)
	}
}

func TestMemoryClassifierCustomPrompt(t *testing.T) {
	path := eventsPath(nil)
	cfg := classifierAgentConfig("both", &path)
	cfg.Settings["memoryClassifierPrompt"] = "Keep only food preferences."
	conn, _, _ := runClassifierAgent(t, cfg, nil,
		[]*core.LLMResponse{endTurnResp("Noted.")},
		[]*core.LLMResponse{toolCallResp(recordMemoriesToolName, `{"operations":[]}`)},
	)
	if got := conn.classifier.calls[0].System; got != "Keep only food preferences." {
		t.Errorf("classifier system prompt = %q, want the configured policy", got)
	}
}

// TestMemoryClassifierModeHandsOnlySearch pins who writes: under the classifier
// the model can look memories up but not keep them.
func TestMemoryClassifierModeHandsOnlySearch(t *testing.T) {
	cases := map[string][]string{
		"tools":      {rememberToolName, forgetToolName, searchMemoryToolName},
		"classifier": {searchMemoryToolName},
		"both":       {rememberToolName, forgetToolName, searchMemoryToolName},
	}
	for mode, want := range cases {
		t.Run(mode, func(t *testing.T) {
			path := eventsPath(nil)
			conn, _, _ := runClassifierAgent(t, classifierAgentConfig(mode, &path), nil,
				[]*core.LLMResponse{endTurnResp("Noted.")},
				[]*core.LLMResponse{toolCallResp(recordMemoriesToolName, `{"operations":[]}`)},
			)
			var got []string
			for _, tool := range conn.agent.calls[0].Tools {
				switch tool.Name {
				case rememberToolName, forgetToolName, searchMemoryToolName:
					got = append(got, tool.Name)
				}
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("memory tools = %v, want %v", got, want)
			}
		})
	}
}

// TestMemoryToolsModeDoesNotClassify pins that tools alone makes no extra call.
func TestMemoryToolsModeDoesNotClassify(t *testing.T) {
	path := eventsPath(nil)
	conn, _, events := runClassifierAgent(t, classifierAgentConfig("tools", &path), nil,
		[]*core.LLMResponse{endTurnResp("Noted.")}, nil)
	if len(conn.classifier.calls) != 0 {
		t.Errorf("want no classifier call, got %d", len(conn.classifier.calls))
	}
	for _, e := range events {
		if e["type"] == eventMemoryStart {
			t.Error("tools mode must not run the classifier")
		}
	}
}

// TestMemoryClassifierInputIsBounded pins that a long memory costs the classifier
// what it costs the preamble and no more.
func TestMemoryClassifierInputIsBounded(t *testing.T) {
	known := make([]core.UserMemory, preambleMaxMemories+20)
	for i := range known {
		known[i] = core.UserMemory{Name: fmt.Sprintf("fact-%03d", i), Value: strings.Repeat("x", 400)}
	}
	input := classifierInput(known, nil, "hello")
	if len(input) > preambleMaxChars+1024 {
		t.Errorf("classifier input is %d bytes, want it within the preamble budget", len(input))
	}
	if !strings.Contains(input, "more are kept and not shown") {
		t.Error("the classifier should be told that some kept facts were left out")
	}
}

// overlappingLLM holds the agent's first turn until the classifier has been
// called, so the run only finishes if classification started while the agent was
// still working rather than after it.
type overlappingLLM struct {
	classifyingLLM
	classified chan struct{}
	once       sync.Once
}

func (o *overlappingLLM) Complete(ctx context.Context, req core.LLMRequest) (*core.LLMResponse, error) {
	if req.ToolChoice.Name == recordMemoriesToolName {
		o.once.Do(func() { close(o.classified) })
		return o.classifyingLLM.Complete(ctx, req)
	}
	select {
	case <-o.classified:
	case <-time.After(5 * time.Second):
		return nil, errors.New("the classifier never started while the agent was working")
	}
	return o.classifyingLLM.Complete(ctx, req)
}

func TestMemoryClassifierRunsAlongsideTheAgent(t *testing.T) {
	path := eventsPath(nil)
	var seen []any
	var events []map[string]any
	conn := &overlappingLLM{classified: make(chan struct{})}
	conn.agent.responses = []*core.LLMResponse{endTurnResp("Noted.")}
	conn.classifier.responses = []*core.LLMResponse{toolCallResp(recordMemoriesToolName,
		`{"operations":[{"op":"add","name":"diet","value":"Is vegetarian."}]}`)}
	block := mustBuildAI(t, eventsRegistry(&seen, &events), depsLLM(conn), classifierAgentConfig("classifier", &path))
	ctx, mem, _ := withFakeMemory(context.Background())
	if _, err := block.Process(ctx, aiMessage(t)); err != nil {
		t.Fatalf("process: %v", err)
	}
	stored, _ := mem.Memories(ctx, core.MemoryRef{AgentID: "support", UserID: "alice"})
	if len(stored) != 1 {
		t.Fatalf("want the overlapped classification applied, got %v", stored)
	}
}

// TestMemoryClassifierClassifiesAFollowUp pins that a message handed to the run
// in flight is classified on its own, and that both messages' decisions are
// applied in the order the messages arrived.
func TestMemoryClassifierClassifiesAFollowUp(t *testing.T) {
	ctx, mem, _ := withFakeMemory(context.Background())
	var seen []any
	conn := &classifyingLLM{}
	conn.agent.responses = []*core.LLMResponse{toolCallResp("lookup", `{"q":"x"}`), endTurnResp("done")}
	conn.classifier.repeat = toolCallResp(recordMemoriesToolName,
		`{"operations":[{"op":"add","name":"city","value":"Lives somewhere."}]}`)

	cfg := steerableAgentConfig()
	cfg.Settings["agentId"] = "support"
	cfg.Settings["userId"] = `"alice"`
	cfg.Settings["userMemory"] = "classifier"
	var block core.MessageProcessor
	once := false
	reg := reentrantRegistry(&seen, func() {
		if !once {
			once = true
			_, _ = block.Process(ctx, steerMessage(t, "I moved to Porto"))
		}
	})
	block = mustBuildAI(t, reg, depsLLM(conn), cfg)
	if _, err := block.Process(ctx, steerMessage(t, "I live in Lisbon")); err != nil {
		t.Fatalf("process: %v", err)
	}

	if len(conn.classifier.calls) != 2 {
		t.Fatalf("want the opening and the follow-up classified, got %d calls", len(conn.classifier.calls))
	}
	said := make([]string, 0, len(conn.classifier.calls))
	for _, call := range conn.classifier.calls {
		_, message, _ := strings.Cut(call.Messages[0].Text, "Newest message from the person:")
		said = append(said, message)
	}
	joined := strings.Join(said, "|")
	if !strings.Contains(joined, "I live in Lisbon") || !strings.Contains(joined, "I moved to Porto") {
		t.Errorf("each message should be classified on its own, got %q", joined)
	}
	if stored, _ := mem.Memories(ctx, core.MemoryRef{AgentID: "support", UserID: "alice"}); len(stored) != 1 {
		t.Errorf("want both decisions applied to one fact, got %v", stored)
	}
}

// TestMemoryClassifierDiscardsAnUnansweredRun pins that a run that never answers
// keeps nothing, even though its classification already came back.
func TestMemoryClassifierDiscardsAnUnansweredRun(t *testing.T) {
	path := eventsPath(nil)
	var seen []any
	var events []map[string]any
	conn := &classifyingLLM{}
	conn.agent.responses = []*core.LLMResponse{{StopReason: core.LLMStopRefusal}}
	conn.classifier.responses = []*core.LLMResponse{toolCallResp(recordMemoriesToolName,
		`{"operations":[{"op":"add","name":"diet","value":"Is vegetarian."}]}`)}
	block := mustBuildAI(t, eventsRegistry(&seen, &events), depsLLM(conn), classifierAgentConfig("classifier", &path))
	ctx, mem, _ := withFakeMemory(context.Background())
	// A refusal with no guardrail is an error; what matters is what it kept.
	_, _ = block.Process(ctx, aiMessage(t))
	if stored, _ := mem.Memories(ctx, core.MemoryRef{AgentID: "support", UserID: "alice"}); len(stored) != 0 {
		t.Errorf("a refused run should keep nothing, got %v", stored)
	}
}

// TestMemoryClassifierRejectsAnAnswerOutOfContract pins all or nothing: one bad
// operation keeps the good ones before it from being applied.
func TestMemoryClassifierRejectsAnAnswerOutOfContract(t *testing.T) {
	path := eventsPath(nil)
	_, stored, _ := runClassifierAgent(t, classifierAgentConfig("classifier", &path),
		map[string]string{"city": "Lives in Lisbon."},
		[]*core.LLMResponse{endTurnResp("Noted.")},
		[]*core.LLMResponse{toolCallResp(recordMemoriesToolName, `{"operations":[`+
			`{"op":"delete","name":"city"},{"op":"merge","name":"city","value":"x"}]}`)},
	)
	if got := storedValues(stored); got["city"] != "Lives in Lisbon." {
		t.Errorf("stored = %v, want nothing applied from an answer out of contract", got)
	}
}
