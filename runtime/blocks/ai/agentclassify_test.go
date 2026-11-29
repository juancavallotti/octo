package ai

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"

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

// runClassifierAgent runs cfg once over a scripted model against a fresh store
// seeded with known, and returns what the model was sent, what is stored after,
// and what the events path saw.
func runClassifierAgent(
	t *testing.T, cfg types.BlockConfig, known map[string]string, resps ...*core.LLMResponse,
) (*scriptedLLM, []core.UserMemory, []map[string]any) {
	t.Helper()
	var seen []any
	var events []map[string]any
	conn := &scriptedLLM{responses: resps}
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
		endTurnResp("Noted."),
		toolCallResp(recordMemoriesToolName, `{"operations":[`+
			`{"op":"add","name":"diet","value":"Is vegetarian.","reason":"stated"},`+
			`{"op":"update","name":"city","value":"Lives in Porto.","reason":"moved"},`+
			`{"op":"delete","name":"pet","reason":"retracted"}]}`),
	)

	want := map[string]string{"city": "Lives in Porto.", "diet": "Is vegetarian."}
	if got := storedValues(stored); !reflect.DeepEqual(got, want) {
		t.Fatalf("stored = %v, want %v", got, want)
	}

	if len(conn.calls) != 2 {
		t.Fatalf("want the agent's turn and one classifier call, got %d calls", len(conn.calls))
	}
	classify := conn.calls[1]
	if classify.System != defaultClassifierPrompt {
		t.Error("with no prompt configured the classifier should run on the default policy")
	}
	if classify.ToolChoice.Mode != core.LLMToolChoiceTool || classify.ToolChoice.Name != recordMemoriesToolName {
		t.Errorf("tool choice = %+v, want the record tool forced", classify.ToolChoice)
	}
	input := classify.Messages[0].Text
	for _, part := range []string{"- city: Lives in Lisbon.", "Newest exchange:", "assistant: Noted."} {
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
		endTurnResp("Noted."),
		endTurnResp("I would rather chat than call a tool."),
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
		endTurnResp("Noted."),
		toolCallResp(recordMemoriesToolName, `{"operations":[]}`),
	)
	if got := conn.calls[1].System; got != "Keep only food preferences." {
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
				endTurnResp("Noted."),
				toolCallResp(recordMemoriesToolName, `{"operations":[]}`),
			)
			var got []string
			for _, tool := range conn.calls[0].Tools {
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
	conn, _, events := runClassifierAgent(t, classifierAgentConfig("tools", &path), nil, endTurnResp("Noted."))
	if len(conn.calls) != 1 {
		t.Errorf("want only the agent's turn, got %d calls", len(conn.calls))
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
	input := classifierInput(known, nil, "hello", "hi")
	if len(input) > preambleMaxChars+1024 {
		t.Errorf("classifier input is %d bytes, want it within the preamble budget", len(input))
	}
	if !strings.Contains(input, "more are kept and not shown") {
		t.Error("the classifier should be told that some kept facts were left out")
	}
}
