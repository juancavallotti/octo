package ai

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/juancavallotti/octo/runtime/blocks/internal/observe"
	"github.com/juancavallotti/octo/runtime/core"
	"github.com/juancavallotti/octo/runtime/core/expr"
	"github.com/juancavallotti/octo/runtime/types"
)

// builder is the build-time context an AI block's configure steps share: the
// deps it was handed and the sub-flow seam positioned at the block.
type builder struct {
	deps  core.BlockDeps
	flows core.SubFlowBuilder
}

// newBuilder resolves the sub-flow seam once, so every step that builds a chain
// fails the same way on a block built outside the engine.
func newBuilder(deps core.BlockDeps) (*builder, error) {
	flows, err := core.SubFlowsOf(deps)
	if err != nil {
		return nil, err
	}
	return &builder{deps: deps, flows: flows}, nil
}

// logMaxLen caps prompt/response strings in debug logs so a long body or system
// prompt stays readable in the log stream.
const logMaxLen = 2000

// truncForLog shortens s for logging, marking where it was cut.
func truncForLog(s string) string {
	if len(s) > logMaxLen {
		return s[:logMaxLen] + "…(truncated)"
	}
	return s
}

// toolCallNames lists the tool names in a set of calls for concise logging.
func toolCallNames(calls []core.LLMToolCall) []string {
	names := make([]string, len(calls))
	for i, c := range calls {
		names[i] = c.Name
	}
	return names
}

// logModelCall traces an outgoing model request at debug: the component (kind +
// block name + connector), the message/tool counts, the tool choice, and the
// system prompt, so the prompt the model sees is visible with LOG_LEVEL=debug.
func logModelCall(kind, name, connector string, req core.LLMRequest) {
	slog.Debug(kind+" calling model",
		"block", name, "connector", connector,
		"messages", len(req.Messages), "tools", len(req.Tools),
		"toolChoice", req.ToolChoice.Mode, "system", truncForLog(req.System),
		"lastUser", truncForLog(lastUserText(req.Messages)))
}

// lastUserText returns the text of the most recent user message, for logging the
// concrete prompt (with error/body/variables context) the model is given.
func lastUserText(msgs []core.LLMMessage) string {
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].Role == core.LLMRoleUser {
			return msgs[i].Text
		}
	}
	return ""
}

// logModelResp traces a model reply at debug: the stop reason, any free text, and
// the names of the tools it chose to call.
func logModelResp(kind, name string, resp *core.LLMResponse) {
	slog.Debug(kind+" model replied",
		"block", name, "stop", resp.StopReason,
		"text", truncForLog(resp.Text), "toolCalls", toolCallNames(resp.ToolCalls))
}

// routeGuardrailSentinel is the route name the model selects to fall back to the
// guardrail (Default) path when it is not confident in any named route.
const routeGuardrailSentinel = "__guardrail__"

// The shapes an ai-agent can be told to answer in. JSON is the default because an
// agent's answer becomes the next block's body; text is for an agent whose answer
// a person reads, and leaves the format to the block's own prompt.
const (
	answerJSON = "json"
	answerText = "text"
)

// defaultRouterRounds caps how many inspection turns the router runs before it
// gives up and takes the guardrail. Each turn is one model call.
const defaultRouterRounds = 5

// aiRouter is a composite that asks an LLM to pick one of its named routes. The
// model is given read-only tools to inspect the message body and variables, plus
// a select_route tool that emits the decision. The guardrail (Default) flow is
// taken when the model is not confident or never decides.
type aiRouter struct {
	caller    *llmCaller
	system    string
	tools     []core.LLMTool
	routes    map[string]core.MessageProcessor
	guardrail core.MessageProcessor
	maxRounds int
	name      string
	connector string
}

// decodeRouter reads and checks an ai-router's settings.
func decodeRouter(raw types.Settings) (routerSettings, error) {
	var cfg routerSettings
	if err := raw.DecodeStrict(&cfg); err != nil {
		return cfg, err
	}
	if len(cfg.Routes) == 0 {
		return cfg, errors.New("ai-router block requires at least one route")
	}
	if strings.TrimSpace(cfg.Prompt) == "" {
		return cfg, errors.New("ai-router block requires a prompt")
	}
	return cfg, nil
}

//nolint:ireturn // a BlockFactory returns the MessageProcessor interface
func newAIRouter(raw types.Settings, deps core.BlockDeps) (core.MessageProcessor, error) {
	cfg, err := decodeRouter(raw)
	if err != nil {
		return nil, err
	}
	b, err := newBuilder(deps)
	if err != nil {
		return nil, err
	}

	caller, err := resolveLLM(blockKindAIRouter, cfg.Connector, deps)
	if err != nil {
		return nil, err
	}

	routes := make(map[string]core.MessageProcessor, len(cfg.Routes))
	names := make([]string, 0, len(cfg.Routes))
	for i := range cfg.Routes {
		route := cfg.Routes[i]
		if route.Name == "" {
			return nil, fmt.Errorf("ai-router route %d requires a name", i)
		}
		if route.Description == "" {
			return nil, fmt.Errorf("ai-router route %q requires a description", route.Name)
		}
		if _, dup := routes[route.Name]; dup {
			return nil, fmt.Errorf("ai-router route %q is defined more than once", route.Name)
		}
		// A route is addressed by its own name, which is required above.
		flow, flowErr := b.flows.Member(route.Name, i, types.FlowConfig{Process: route.Process})
		if flowErr != nil {
			return nil, fmt.Errorf("ai-router route %q: %w", route.Name, flowErr)
		}
		routes[route.Name] = flow
		names = append(names, route.Name)
	}

	block := &aiRouter{
		caller:    caller,
		system:    buildRouterSystem(cfg.Prompt, cfg.Routes, cfg.Guardrail),
		tools:     routerTools(names),
		routes:    routes,
		maxRounds: defaultRouterRounds,
		name:      deps.Address.Name,
		connector: cfg.Connector,
	}
	if cfg.Default != nil {
		guardrail, defErr := b.flows.Branch(core.BranchDefault, *cfg.Default)
		if defErr != nil {
			return nil, fmt.Errorf("ai-router default: %w", defErr)
		}
		block.guardrail = guardrail
	}
	return block, nil
}

// Process runs the inspection/decision loop, then dispatches to the chosen route
// or the guardrail.
func (r *aiRouter) Process(ctx context.Context, msg *types.Message) (*types.Message, error) {
	messages := []core.LLMMessage{{
		Role: core.LLMRoleUser,
		Text: "Decide which route to take for the current message. " +
			"Inspect the body and variables as needed, then call select_route.",
	}}

	for round := 0; round < r.maxRounds; round++ {
		req := core.LLMRequest{
			System:     r.system,
			Messages:   messages,
			Tools:      r.tools,
			ToolChoice: core.LLMToolChoice{Mode: core.LLMToolChoiceAny},
		}
		logModelCall(blockKindAIRouter, r.name, r.connector, req)
		resp, err := r.caller.complete(ctx, msg, req, turnLabel{iteration: round + 1})
		if err != nil {
			return nil, fmt.Errorf("ai-router: %w", err)
		}
		logModelResp(blockKindAIRouter, r.name, resp)
		messages = append(messages, resp.Raw)
		if len(resp.ToolCalls) == 0 {
			break // model produced no decision; fall back to the guardrail
		}

		results := make([]core.LLMToolResult, 0, len(resp.ToolCalls))
		for _, call := range resp.ToolCalls {
			if call.Name == "select_route" {
				return r.dispatch(ctx, routeFromCall(call), msg)
			}
			results = append(results, r.inspect(call, msg))
		}
		messages = append(messages, core.LLMMessage{Role: core.LLMRoleTool, ToolResults: results})
	}

	return r.dispatch(ctx, routeGuardrailSentinel, msg)
}

// dispatch runs the named route's flow, or the guardrail flow when the route is
// the guardrail sentinel or is unknown, or passes the message through when there
// is no guardrail (mirroring switch's nil-default behavior).
func (r *aiRouter) dispatch(ctx context.Context, route string, msg *types.Message) (*types.Message, error) {
	if flow, ok := r.routes[route]; ok {
		slog.Info("ai-router selected route", "block", r.name, "connector", r.connector, "route", route)
		return flow.Process(ctx, msg)
	}
	slog.Info("ai-router taking guardrail", "block", r.name, "connector", r.connector, "route", route)
	if r.guardrail != nil {
		return r.guardrail.Process(ctx, msg)
	}
	return msg, nil
}

// inspect serves a read-only inspection tool call against the message.
func (r *aiRouter) inspect(call core.LLMToolCall, msg *types.Message) core.LLMToolResult {
	slog.Debug("ai-router inspection tool", "block", r.name, "tool", call.Name, "input", truncForLog(string(call.Input)))
	switch call.Name {
	case "get_body":
		body, err := msg.BodyJSON()
		if err != nil {
			return errorResult(call, fmt.Sprintf("encode body: %v", err))
		}
		return core.LLMToolResult{ToolCallID: call.ID, Tool: call.Name, Content: string(body)}
	case "list_variables":
		return core.LLMToolResult{ToolCallID: call.ID, Tool: call.Name, Content: jsonStringArray(variableNames(msg))}
	case "get_variable":
		var args struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(call.Input, &args); err != nil {
			return errorResult(call, "invalid arguments")
		}
		value, ok := msg.Variables[args.Name]
		if !ok {
			return errorResult(call, fmt.Sprintf("variable %q is not set", args.Name))
		}
		encoded, err := json.Marshal(value)
		if err != nil {
			return errorResult(call, fmt.Sprintf("encode variable: %v", err))
		}
		return core.LLMToolResult{ToolCallID: call.ID, Tool: call.Name, Content: string(encoded)}
	default:
		return errorResult(call, fmt.Sprintf("unknown tool %q", call.Name))
	}
}

// routeFromCall extracts the chosen route name from a select_route tool call,
// defaulting to the guardrail sentinel when the arguments cannot be read.
func routeFromCall(call core.LLMToolCall) string {
	var args struct {
		Route string `json:"route"`
	}
	if err := json.Unmarshal(call.Input, &args); err != nil || args.Route == "" {
		return routeGuardrailSentinel
	}
	return args.Route
}

// defaultRetryAttempts caps how many times ai-retry re-runs its process chain
// after an LLM-driven revision before falling through to the error path.
const defaultRetryAttempts = 3

// reviseToolName is the tool the retry loop forces the model to call.
const reviseToolName = "revise_message"

// aiRetry is a composite that protects a process chain with an LLM-driven retry
// loop. When the chain fails, the model inspects the error (vars.error) and the
// message, revises the message, and the chain is re-run, up to maxAttempts. After
// the attempts are exhausted it falls through to the error chain (if any),
// otherwise the last error propagates.
type aiRetry struct {
	caller      *llmCaller
	system      string
	main        core.MessageProcessor
	alternative core.MessageProcessor
	maxAttempts int
	name        string
	connector   string
}

//nolint:ireturn // a BlockFactory returns the MessageProcessor interface
func newAIRetry(raw types.Settings, deps core.BlockDeps) (core.MessageProcessor, error) {
	var cfg retrySettings
	if err := raw.DecodeStrict(&cfg); err != nil {
		return nil, err
	}
	if len(cfg.Process) == 0 {
		return nil, errors.New("ai-retry block requires a process chain")
	}
	if strings.TrimSpace(cfg.Prompt) == "" {
		return nil, errors.New("ai-retry block requires a prompt")
	}
	b, err := newBuilder(deps)
	if err != nil {
		return nil, err
	}

	caller, err := resolveLLM(blockKindAIRetry, cfg.Connector, deps)
	if err != nil {
		return nil, err
	}

	// Both slots are the block's own chains, addressed as `<block>[process]` and
	// `<block>[error]` — the same shape handle-errors has.
	main, err := b.flows.Branch(core.BranchProcess, types.FlowConfig{Process: cfg.Process})
	if err != nil {
		return nil, fmt.Errorf("ai-retry process: %w", err)
	}

	maxAttempts := cfg.MaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = defaultRetryAttempts
	}

	block := &aiRetry{
		caller:      caller,
		system:      buildRetrySystem(cfg.Prompt),
		main:        main,
		maxAttempts: maxAttempts,
		name:        deps.Address.Name,
		connector:   cfg.Connector,
	}
	if len(cfg.Error) > 0 {
		alternative, altErr := b.flows.Branch(core.BranchError, types.FlowConfig{Process: cfg.Error})
		if altErr != nil {
			return nil, fmt.Errorf("ai-retry error: %w", altErr)
		}
		block.alternative = alternative
	}
	return block, nil
}

// Process runs the protected chain; on failure it lets the model revise the
// message and re-runs the chain up to maxAttempts, then falls through to the
// error chain (or returns the last error when none is configured).
func (r *aiRetry) Process(ctx context.Context, msg *types.Message) (*types.Message, error) {
	out, err := r.main.Process(ctx, msg)
	if err == nil {
		return out, nil
	}
	slog.Info("ai-retry chain failed, starting retry loop",
		"block", r.name, "connector", r.connector, "maxAttempts", r.maxAttempts, "error", err)

	core.SetErrorVariable(msg, r.name, err)
	convo := []core.LLMMessage{{Role: core.LLMRoleUser, Text: "The step failed.\n" + r.stateText(msg) +
		"\nCall revise_message to retry. Fix the body and/or set any missing variables the failing " +
		"step needs (e.g. a variable referenced as vars.<name> that is absent above) via the " +
		`"variables" field.`}}

	for attempt := 0; attempt < r.maxAttempts; attempt++ {
		call, reviseErr := r.revise(ctx, msg, &convo, attempt+1)
		if reviseErr != nil {
			slog.Warn("ai-retry could not revise", "block", r.name, "attempt", attempt+1, "error", reviseErr)
			break
		}
		if applyErr := applyRevision(msg, call.Input); applyErr != nil {
			slog.Warn("ai-retry could not apply revision", "block", r.name, "attempt", attempt+1, "error", applyErr)
			break
		}
		out, err = r.main.Process(ctx, msg)
		if err == nil {
			slog.Info("ai-retry recovered", "block", r.name, "attempt", attempt+1)
			return out, nil
		}
		slog.Info("ai-retry attempt failed", "block", r.name, "attempt", attempt+1, "error", err)
		core.SetErrorVariable(msg, r.name, err)
		convo = append(convo, core.LLMMessage{Role: core.LLMRoleTool, ToolResults: []core.LLMToolResult{{
			ToolCallID: call.ID, Tool: call.Name, IsError: true,
			Content: "That revision did not fix it; the step failed again.\n" + r.stateText(msg) +
				"\nCall revise_message again with a different fix.",
		}}})
	}

	slog.Warn("ai-retry exhausted attempts", "block", r.name, "maxAttempts", r.maxAttempts, "error", err)
	if r.alternative != nil {
		core.SetErrorVariable(msg, r.name, err)
		recovered, altErr := r.alternative.Process(ctx, msg)
		if altErr != nil {
			return nil, fmt.Errorf("ai-retry error path: %w", altErr)
		}
		return recovered, nil
	}
	return nil, err
}

// stateText renders the current error, body, and variables for the repair model,
// so it can see both what failed and what state it has to work with. vars.error
// must already be set on the message.
func (r *aiRetry) stateText(msg *types.Message) string {
	body, _ := msg.BodyJSON()
	errInfo, _ := json.Marshal(msg.Variables[core.ErrorVariable])
	vars, _ := json.Marshal(msg.Variables)
	return fmt.Sprintf("Error: %s\nCurrent message body:\n%s\n"+
		"Current message variables (referenced as vars.<name> in the flow):\n%s", errInfo, body, vars)
}

// revise runs one turn of the repair conversation: it sends the accumulated
// dialog (forcing a revise_message call), appends the model's reply, and returns
// the revise call so the caller can apply it and feed back the outcome. attempt is
// one-based and numbers the model call in the trace record.
func (r *aiRetry) revise(
	ctx context.Context, msg *types.Message, convo *[]core.LLMMessage, attempt int,
) (core.LLMToolCall, error) {
	req := core.LLMRequest{
		System:   r.system,
		Messages: *convo,
		Tools:    reviseTools(),
		// Auto (not forced): forcing the tool makes some providers (Gemini 3.x) skip
		// their reasoning step and emit an empty call. The system prompt already
		// instructs the model to call revise_message, so auto keeps the reasoning.
		ToolChoice: core.LLMToolChoice{Mode: core.LLMToolChoiceAuto},
	}
	logModelCall(blockKindAIRetry, r.name, r.connector, req)
	resp, err := r.caller.complete(ctx, msg, req, turnLabel{iteration: attempt})
	if err != nil {
		return core.LLMToolCall{}, fmt.Errorf("ai-retry: %w", err)
	}
	logModelResp(blockKindAIRetry, r.name, resp)
	*convo = append(*convo, resp.Raw)
	for _, call := range resp.ToolCalls {
		if call.Name == reviseToolName {
			slog.Debug("ai-retry applying revision",
				"block", r.name, "revision", truncForLog(string(call.Input)))
			return call, nil
		}
	}
	return core.LLMToolCall{}, errors.New("ai-retry: model did not produce a revision")
}

// applyRevision sets the message body and merges any variables from a
// revise_message tool call.
func applyRevision(msg *types.Message, raw json.RawMessage) error {
	var rev struct {
		Body      json.RawMessage `json:"body"`
		Variables map[string]any  `json:"variables"`
	}
	if err := json.Unmarshal(raw, &rev); err != nil {
		return fmt.Errorf("ai-retry: invalid revision: %w", err)
	}
	if len(rev.Body) > 0 {
		if err := msg.SetBodyJSON(rev.Body); err != nil {
			return fmt.Errorf("ai-retry: revised body: %w", err)
		}
	}
	for k, v := range rev.Variables {
		msg.Variables.Set(k, v)
	}
	return nil
}

// reviseTools is the single revise_message tool the retry loop forces.
func reviseTools() []core.LLMTool {
	return []core.LLMTool{{
		Name: reviseToolName,
		Description: "Provide a corrected message to retry the failed step. Use this to " +
			"fix the body and/or supply variables the step needs.",
		InputSchema: json.RawMessage(`{"type":"object","properties":{` +
			`"body":{"description":"The corrected message body."},` +
			`"variables":{"type":"object","description":"Message variables to set or override ` +
			`(referenced as vars.<name> in the flow). Set any variable the failing step needs ` +
			`but that is missing."}},` +
			`"required":["body"]}`),
	}}
}

// buildRetrySystem assembles the repair system prompt.
func buildRetrySystem(prompt string) string {
	var b strings.Builder
	b.WriteString("A step in a processing pipeline failed. Inspect the error, the current ")
	b.WriteString("message body, and the current variables, then call revise_message to retry. ")
	b.WriteString("The failing step may reference variables as vars.<name>; if such a variable ")
	b.WriteString("is missing or wrong, set it via the revise_message \"variables\" field. ")
	b.WriteString("Fixing only the body will not help when the step reads from variables.\n\n")
	b.WriteString(strings.TrimSpace(prompt))
	return b.String()
}

// defaultAgentIterations caps how many tool-calling turns an agent runs before
// falling back to the guardrail. Each turn is one model call.
const defaultAgentIterations = 8

// defaultToolWorkers is how many of one turn's tool calls run at once when the
// block does not say. Ten rather than one because the calls of a single turn are
// the ones a model asked for together, and rather than unbounded because a model
// that asks for fifty should not open fifty connections at once on the strength
// of it. See agentSettings.MaxParallelTools.
const defaultToolWorkers = 10

// orDefault reads an optional int setting: an unset field decodes to zero, and
// zero is not a number anybody means for either of the two that use this.
//
// The defaults are applied here rather than left to the schema's, which only
// seeds a block somebody is creating on a canvas: a flow written before a field
// existed has no value for it and still has to run.
func orDefault(value, fallback int) int {
	if value == 0 {
		return fallback
	}
	return value
}

// skillLoadToolName is the implicit tool an ai-agent with skills exposes to load
// a skill's content on demand. It is reserved: no user tool or skill may use it.
const skillLoadToolName = "load_skill"

// agentSkill is one loadable skill: its advertised name/description and the
// template resource whose rendered text load_skill returns.
type agentSkill struct {
	name        string
	description string
	resource    string
}

// aiAgent is a composite that lets an LLM accomplish a task by calling its
// branches as tools, one or more times, in a loop. Each branch is wired to the
// model as a function: the model's arguments become the branch's message body and
// the branch's output body is returned to the model as the tool result. Tool
// branches share the message, so variables they set accumulate across the loop.
// The guardrail (Default) flow is taken when the model refuses or never finishes.
type aiAgent struct {
	caller *llmCaller
	system string
	tools  []core.LLMTool
	// serverTools are the provider tools every turn enables, validated against the
	// connector at build time. Nil for a block that enables none.
	serverTools   []core.LLMProviderTool
	branches      map[string]core.MessageProcessor
	guardrail     core.MessageProcessor
	maxIterations int
	// toolWorkers is how many of one turn's tool calls may be in flight at once.
	// One is the sequential loop, where every call runs on the message the call
	// before it returned; above one each call runs on its own copy. See
	// agentSettings.MaxParallelTools.
	toolWorkers int
	name        string
	connector   string
	// skills are named instruction resources the agent can load on demand via
	// the implicit load_skill tool. skillRegistry renders a skill's template
	// resource against the current message when it is loaded.
	skills        []agentSkill
	skillRegistry *expr.TemplateRegistry
	// input states the opening user turn, or is nil to hand the model the whole
	// input body as a JSON document. See initConversation.
	input *expr.Program
	// attachments resolves the non-text content the opening turn carries. Nil for
	// a block that sends none, which is every text-only agent.
	attachments *expr.Program
	// keepAttachments holds the attachments on the transcript for the whole run
	// instead of shedding them after the first model call. See shedAttachments.
	keepAttachments bool
	// responseMedia is the message variable the model's generated files are written
	// to, empty for a block that writes none.
	responseMedia string
	// Conversation memory (optional). When memoryThreadID is nil, memory is
	// disabled and the agent is stateless across invocations. When set, the agent
	// loads the thread's transcript before its run and saves the accumulated
	// transcript after.
	memoryThreadID   *expr.Program
	memoryCompaction string
	// agentID opts this block into the runtime's first-class memory store. Empty
	// keeps the older per-thread KV transcript and stores no durable history. It is
	// stated by the author and never derived; see agentSettings.AgentID.
	agentID string
	// userID resolves the person the agent is talking to. Nil when the block names
	// nobody, which also means user memory is unavailable.
	userID *expr.Program
	// forwardContext resolves the opaque context forwarded with every memory call.
	// Nil when the block forwards nothing, which is every agent that has not asked.
	forwardContext *expr.Program
	// history is historyRecord or historyOff: whether completed turns reach the
	// durable conversation record.
	history string
	// userMemory is how facts about the person are kept: by the model through
	// tools, by the classifier after each exchange, or both. Empty is off.
	userMemory userMemoryMode
	// classifierPrompt is the classifier's policy, the default or the author's.
	// Empty when the classifier is not on.
	classifierPrompt string
	// memoryNamespace is the KV namespace this agent's transcripts live in: the
	// persistent user namespace, or the volatile one when memoryVolatile is set.
	memoryNamespace string
	// runScope namespaces this block's claims in the process-wide registry, so two
	// agents whose signalId expressions agree do not hand each other messages.
	runScope string
	// stopWhen is the condition that ends the run this invocation would otherwise
	// have joined — a header, a field, whatever the flow puts it in. Nil when the
	// block offers no way to stop a run.
	stopWhen *expr.Program
	// gates are the tools that need a person before they run, by name, each holding
	// the condition that decides whether this particular call is one of them. A
	// tool absent from the map is free, which is every tool by default.
	gates map[string]*expr.Program
	// authorizeID and authorizeAllow read an answer out of an invocation: which
	// call it is about, and whether it may run. Both nil when the block offers no
	// way to answer, which is also when it may gate nothing.
	authorizeID    *expr.Program
	authorizeAllow *expr.Program
	// authorizeTimeout is how long a gated call waits before it is denied on behalf
	// of somebody who is not there.
	authorizeTimeout time.Duration
	// contextMaxTokens budgets the whole prompt — system instructions, tool
	// schemas and conversation — against what the provider reports it read. It
	// applies whether or not memory is on: a stateless agent can still talk itself
	// past the model's window inside one run.
	contextMaxTokens int
	env              expr.Env
	// events is the observer path, nil when the block declares none. streaming says
	// the block asked to report its output as it arrives, which the builder only
	// accepts when the connector has a streaming half to do it with.
	events    *observe.Emitter
	streaming bool
	// namer is the chain that names a conversation, nil when the block declares
	// none. It runs at most once per conversation — on the exchange that opened
	// it — and what it returns is a title, not a message: the engine writes it
	// through the store and discards everything else.
	namer core.MessageProcessor
}

// validateAgentConfig rejects an ai-agent block that cannot be built, before any
// of it is. It is separate from the builder so the checks can grow without the
// builder growing with them.
func validateAgentConfig(cfg agentSettings) error {
	if len(cfg.Tools) == 0 && len(cfg.ProviderTools) == 0 {
		return errors.New("ai-agent block requires at least one tool or provider tool")
	}
	if strings.TrimSpace(cfg.Prompt) == "" {
		return errors.New("ai-agent block requires a prompt")
	}
	if cfg.MaxParallelTools < 0 {
		return fmt.Errorf("ai-agent maxParallelTools must be at least 1, got %d", cfg.MaxParallelTools)
	}
	if cfg.Answer != "" && cfg.Answer != answerJSON && cfg.Answer != answerText {
		return fmt.Errorf("ai-agent answer must be %q or %q, got %q",
			answerJSON, answerText, cfg.Answer)
	}
	// Named rather than left to the strict decoder, because "unknown field" is not
	// the useful half of the sentence: the budget now covers the system prompt and
	// the tool schemas as well as the transcript, which is why it was renamed.
	if cfg.MemoryMaxTokens != 0 {
		return errors.New(
			"ai-agent memoryMaxTokens is now contextMaxTokens, and budgets the whole " +
				"prompt (system, tools and conversation) rather than the stored transcript alone")
	}
	return validateAgentMemoryConfig(cfg)
}

// decodeAgentSettings reads an ai-agent's settings and rejects any that cannot
// mean what they say.
func decodeAgentSettings(raw types.Settings) (agentSettings, error) {
	var cfg agentSettings
	if err := rejectSwitchUserMemory(raw); err != nil {
		return cfg, err
	}
	if err := raw.DecodeStrict(&cfg); err != nil {
		return cfg, err
	}
	return cfg, validateAgentConfig(cfg)
}

//nolint:ireturn // a BlockFactory returns the MessageProcessor interface
func newAIAgent(raw types.Settings, deps core.BlockDeps) (core.MessageProcessor, error) {
	cfg, err := decodeAgentSettings(raw)
	if err != nil {
		return nil, err
	}
	b, err := newBuilder(deps)
	if err != nil {
		return nil, err
	}

	caller, err := resolveLLM(blockKindAIAgent, cfg.Connector, deps)
	if err != nil {
		return nil, err
	}

	specs, err := agentToolSpecs(cfg.Tools)
	if err != nil {
		return nil, err
	}
	branches, tools, err := b.buildTools(blockKindAIAgent, specs)
	if err != nil {
		return nil, err
	}
	skills, tools, err := agentToolSet(cfg, tools)
	if err != nil {
		return nil, err
	}

	block := &aiAgent{
		caller:        caller,
		system:        buildAgentSystem(cfg.Prompt, cfg.Guardrail, cfg.Answer, skills),
		tools:         tools,
		branches:      branches,
		skills:        skills,
		skillRegistry: expr.NewTemplateRegistry(deps.Resources),
		maxIterations: orDefault(max(cfg.MaxIterations, 0), defaultAgentIterations),
		toolWorkers:   orDefault(cfg.MaxParallelTools, defaultToolWorkers),
		name:          deps.Address.Name,
		connector:     cfg.Connector,
		env:           expr.EnvActivation(deps.Env),
	}
	// The optional halves, each of which is a no-op for a block that declares none.
	// They run from a list rather than as four consecutive checks so that adding the
	// next one is a line here rather than another branch in an already long builder.
	for _, configure := range []func(*aiAgent, agentSettings) error{
		configureAgentProviderTools,
		b.configureAgentInput,
		b.configureAgentAttachments,
		b.configureAgentMemory,
		b.configureAgentStore,
		b.configureAgentSignals,
		b.configureAgentEvents,
		// After the events path: a gate is refused unless there is one to ask
		// through, so it has to be able to see it.
		b.configureAgentAuthorization,
		b.configureAgentNamer,
		b.configureAgentGuardrail,
	} {
		if err := configure(block, cfg); err != nil {
			return nil, err
		}
	}
	return block, nil
}

// agentToolSet completes the model-facing tool list with the implicit tools the
// block's settings ask for: load_skill when skills are declared, and the memory
// tools when user memory is on.
func agentToolSet(cfg agentSettings, tools []core.LLMTool) ([]agentSkill, []core.LLMTool, error) {
	skills, err := agentSkills(cfg.Skills, tools)
	if err != nil {
		return nil, nil, err
	}
	if len(skills) > 0 {
		tools = append(tools, loadSkillTool(skills))
	}
	if mode := userMemoryMode(cfg.UserMemory); mode.on() {
		if err := rejectMemoryToolCollision(tools); err != nil {
			return nil, nil, err
		}
		tools = append(tools, userMemoryTools(mode)...)
	}
	return skills, tools, nil
}

// agentToolSpecs reduces the agent's tool settings to what building a branch
// needs, refusing the MCP-only metadata on the way.
//
// It is a hard error rather than a shrug because there is nowhere for the value
// to go: an LLM tool call has no protocol carrying a title, an annotation or an
// output schema, so accepting one on an ai-agent would be configuration that
// looks like it does something and does not.
func agentToolSpecs(tools []agentToolSettings) ([]toolSpec, error) {
	specs := make([]toolSpec, len(tools))
	for i, t := range tools {
		switch {
		case t.Title != "":
			return nil, fmt.Errorf("ai-agent tool %q: title is mcp-router metadata and has no effect here", t.Name)
		case t.Annotations != nil:
			return nil, fmt.Errorf(
				"ai-agent tool %q: annotations are mcp-router metadata and have no effect here", t.Name)
		case t.OutputSchema != "":
			return nil, fmt.Errorf(
				"ai-agent tool %q: outputSchema is mcp-router metadata and has no effect here", t.Name)
		}
		specs[i] = toolSpec{name: t.Name, description: t.Description, inputSchema: t.InputSchema, process: t.Process}
	}
	return specs, nil
}

// configureAgentGuardrail wires the default path an agent falls back to when it
// refuses or runs out of iterations. A block without one errors instead, so the
// failure reaches a recovery path rather than being swallowed.
func (b *builder) configureAgentGuardrail(block *aiAgent, cfg agentSettings) error {
	if cfg.Default == nil {
		return nil
	}
	guardrail, err := b.flows.Branch(core.BranchDefault, *cfg.Default)
	if err != nil {
		return fmt.Errorf("ai-agent default: %w", err)
	}
	block.guardrail = guardrail
	return nil
}

// configureAgentInput compiles the expression stating the agent's opening user
// turn. A block without one is left to the default framing in initConversation.
func (b *builder) configureAgentInput(block *aiAgent, cfg agentSettings) error {
	if strings.TrimSpace(cfg.Input) == "" {
		return nil
	}
	input, err := expr.CompileMessage(b.deps.Resources, cfg.Input)
	if err != nil {
		return fmt.Errorf("ai-agent input: %w", err)
	}
	block.input = input
	return nil
}

// configureAgentAttachments wires the non-text content the agent sends and the
// variable its generated media is written to.
//
// It refuses an attachments setting against a connector whose model reads only
// text, and refuses it here rather than at the first call. A flow that cannot
// work should not deploy: the build error reaches the editor while somebody is
// looking at the block, where "this model does not read files" is something they
// can act on, and a turn-time failure reaches them as an errored run some time
// later.
func (b *builder) configureAgentAttachments(block *aiAgent, cfg agentSettings) error {
	block.keepAttachments = cfg.KeepAttachments
	block.responseMedia = strings.TrimSpace(cfg.ResponseMedia)
	if strings.TrimSpace(cfg.Attachments) == "" {
		return nil
	}
	// An opening turn has to be stated when files are sent, because the default one
	// hands the model the whole input body as a JSON document — and a flow that put
	// its files on the body has just sent every one of them twice: once as a file
	// the model can read, and once as a base64 string in the middle of the prompt.
	//
	// The text copy is the expensive half. It is not shed after the first turn,
	// because it is not an attachment — it is prose — so it persists into working
	// memory and is re-read and re-billed on every turn of every later run.
	//
	// Refused rather than documented: it costs money quietly and it works, which is
	// the combination nobody catches. An agent being handed a file is being asked
	// about something, so it has a question to state.
	if strings.TrimSpace(cfg.Input) == "" {
		return errors.New(
			"ai-agent attachments requires input: without it the agent's opening turn is the " +
				"whole body as JSON, which sends any attachment on the body a second time as base64")
	}
	if accepted := block.caller.acceptsMedia(); len(accepted) == 0 {
		return fmt.Errorf(
			"ai-agent attachments: connector %q reads only text, so it cannot be sent files",
			cfg.Connector)
	}
	attachments, err := expr.CompileMessage(b.deps.Resources, cfg.Attachments)
	if err != nil {
		return fmt.Errorf("ai-agent attachments: %w", err)
	}
	block.attachments = attachments
	return nil
}

// configureAgentMemory wires the agent's context budget and its optional
// per-thread memory, compiling the thread-id expression and applying defaults. A
// block without a memoryThreadId is left memory-disabled — but still budgeted,
// since a single run can outgrow the model's window on its own.
func (b *builder) configureAgentMemory(block *aiAgent, cfg agentSettings) error {
	// The budget is set first and unconditionally: it bounds the prompt of every
	// run, and an agent with no memory can still talk itself past the model's
	// window over enough tool calls in one loop.
	block.contextMaxTokens = cfg.ContextMaxTokens
	if block.contextMaxTokens <= 0 {
		block.contextMaxTokens = defaultContextMaxTokens
	}
	compaction := cfg.MemoryCompaction
	if compaction == "" {
		compaction = memoryCompactPrune
	}
	if compaction != memoryCompactPrune && compaction != memoryCompactSummarize {
		return fmt.Errorf("ai-agent memoryCompaction must be %q or %q, got %q",
			memoryCompactPrune, memoryCompactSummarize, compaction)
	}
	block.memoryCompaction = compaction

	if cfg.MemoryThreadID == "" {
		return nil
	}
	threadID, err := expr.CompileMessage(b.deps.Resources, cfg.MemoryThreadID)
	if err != nil {
		return err
	}
	block.memoryThreadID = threadID
	block.memoryNamespace = core.NamespaceUser
	if cfg.MemoryVolatile {
		block.memoryNamespace = core.NamespaceUserVolatile
	}
	return nil
}

// configureAgentNamer wires the chain that names a conversation.
//
// Refused without an agentId, and that is the same rule history and user memory
// already follow: without one there is no first-class store, so there is nothing
// a title could be written to. Failing here names the fix; failing at the end of
// the first conversation would name nothing.
func (b *builder) configureAgentNamer(block *aiAgent, cfg agentSettings) error {
	if cfg.NameThread == nil {
		return nil
	}
	if strings.TrimSpace(cfg.AgentID) == "" {
		return errors.New("ai-agent nameThread requires an agentId: " +
			"without one the agent has no durable conversation to name")
	}
	flow, err := b.flows.Branch(core.BranchNameThread, *cfg.NameThread)
	if err != nil {
		return fmt.Errorf("ai-agent nameThread: %w", err)
	}
	block.namer = flow
	return nil
}

// configureAgentEvents wires the observer path and, when the block asks to
// stream, the connector's streaming half.
//
// Every check here is build-time because every failure is a configuration mistake
// with an obvious fix, and none of them should wait for the first request to
// surface — least of all the streaming one, which would otherwise look like a
// provider that has simply gone quiet.
func (b *builder) configureAgentEvents(block *aiAgent, cfg agentSettings) error {
	if cfg.Events == nil {
		switch {
		case cfg.Stream:
			return errors.New("ai-agent stream requires an events path to report to")
		case len(cfg.Emit) > 0:
			return errors.New("ai-agent emit requires an events path to filter")
		}
		return nil
	}

	flow, err := b.flows.Branch(core.BranchEvents, *cfg.Events)
	if err != nil {
		return fmt.Errorf("ai-agent events: %w", err)
	}
	kinds, err := observe.Kinds(blockKindAIAgent, agentEventKinds, cfg.Emit)
	if err != nil {
		return err
	}
	block.events = observe.New(flow, kinds, blockKindAIAgent)

	if cfg.Stream {
		if !block.caller.streams() {
			return fmt.Errorf("ai-agent stream: connector %q does not stream", cfg.Connector)
		}
		block.streaming = true
	}
	return nil
}

// buildTools builds the tool branches and their model-facing definitions,
// validating names, descriptions, uniqueness, and schemas. kind labels errors so
// the ai-agent and the mcp-router each report against their own block type.
func (b *builder) buildTools(
	kind string, specs []toolSpec,
) (map[string]core.MessageProcessor, []core.LLMTool, error) {
	branches := make(map[string]core.MessageProcessor, len(specs))
	tools := make([]core.LLMTool, 0, len(specs))
	for i := range specs {
		tool := specs[i]
		if tool.name == "" {
			return nil, nil, fmt.Errorf("%s tool %d requires a name", kind, i)
		}
		if tool.description == "" {
			return nil, nil, fmt.Errorf("%s tool %q requires a description", kind, tool.name)
		}
		if _, dup := branches[tool.name]; dup {
			return nil, nil, fmt.Errorf("%s tool %q is defined more than once", kind, tool.name)
		}
		schema, err := toolInputSchema(kind, tool)
		if err != nil {
			return nil, nil, err
		}
		// A tool branch is addressed by its own name, which is required above.
		flow, err := b.flows.Member(tool.name, i, types.FlowConfig{Process: tool.process})
		if err != nil {
			return nil, nil, fmt.Errorf("%s tool %q: %w", kind, tool.name, err)
		}
		branches[tool.name] = flow
		tools = append(tools, core.LLMTool{Name: tool.name, Description: tool.description, InputSchema: schema})
	}
	return branches, tools, nil
}

// agentSkills builds the agent's skill set, validating names, descriptions, and
// resources, and rejecting duplicates, the reserved load_skill name, and
// collisions with a tool of the same name. It returns nil when no skills are
// configured (the agent then exposes no load_skill tool).
func agentSkills(configs []skillSettings, tools []core.LLMTool) ([]agentSkill, error) {
	if len(configs) == 0 {
		return nil, nil
	}
	toolNames := make(map[string]bool, len(tools))
	for _, t := range tools {
		toolNames[t.Name] = true
	}
	if toolNames[skillLoadToolName] {
		return nil, fmt.Errorf("ai-agent tool %q uses the reserved name for the skill loader", skillLoadToolName)
	}
	skills := make([]agentSkill, 0, len(configs))
	seen := make(map[string]bool, len(configs))
	for i := range configs {
		s := configs[i]
		switch {
		case s.Name == "":
			return nil, fmt.Errorf("ai-agent skill %d requires a name", i)
		case s.Name == skillLoadToolName:
			return nil, fmt.Errorf("ai-agent skill %q uses the reserved name %q", s.Name, skillLoadToolName)
		case s.Description == "":
			return nil, fmt.Errorf("ai-agent skill %q requires a description", s.Name)
		case s.Resource == "":
			return nil, fmt.Errorf("ai-agent skill %q requires a resource", s.Name)
		case seen[s.Name]:
			return nil, fmt.Errorf("ai-agent skill %q is defined more than once", s.Name)
		case toolNames[s.Name]:
			return nil, fmt.Errorf("ai-agent skill %q collides with a tool of the same name", s.Name)
		}
		seen[s.Name] = true
		skills = append(skills, agentSkill{name: s.Name, description: s.Description, resource: s.Resource})
	}
	return skills, nil
}

// loadSkillTool builds the implicit load_skill tool, restricting its name
// argument to the configured skill names.
func loadSkillTool(skills []agentSkill) core.LLMTool {
	names := make([]string, len(skills))
	for i, s := range skills {
		names[i] = s.name
	}
	enumJSON, _ := json.Marshal(names)
	return core.LLMTool{
		Name: skillLoadToolName,
		Description: "Load a skill's full instructions by name before acting on its area. " +
			"The available skills are listed in the system prompt.",
		InputSchema: json.RawMessage(fmt.Sprintf(
			`{"type":"object","properties":{"name":{"type":"string","enum":%s,`+
				`"description":"The skill to load."}},"required":["name"]}`, enumJSON)),
	}
}

// Process runs the agentic loop: the model calls tools (branches) until it
// finishes with a final result or the iteration cap is hit. Tool branches run on
// the shared message so variables accumulate; the final assistant text is folded
// into the body as the result.
func (a *aiAgent) Process(ctx context.Context, msg *types.Message) (*types.Message, error) {
	// The run gets its own cancellable context so a stop can abandon a model call
	// already in flight rather than pay for the rest of it. It is derived here
	// rather than asked of the flow, which detaches its work from the context that
	// scheduled it on purpose.
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Which conversation is this, and is this invocation meant to reach a run
	// rather than be one? Both of the latter answers end the flow here, and
	// neither calls a model.
	claim, taken, err := a.joinOrClaim(ctx, msg, cancel)
	if err != nil {
		return nil, err
	}
	if taken != nil {
		return taken, nil
	}
	// Unwound in this order: the run stops accepting, then the claim is given
	// back, then the local entry goes. Releasing the claim while the run could
	// still take a message would let another replica start on a conversation this
	// one has not finished with.
	defer liveRuns.release(claim.key, claim.run)
	defer claim.held.close()
	defer claim.run.close()
	defer claim.bound()
	run, threadID := claim.run, claim.threadID
	branchBase := branchScopeBase(threadID, a.runScope)

	// One session per run. It carries the working-memory version this run is
	// writing against, which cannot live on the block: aiAgent is shared by every
	// message it handles at once, and two conversations sharing a version would
	// each report the other's write as a conflict.
	sess, messages, meter, err := a.initConversation(ctx, msg, threadID)
	if err != nil {
		return nil, err
	}
	// Read once per run and sent with every turn, but never appended to the
	// transcript. See memoryPreamble: in the request it is refreshed each run and
	// stored nowhere; in the conversation it would be persisted, and a memory
	// corrected between runs would sit in working memory beside stale copies of
	// itself.
	preamble := sess.memoryPreamble(ctx)
	preambleTokens := estimateTokens(preamble)
	// Everything that has to outlive a stop runs on this one: by the time the run
	// is saving its memory, runCtx is already cancelled.
	//
	// Detached here and bounded later. A hung store must not hold a flow worker for
	// the life of the process, but that deadline belongs to the save and is taken
	// in persistMemory: started here it would bound the turn loop too, and every
	// run longer than memorySaveTimeout — which is most of a tool-calling agent's
	// runs — would arrive at its save with the clock already expired and store
	// nothing, losing the conversation to a single warning line.
	saveCtx := context.WithoutCancel(ctx)
	defer sess.stopClassifier()

	current := msg
	for iter := 0; iter < a.maxIterations; iter++ {
		messages = a.injectPending(runCtx, current, sess, messages, iter, run)
		// The preamble is reserved rather than fitted: it rides in front of every
		// request but is not part of the transcript, so the conversation has to fit
		// what is left after it.
		messages = a.fitContext(runCtx, current, messages, iter, meter, preambleTokens)
		// What was sent, paired below with what the provider says it read. The two
		// together are what let the meter separate the run's fixed overhead from the
		// conversation that varies.
		sent := estimateTokens(messages)
		resp, callErr := a.callModel(runCtx, iter, current, messages, preamble)
		// Before the error branch on purpose; see shedAttachments.
		messages = a.shedAttachments(messages, iter)
		if callErr != nil {
			return a.callFailed(saveCtx, sess, stoppedTranscript(messages, resp),
				current, iter, meter, run, callErr)
		}
		messages = a.absorbResponse(current, messages, meter, sent, resp)

		if resp.StopReason == core.LLMStopRefusal {
			sess.recordTurn(saveCtx, msg, "", iter+1, "refused")
			a.persistMemory(saveCtx, current, sess, messages, meter, a.memoryCompaction)
			return a.fallback(runCtx, current, iter, "model refused")
		}
		if len(resp.ToolCalls) == 0 {
			out := a.tryFinish(runCtx, saveCtx, sess, current, messages, meter, run, resp, iter)
			if out == nil {
				continue // something arrived mid-answer; the run owes it a turn
			}
			return out, nil
		}

		var halted *types.Message
		messages, halted, err = a.takeToolTurn(
			runCtx, saveCtx, sess, resp, &current, branchBase, messages, meter, run, iter)
		if halted != nil || err != nil {
			return halted, err
		}
	}

	return a.outOfTurns(ctx, runCtx, saveCtx, sess, current, messages, meter, run)
}

// takeToolTurn dispatches the tools the model asked for, checkpoints what that
// produced, and says whether the run should stop rather than take another turn.
//
// A non-nil message means the run ended here; nil means carry on with the
// returned transcript.
func (a *aiAgent) takeToolTurn(
	runCtx, saveCtx context.Context, sess *memorySession, resp *core.LLMResponse,
	current **types.Message, branchBase string, messages []core.LLMMessage,
	meter *contextMeter, run *agentRun, iter int,
) ([]core.LLMMessage, *types.Message, error) {
	results, stopped := a.runTools(runCtx, iter, resp.ToolCalls, current, branchBase, sess, run)
	messages = append(messages, core.LLMMessage{Role: core.LLMRoleTool, ToolResults: results})

	// The transcript is replayable again here and nowhere earlier in the turn: the
	// tool calls the model just made now have their results beside them. A
	// checkpoint taken between the two would store a turn whose results do not exist
	// and never will, which is the malformed shape stoppedTranscript exists to
	// avoid. Debounced, and detached so a stop does not abandon a half-write.
	sess.offerCheckpoint(saveCtx, messages, meter, iter)

	// Halt rather than start another iteration, which would call the model again and
	// overwrite the body with the next tool call's arguments. A tool branch runs on
	// the shared message so its flag is already there; the events path runs on its
	// own, so its stop has to be carried over.
	switch {
	case run.stopRequested():
		out, err := a.haltOnSignal(saveCtx, sess, messages, *current, iter, meter)
		return messages, out, err
	case stopped || (*current).StopRequested():
		out, err := a.halt(saveCtx, sess, messages, *current, iter,
			"a tool branch stopped the run", meter)
		return messages, out, err
	}
	return messages, nil, nil
}

// outOfTurns ends a run that spent its whole iteration budget without reaching an
// answer, and hands the message to the guardrail.
//
// Anything handed to the run and never answered is reported on the way past. It
// was accepted, and the invocation that sent it has already stopped its own flow
// on the strength of that, so dropping it silently would lose a message between
// two flows that each believed the other had it.
//
// The guardrail runs on the flow's context rather than the run's, unlike the
// refusal path above. The run's context is what a stop cancels, and this is not a
// stop: a run that has been stopped never reaches here — it halts where the stop
// was noticed. What reaches here is a run that worked to its limit and owes its
// caller an answer, and the guardrail is that answer.
func (a *aiAgent) outOfTurns(
	ctx, runCtx, saveCtx context.Context, sess *memorySession,
	current *types.Message, messages []core.LLMMessage, meter *contextMeter, run *agentRun,
) (*types.Message, error) {
	last := a.maxIterations - 1
	a.reportUnanswered(runCtx, current, run, last)
	sess.recordTurn(saveCtx, current, "", a.maxIterations, "max iterations")
	a.persistMemory(saveCtx, current, sess, messages, meter, a.memoryCompaction)
	return a.fallback(ctx, current, last, "exceeded max iterations")
}

// tryFinish ends the run with its answer, or returns nil to say it may not end
// yet.
//
// A message that arrived while this answer was being produced was accepted, and
// the invocation that handed it over has already stopped its own flow on the
// strength of that — so returning here would drop it. The run takes another turn
// instead, which is also what makes a follow-up typed mid-answer behave the way
// it does in any chat.
func (a *aiAgent) tryFinish(
	runCtx, saveCtx context.Context, sess *memorySession, current *types.Message,
	messages []core.LLMMessage, meter *contextMeter, run *agentRun,
	resp *core.LLMResponse, iter int,
) *types.Message {
	if !run.finish() {
		return nil
	}
	slog.Info("ai-agent finished", "block", a.name, "iterations", iter+1)
	out := foldResult(current, resp.Text)
	// Before done: what was kept belongs to this answer, and a consumer that closes
	// its progress display on done should not see memory arrive after it.
	a.joinClassifications(saveCtx, out, sess, iter)
	a.report(runCtx, out, iter, eventDone, map[string]any{fieldText: resp.Text})
	sess.recordTurn(saveCtx, current, resp.Text, iter+1, "")
	a.persistMemory(saveCtx, current, sess, messages, meter, a.memoryCompaction)
	return out
}

// callFailed decides what a failed model call means: a run someone stopped, a
// run the events path gave up on, or an actual failure.
//
// A stop is read from the run rather than from the error. Cancelling the run's
// context is what abandons the call, and each provider client makes its own error
// out of that — which error it is is not this loop's business to recognize.
func (a *aiAgent) callFailed(
	ctx context.Context, sess *memorySession, messages []core.LLMMessage,
	current *types.Message, iter int, meter *contextMeter, run *agentRun, callErr error,
) (*types.Message, error) {
	switch {
	case run.stopRequested():
		return a.haltOnSignal(ctx, sess, messages, current, iter, meter)
	case errors.Is(callErr, errEventStop):
		return a.halt(ctx, sess, messages, current, iter, "the events path stopped the run", meter)
	}
	return nil, fmt.Errorf("ai-agent: %w", callErr)
}

// haltOnSignal ends the run because someone asked it to, reporting the stop
// before it goes.
func (a *aiAgent) haltOnSignal(
	ctx context.Context, sess *memorySession, messages []core.LLMMessage,
	current *types.Message, iter int, meter *contextMeter,
) (*types.Message, error) {
	a.report(ctx, current, iter, eventSignal, map[string]any{fieldSignal: signalStop})
	return a.halt(ctx, sess, messages, current, iter, "a stop signal ended the run", meter)
}

// callModel runs one model turn, reporting its boundaries and — when the block
// streams — its output as it arrives.
func (a *aiAgent) callModel(
	ctx context.Context, iter int, current *types.Message, messages []core.LLMMessage,
	preamble []core.LLMMessage,
) (*core.LLMResponse, error) {
	req := core.LLMRequest{
		System:        a.system,
		Messages:      withPreamble(preamble, messages),
		Tools:         a.tools,
		ToolChoice:    core.LLMToolChoice{Mode: core.LLMToolChoiceAuto},
		ProviderTools: a.serverTools,
	}
	logModelCall(blockKindAIAgent, a.name, a.connector, req)
	if a.report(ctx, current, iter, eventTurnStart, nil) {
		return nil, errEventStop
	}

	resp, err := a.completeTurn(ctx, req, current, iter)
	if err != nil {
		if !errors.Is(err, errEventStop) {
			a.report(ctx, current, iter, eventError, map[string]any{"error": err.Error()})
		}
		return nil, err
	}
	logModelResp(blockKindAIAgent, a.name, resp)
	if a.report(ctx, current, iter, eventTurnEnd, turnEndFields(resp, a.contextMaxTokens)) {
		// The response goes back with the stop: the turn finished and was billed, so
		// the caller decides whether it belongs in memory. The earlier stops have no
		// turn to hand over.
		return resp, errEventStop
	}
	return resp, nil
}

// stoppedTranscript is what to persist when the events path stopped the run. A
// stop at turn_end arrives with a finished turn — the model produced it and it was
// paid for — so recording it keeps memory matching what actually happened.
//
// Unless that turn asked for tools. Its results were never produced and now never
// will be, and a tool call without its result leaves the thread malformed: the
// providers require the results to follow the turn that asked for them, so the
// next run would replay a conversation they reject. A replayable transcript is
// worth more than a record of work that was abandoned.
func stoppedTranscript(messages []core.LLMMessage, resp *core.LLMResponse) []core.LLMMessage {
	if resp == nil || len(resp.ToolCalls) > 0 {
		return messages
	}
	return append(messages, resp.Raw)
}

// completeTurn calls the model, streaming when the block asks for it. Both paths
// return the same response, so streaming changes when the events path hears about
// the turn and never what the agent does with it.
func (a *aiAgent) completeTurn(
	ctx context.Context, req core.LLMRequest, current *types.Message, iter int,
) (*core.LLMResponse, error) {
	// One-based, matching the iteration the events path reports, so the two
	// observers of the same turn agree on what to call it.
	label := turnLabel{iteration: iter + 1}
	if !a.streaming {
		return a.caller.complete(ctx, current, req, label)
	}
	return a.caller.stream(ctx, current, req, func(ev core.LLMStreamEvent) error {
		kind, known := deltaKinds[ev.Kind]
		// Check before building anything: on a long answer this runs once per token,
		// and an excluded kind should cost a map lookup and nothing else.
		if !known || !a.events.Wants(kind) {
			return nil
		}
		if a.report(ctx, current, iter, kind, deltaFields(ev)) {
			return errEventStop
		}
		return nil
	}, label)
}

// runTools dispatches one turn's tool calls, reporting each call and its result,
// and says whether the events path asked to stop.
//
// The calls run one after another unless the block asked for more, in which case
// they are queued and drained concurrently; see runToolsParallel for what
// changes when they are.
func (a *aiAgent) runTools(
	ctx context.Context, iter int, calls []core.LLMToolCall, current **types.Message, branchBase string,
	sess *memorySession, run *agentRun,
) ([]core.LLMToolResult, bool) {
	if a.toolWorkers > 1 && len(calls) > 1 {
		return a.runToolsParallel(ctx, iter, calls, current, branchBase, sess, run)
	}
	results := make([]core.LLMToolResult, 0, len(calls))
	stopped := false
	for _, call := range calls {
		stopped = a.report(ctx, *current, iter, eventToolCall, callFields(call)) || stopped
		// Before the branch and not inside it: a gate that ran where the tool runs
		// would be a rule the tool's own flow could be written around, and the point
		// of this one is that nothing in the run — model or flow — decides it.
		res, denied, halted := a.gate(ctx, iter, call, *current, run)
		stopped = stopped || halted
		if !denied {
			res, *current = a.runTool(ctx, iter, call, *current, branchBase, sess)
		}
		results = append(results, res)
		stopped = a.report(ctx, *current, iter, eventToolResult, resultFields(call, res)) || stopped
	}
	return results, stopped
}

// toolOutcome is one finished tool call on its way back from a consumer: which
// call it answers, what to tell the model, and whether the branch asked the run
// to stop.
type toolOutcome struct {
	index   int
	result  core.LLMToolResult
	stopped bool
}

// runToolsParallel dispatches a turn's tool calls through a queue drained by at
// most toolWorkers consumers, and is what runTools does when the block asked for
// more than one.
//
// Three things stay on this goroutine, and each is deliberate:
//
//   - The events. Every call and every result is reported from here, so the
//     observer path still has one caller — it is a sub-flow, and a sub-flow run
//     from four goroutines at once is a different promise than the one the block
//     makes. Results are reported as they land rather than after the join, so a
//     panel watching a slow turn still sees each tool finish when it finishes.
//   - The authorization gate, in call order. A person answering two prompts at
//     once is a worse question than the same two asked in turn, and the gate is
//     the one part of a call that should never be racing anything.
//   - The results slice, indexed by call. The model is told what it asked for in
//     the order it asked, whatever order the answers arrived in.
//
// What the consumers get is a clone each: branches running at the same time
// cannot share a message, so nothing a branch writes to it carries to the next
// call the way it does in the sequential loop. A stop does carry — it is the one
// thing collected back out — because a branch stopping the run means the run,
// not the branch.
func (a *aiAgent) runToolsParallel(
	ctx context.Context, iter int, calls []core.LLMToolCall, current **types.Message, branchBase string,
	sess *memorySession, run *agentRun,
) ([]core.LLMToolResult, bool) {
	results := make([]core.LLMToolResult, len(calls))
	queue, stopped := a.queueTools(ctx, iter, calls, current, run, results)
	if len(queue) == 0 {
		return results, stopped
	}

	for outcome := range a.drainToolQueue(ctx, iter, calls, current, branchBase, sess, queue) {
		results[outcome.index] = outcome.result
		stopped = stopped || outcome.stopped
		stopped = a.report(
			ctx, *current, iter, eventToolResult, resultFields(calls[outcome.index], outcome.result)) || stopped
	}
	return results, stopped
}

// queueTools reports each call of the turn, puts it in front of a person when
// the block gates it, and returns the queue of the ones that may run — closed,
// because the whole turn's work is known by the time it returns and there is
// nothing for a consumer to wait on but the calls themselves.
//
// A denied call never reaches the queue, so its result is written into results
// here, which is the only part of that slice this function fills.
func (a *aiAgent) queueTools(
	ctx context.Context, iter int, calls []core.LLMToolCall, current **types.Message,
	run *agentRun, results []core.LLMToolResult,
) (chan int, bool) {
	queue := make(chan int, len(calls))
	stopped := false
	for i, call := range calls {
		stopped = a.report(ctx, *current, iter, eventToolCall, callFields(call)) || stopped
		res, denied, halted := a.gate(ctx, iter, call, *current, run)
		stopped = stopped || halted
		if denied {
			results[i] = res
			stopped = a.report(ctx, *current, iter, eventToolResult, resultFields(call, res)) || stopped
			continue
		}
		queue <- i
	}
	close(queue)
	return queue, stopped
}

// drainToolQueue starts the consumers and hands back the channel their outcomes
// arrive on, closed when the last of them is done.
//
// They are consumers of our own rather than the flow's worker pool. A tool call
// is a whole flow that may wait minutes on a model or an API, and parking that
// many of the pool's few workers on one agent's turn would starve every other
// block sharing it — including a fork inside one of these very branches, which
// would then be waiting for a worker its own caller is holding.
func (a *aiAgent) drainToolQueue(
	ctx context.Context, iter int, calls []core.LLMToolCall, current **types.Message, branchBase string,
	sess *memorySession, queue chan int,
) <-chan toolOutcome {
	done := make(chan toolOutcome, len(queue))
	// No more consumers than there is work: a turn of two calls has no use for ten.
	workers := min(a.toolWorkers, len(queue))
	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for i := range queue {
				// Clone and not Scoped: these leave the goroutine. It gives the branch
				// its own variables and its own body, which is the isolation two
				// branches running at once need. What it does not give — see its doc —
				// is a deep copy of a value stored INSIDE a variable, so two branches
				// handed the same nested map and mutating it in place still race. That
				// is a property of the platform's copy, shared with every other block
				// that scatters (fork included), and not something an agent gets to
				// redefine for everybody by walking every variable on every turn.
				branchMsg := (*current).Clone()
				res, out := a.runTool(ctx, iter, calls[i], branchMsg, branchBase, sess)
				// The flag is read off the clone as well as the result: RequestStop
				// writes it into the message it was called on, so a branch that stops
				// and then fails carries it on the clone while returning nothing.
				stop := branchMsg.StopRequested() || (out != nil && out.StopRequested())
				done <- toolOutcome{index: i, result: res, stopped: stop}
			}
		}()
	}
	go func() {
		wg.Wait()
		close(done)
	}()
	return done
}

// report sends one event, stamping the iteration every event carries, and says
// whether the events path asked to stop.
func (a *aiAgent) report(
	ctx context.Context, msg *types.Message, iter int, kind string, fields map[string]any,
) bool {
	if !a.events.Wants(kind) {
		return false
	}
	stamped := make(map[string]any, len(fields)+1)
	for name, v := range fields {
		stamped[name] = v
	}
	stamped["iteration"] = iter + 1
	return a.events.Send(ctx, msg, kind, stamped)
}

// halt ends the run early with the message as it stands, making sure the stop
// flag is on it — the events path sets it on its own message, not this one.
func (a *aiAgent) halt(
	ctx context.Context, sess *memorySession, messages []core.LLMMessage,
	current *types.Message, iter int, reason string, meter *contextMeter,
) (*types.Message, error) {
	slog.Info("ai-agent stopped", "block", a.name, "iterations", iter+1, "reason", reason)
	current.RequestStop()
	// The question is recorded even though it was never answered. Somebody asked it,
	// and a history that shows only the exchanges that went well is not a history.
	sess.recordTurn(ctx, current, "", iter+1, reason)
	// Pruned rather than summarized, whatever the block configured. Every path
	// through here is a run ending early because nobody is waiting for it any
	// more — a closed connection, a tool branch bailing out, a person pressing
	// stop — and summarizing costs a real model call. Buying one to tidy up work
	// that was just abandoned is the wrong instinct.
	a.persistMemory(ctx, current, sess, messages, meter, memoryCompactPrune)
	return current, nil
}

// initConversation opens this run's memory session and seeds the LLM message list
// with the opening user turn, prepending the thread's prior transcript when memory
// is enabled. It returns the session, the messages, and a context meter carrying
// whatever the last run measured for that transcript.
//
// The session is built here rather than by the caller because everything that
// needs one needs the conversation too: there is no point in the run where a
// session exists and the transcript it belongs to does not.
func (a *aiAgent) initConversation(
	ctx context.Context, msg *types.Message, threadID string,
) (sess *memorySession, messages []core.LLMMessage, meter *contextMeter, err error) {
	sess, err = a.newMemorySession(ctx, msg, threadID)
	if err != nil {
		return nil, nil, nil, err
	}
	opening, err := a.openingTurn(msg)
	if err != nil {
		return nil, nil, nil, err
	}
	// Text only: the durable record has nowhere to put bytes, and a conversation
	// that replays without its picture is the gap named in #513.
	sess.noteOpening(opening)
	files, err := a.openingAttachments(msg)
	if err != nil {
		return nil, nil, nil, err
	}
	stored, err := sess.loadWorking(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	messages = make([]core.LLMMessage, 0, len(stored.Messages)+1)
	messages = append(messages, stored.Messages...)
	messages = append(messages, core.LLMMessage{
		Role: core.LLMRoleUser, Text: opening, Attachments: files,
	})
	// Classified from the moment it arrives, alongside the turns that answer it.
	a.startClassifier(ctx, msg, sess, stored.Messages)

	// The stored size was measured by the run that saved it, so seeding from it
	// gives the first turn back a rate learned from real tokens. It is a rate, not
	// an answer: the first measured turn of this run replaces it.
	meter = newContextMeter()
	meter.seed(estimateTokens(stored.Messages), stored.Tokens)
	return sess, messages, meter, nil
}

// openingAttachments is the non-text content the agent's first user message
// carries, and nothing for a block that sends none.
func (a *aiAgent) openingAttachments(msg *types.Message) ([]core.LLMAttachment, error) {
	files, err := evalAttachments(a.attachments, expr.MessageActivation(msg, a.env))
	if err != nil {
		return nil, fmt.Errorf("ai-agent attachments: %w", err)
	}
	return files, nil
}

// absorbResponse takes everything the loop keeps from one model turn: what the
// provider says it read, whatever files the turn produced, and the assistant turn
// itself appended to the transcript.
//
// The three travel together because they are one idea — this turn happened — and
// because every one of them has to happen before the next turn is built.
func (a *aiAgent) absorbResponse(
	msg *types.Message, messages []core.LLMMessage,
	meter *contextMeter, sent int, resp *core.LLMResponse,
) []core.LLMMessage {
	meter.observeResponse(sent, resp)
	a.collectMedia(msg, resp)
	return append(messages, resp.Raw)
}

// collectMedia appends whatever files this turn produced to the block's response
// media variable, and does nothing for a block that names none.
//
// It accumulates across the run rather than reading the last response, because a
// model that makes an image and then calls a tool to do something with it made
// that image on a turn that was not the last one. Reading only the final turn
// would lose it, and lose it silently.
//
// The value is JSON-native — a list of maps with base64 data — because it lands
// in msg.Variables, which is copied, traced and read from CEL. Those bytes are
// why this is meant for the very next block rather than for carrying down a long
// flow: see the field's own documentation, and #515.
func (a *aiAgent) collectMedia(msg *types.Message, resp *core.LLMResponse) {
	if a.responseMedia == "" || resp == nil || len(resp.Media) == 0 {
		return
	}
	// Whatever is already there, so two turns that both produced a file are both
	// reported. A variable holding something else is replaced rather than appended
	// to: the block owns this name, and guessing at a foreign shape is worse than
	// taking the name.
	existing, _ := msg.Variables[a.responseMedia].([]any)
	out := make([]any, 0, len(existing)+len(resp.Media))
	out = append(out, existing...)
	for _, file := range resp.Media {
		out = append(out, mediaFields(file))
	}
	msg.Variables.Set(a.responseMedia, out)
}

// shedAttachments drops the attachments off the transcript once the model has
// read them, and returns it.
//
// This is the whole of the one-turn rule, and it is one line of the loop because
// every consumer downstream reads the same slice: the checkpoint, the terminal
// save, the compaction and the estimate all see a transcript that no longer
// carries bytes, without any of them knowing attachments exist.
//
// It runs after the first model call and before that call's error is handled.
// Deliberately before: callFailed leads to halt, which persists the transcript,
// so a shed that only ran on success would write the bytes into working memory
// on every failed first turn — the one path where it matters most, because a
// failed turn is the one most likely to be retried.
//
// The model has read the file by now and what it understood is in its own answer,
// which is why this is the default. An agent that has to look again sets
// keepAttachments and pays for every turn.
func (a *aiAgent) shedAttachments(messages []core.LLMMessage, iter int) []core.LLMMessage {
	if iter != 0 || a.keepAttachments {
		return messages
	}
	for i := range messages {
		messages[i].Attachments = nil
	}
	return messages
}

// openingTurn is the text of the agent's first user message.
//
// The default hands over the whole body as a JSON document, which is what an agent
// transforming a payload needs — and, for the same reason, the wrong thing to give
// a conversational one. A model that answers without reasoning first tends to
// reply in the shape it was handed, so an agent given a body answers with a body:
// `{"message":"hello chat"}` came back from one provider for an input whose
// message was "hello chat". Nothing downstream can undo that, because the reply is
// streamed a token at a time to whoever is reading it.
//
// So an agent may state its own opening turn instead, and a conversational one
// should: ask the question and the model answers the question. The expression
// decides what of the body is the question and what is context, which is a choice
// only the flow can make.
func (a *aiAgent) openingTurn(msg *types.Message) (string, error) {
	if a.input == nil {
		body, err := msg.BodyJSON()
		if err != nil {
			return "", fmt.Errorf("ai-agent: encode input body: %w", err)
		}
		return "Accomplish the task for this input message body:\n" + string(body), nil
	}
	text, err := a.input.EvalString(expr.MessageActivation(msg, a.env))
	if err != nil {
		return "", fmt.Errorf("ai-agent input: %w", err)
	}
	return text, nil
}

// loadHistory resolves the memory thread id and loads its stored state when
// memory is enabled. It returns the resolved thread id (empty when disabled) and
// the stored envelope (zero when disabled or the thread is new).
func (a *aiAgent) loadHistory(ctx context.Context, threadID string) (memoryEnvelope, error) {
	if threadID == "" {
		return memoryEnvelope{}, nil
	}
	stored, err := loadMemory(ctx, a.memoryNamespace, threadID)
	if err != nil {
		return memoryEnvelope{}, fmt.Errorf("ai-agent load memory: %w", err)
	}
	return stored, nil
}

// resolveThread evaluates the conversation this message belongs to, or returns
// empty for a stateless agent.
//
// It is the one identity an agent has, and it does two jobs: it is the key its
// transcript is stored under, and it is what a run is claimed on so a second
// message joins it rather than starting a rival. Those are the same fact — two
// runs on one thread would overwrite each other's memory — so they are the same
// expression.
func (a *aiAgent) resolveThread(msg *types.Message) (string, error) {
	if a.memoryThreadID == nil {
		return "", nil
	}
	threadID, err := a.memoryThreadID.EvalString(expr.MessageActivation(msg, a.env))
	if err != nil {
		return "", fmt.Errorf("ai-agent memory threadId: %w", err)
	}
	if threadID == "" {
		slog.Warn("ai-agent memoryThreadId resolved to nothing; the run is stateless and unreachable",
			"block", a.name)
	}
	return threadID, nil
}

// persistMemory saves the accumulated transcript for the thread (best-effort,
// compacted to the budget). It is a no-op when memory is disabled; a save failure
// is logged rather than failing the flow.
func (a *aiAgent) persistMemory(
	ctx context.Context, msg *types.Message, sess *memorySession,
	transcript []core.LLMMessage, meter *contextMeter, strategy string,
) {
	if a.memoryThreadID == nil {
		return
	}
	// The clock starts here, so it bounds this save — the store, and the summarize
	// a save may include — rather than the run that led to it. See
	// memorySaveTimeout.
	ctx, done := context.WithTimeout(ctx, memorySaveTimeout)
	defer done()
	compacted := compactMemory(ctx, a.caller, msg, transcript, a.contextMaxTokens, strategy, meter)
	// The size stored is the conversation's own, without this run's overhead: the
	// next run's system prompt and tool set are not necessarily this one's.
	env := memoryEnvelope{Messages: compacted, Tokens: meter.sizeOfMessages(compacted)}
	if sess.active() {
		if err := sess.writeWorking(ctx, env, sess.lastIteration()); err != nil {
			slog.Warn("ai-agent failed to save working memory",
				"block", a.name, "agent", sess.ref.AgentID, "thread", sess.thread, "error", err)
		}
		return
	}
	if err := saveMemory(ctx, a.memoryNamespace, sess.thread, env); err != nil {
		slog.Warn("ai-agent failed to save memory", "block", a.name, "thread", sess.thread, "error", err)
	}
}

// runTool dispatches one tool call to its branch: the call arguments become the
// branch's body and the branch's output body is the tool result. A branch error
// or a dropped message becomes an error result fed back to the model rather than
// aborting the agent. It returns the (possibly updated) current message so shared
// state carries forward.
func (a *aiAgent) runTool(
	ctx context.Context, iter int, call core.LLMToolCall, current *types.Message, branchBase string,
	sess *memorySession,
) (core.LLMToolResult, *types.Message) {
	// The tool name goes in the message, not only in an attribute: the log viewer
	// lists messages, so twenty calls that all read "ai-agent tool call" are twenty
	// rows nobody can tell apart without expanding each one. It stays in the
	// attributes too, so filtering by tool still works.
	slog.Info("ai-agent tool call: "+call.Name, "block", a.name, "tool", call.Name)
	// The arguments stay at DEBUG. They are the model's, but they are built out of
	// the message, so they carry whatever the flow carries, and a log is read more
	// widely than a payload should be. The events path exposes the full input to a
	// flow that asks for it.
	slog.Debug("ai-agent tool input", "block", a.name, "tool", call.Name, "input", truncForLog(string(call.Input)))
	started := time.Now()
	res, out := a.dispatchTool(ctx, iter, call, current, branchBase, sess)
	// The closing line is what makes a run readable after the fact: without it a
	// tool that took forty seconds, one that errored and one that returned at once
	// all look identical, because only the call was ever logged.
	slog.Info("ai-agent tool result: "+call.Name,
		"block", a.name, "tool", call.Name, "duration", time.Since(started), "isError", res.IsError)
	return res, out
}

// dispatchTool routes one tool call to whatever handles it — a built-in, or the
// flow branch of that name — and is the body runTool times and logs around.
func (a *aiAgent) dispatchTool(
	ctx context.Context, iter int, call core.LLMToolCall, current *types.Message, branchBase string,
	sess *memorySession,
) (core.LLMToolResult, *types.Message) {
	if call.Name == skillLoadToolName {
		return a.loadSkill(ctx, call, current), current
	}
	// The built-in memory tools, before the branch lookup, exactly as load_skill is:
	// they are the agent's own, not something the flow wired, so a branch of the same
	// name never gets to shadow them. The builder rejects that collision anyway.
	if res, handled := a.runMemoryTool(ctx, iter, call, current, sess); handled {
		return res, current
	}
	flow, ok := a.branches[call.Name]
	if !ok {
		return errorResult(call, fmt.Sprintf("unknown tool %q", call.Name)), current
	}
	// Overwritten per call rather than cleared afterwards: a branch reads them
	// while it runs, and the next call sets them again before anything else looks.
	if branchBase != "" {
		current.Variables.Set(varToolScope, branchBase+"/"+call.Name)
	}
	current.Variables.Set(varToolName, call.Name)
	current.Variables.Set(varToolCallID, call.ID)
	content, out, errMsg := dispatchToolBranch(ctx, flow, call.Input, current)
	if errMsg != "" {
		return errorResult(call, errMsg), out
	}
	return core.LLMToolResult{ToolCallID: call.ID, Tool: call.Name, Content: content}, out
}

// dispatchToolBranch runs a tool's flow branch on the shared message: the JSON
// args become the message body and the branch's output body is returned as a JSON
// string. It returns the (possibly updated) message so shared state carries
// forward, and a non-empty errMsg describing any failure to surface. It is the
// single seam both the ai-agent (runTool) and the mcp-router use to route a tool
// call to a flow.
// branchScopeIDLen is how many random bytes a minted scope carries. Sixteen is a
// uuid's worth of entropy, which is far past what distinguishing the concurrent
// runs of one process needs.
const branchScopeIDLen = 16

// branchScopeBlockLen is how much of the owning block's address hash rides in a
// scope. Eight bytes is far past a collision between the agents of one
// deployment, and keeps the scope short enough to read in a key.
const branchScopeBlockLen = 16

// branchScopeBase is what this run mints its tool branches' scopes from.
//
// Three things go in, and each is load-bearing:
//
//   - The run's own conversation, so a branch's state lasts as long as the
//     conversation does. A random id when there is none: a stateless run still
//     has branches, and they should still have somewhere of their own.
//   - WHICH agent is calling, as a hash of its address. Two agents that resolve
//     the same thread id — which is a misconfiguration the runtime already
//     warns about, but happens — would otherwise hand identically-named tools
//     the same scope, and two specialists would share a transcript through it.
//   - The tool's name, added by the caller (see runTool), so two tools of one
//     agent never share.
//
// The block's address means a scope moves when the block does: rename the agent,
// or move it into another branch, and its tools start again somewhere new. So a
// scope is for state whose loss is cheap. A conversation a person will ask to see
// again is named by memoryThreadId, which is the author's to write and nothing
// derives.
func branchScopeBase(threadID, runScope string) string {
	if threadID == "" {
		buf := make([]byte, branchScopeIDLen)
		if _, err := rand.Read(buf); err != nil {
			// Only a broken entropy source gets here. Falling back to a constant would
			// silently share one scope between every stateless run in the process, so
			// the branches get none at all instead and an expression built on one
			// fails loudly.
			slog.Warn("ai-agent could not mint a scope for its tool branches", "error", err)
			return ""
		}
		// A random id per run already distinguishes the caller; hashing the block
		// in beside it would say the same thing twice.
		return "run-" + hex.EncodeToString(buf)
	}
	sum := sha256.Sum256([]byte(runScope))
	return threadID + "/" + hex.EncodeToString(sum[:])[:branchScopeBlockLen]
}

// What a tool branch is told about the call it is running inside.
//
// Variables rather than body fields because the body is the model's arguments —
// what the model asked for — while these are what the RUNTIME knows: which tool,
// which call, and a scope the branch can key its own state on.
//
// None of this is about what a branch contains. The block knows it is running a
// tool, which it always did; a branch that happens to hold an object-write, a
// rest call wanting an idempotency key, a cli-run writing a scratch file, or
// another ai-agent all read the same three variables and decide for themselves
// what to do with them. That is the point: an agent should not need a concept of
// "subagent", and nothing here has one.
const (
	// varToolScope is a scope minted for this branch: stable for as long as the
	// conversation the call belongs to, and distinct per calling agent and per
	// tool. Two calls to one tool in one conversation get the same scope; two
	// tools never do, and neither do two agents that happen to share a thread.
	//
	// Derived, so it cannot be lost the way a stored id can — and derived partly
	// from where the block sits, so it moves when the block does. Somewhere for
	// state whose loss is cheap; see memoryVolatile.
	varToolScope = "toolScope"
	// varToolName is the tool being run.
	varToolName = "toolName"
	// varToolCallID is the provider's id for this one call — unique per call, and
	// the same id the trace and the panel's tool chip carry, so state keyed on it
	// can be matched back to the call that wrote it.
	varToolCallID = "toolCallId"
)

func dispatchToolBranch(
	ctx context.Context, flow core.MessageProcessor, args json.RawMessage, current *types.Message,
) (content string, out *types.Message, errMsg string) {
	if len(args) == 0 {
		args = json.RawMessage("{}")
	}
	if err := current.SetBodyJSON(args); err != nil {
		return "", current, fmt.Sprintf("invalid arguments: %v", err)
	}
	res, err := flow.Process(ctx, current)
	if err != nil {
		return "", current, err.Error()
	}
	if res == nil {
		return "", current, "tool produced no result"
	}
	encoded, err := res.BodyJSON()
	if err != nil {
		return "", res, fmt.Sprintf("encode result: %v", err)
	}
	return string(encoded), res, ""
}

// loadSkill serves a load_skill tool call: it renders the named skill's template
// resource against the current message and returns the text as the tool result.
// An unknown skill or a render failure becomes an error result fed back to the
// model rather than aborting the agent.
func (a *aiAgent) loadSkill(ctx context.Context, call core.LLMToolCall, msg *types.Message) core.LLMToolResult {
	var args struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(call.Input, &args); err != nil || args.Name == "" {
		return errorResult(call, "invalid arguments: name is required")
	}
	skill, ok := a.findSkill(args.Name)
	if !ok {
		return errorResult(call, fmt.Sprintf("unknown skill %q", args.Name))
	}
	tpl, err := a.skillRegistry.Get(ctx, skill.resource)
	if err != nil {
		return errorResult(call, fmt.Sprintf("load skill %q: %v", skill.name, err))
	}
	rendered, err := tpl.Render(expr.MessageActivation(msg, a.env))
	if err != nil {
		return errorResult(call, fmt.Sprintf("render skill %q: %v", skill.name, err))
	}
	slog.Info("ai-agent loaded skill", "block", a.name, "skill", skill.name)
	return core.LLMToolResult{ToolCallID: call.ID, Tool: call.Name, Content: rendered}
}

// findSkill returns the configured skill with the given name.
func (a *aiAgent) findSkill(name string) (agentSkill, bool) {
	for _, s := range a.skills {
		if s.name == name {
			return s, true
		}
	}
	return agentSkill{}, false
}

// fallback runs the guardrail flow, or errors when none is configured so the
// failure propagates to a recovery path.
func (a *aiAgent) fallback(
	ctx context.Context, msg *types.Message, iter int, reason string,
) (*types.Message, error) {
	slog.Warn("ai-agent taking guardrail", "block", a.name, "connector", a.connector, "reason", reason)
	a.report(ctx, msg, iter, eventGuardrail, map[string]any{"reason": reason})
	if a.guardrail != nil {
		return a.guardrail.Process(ctx, msg)
	}
	return nil, fmt.Errorf("ai-agent: %s and no guardrail configured", reason)
}

// foldResult sets the message body to the model's final answer, parsing it as
// JSON when possible and otherwise storing it as text. An empty answer leaves the
// body untouched (the last tool's effect stands).
func foldResult(msg *types.Message, text string) *types.Message {
	trimmed := stripJSONFence(text)
	if trimmed == "" {
		return msg
	}
	var decoded any
	if json.Unmarshal([]byte(trimmed), &decoded) == nil {
		msg.SetBody(decoded)
	} else {
		msg.SetBody(text)
	}
	return msg
}

// toolInputSchema returns the tool's JSON Schema as raw JSON, defaulting to an
// empty object schema and validating any supplied schema is well-formed JSON.
func toolInputSchema(kind string, tool toolSpec) (json.RawMessage, error) {
	schema := strings.TrimSpace(tool.inputSchema)
	if schema == "" {
		return json.RawMessage(`{"type":"object"}`), nil
	}
	if !json.Valid([]byte(schema)) {
		return nil, fmt.Errorf("%s tool %q: inputSchema is not valid JSON", kind, tool.name)
	}
	return json.RawMessage(schema), nil
}

// buildAgentSystem assembles the agent's task system prompt, listing any skills
// so the model knows what it can load via load_skill.
func buildAgentSystem(prompt, guardrail, answer string, skills []agentSkill) string {
	var b strings.Builder
	b.WriteString("You are an agent that accomplishes a task by calling the available tools. ")
	b.WriteString("Call tools as needed; when the task is complete, respond with the final result")
	// The one sentence the answer setting decides.
	//
	// Demanding JSON is the default because an agent's answer becomes the next
	// block's body, and a flow reading body.tier needs the model to have been asked
	// for an object rather than left to choose. What it cannot be is unconditional,
	// which it was: it is written ahead of the block's own prompt, so an agent asked
	// by its author for Markdown prose was asked here, first, for JSON and nothing
	// else. No flow author can win that argument — Anthropic followed the later,
	// more specific instruction and answered the sentence, while OpenAI and Gemini
	// followed this one and answered `{"message":"…"}`. Streaming makes it
	// permanent, since the JSON reaches the reader a token at a time.
	//
	// Saying nothing is therefore a real choice rather than an absence, and both
	// shapes work downstream either way: foldResult parses an answer that is JSON
	// and keeps anything else as text.
	if answer != answerText {
		b.WriteString(" as JSON only (no prose, no markdown code fences), ")
		// The concession is not the fix — `answer: text` is — but it is what an agent
		// gets whose author never found the setting, and it costs one clause. It names
		// the instructions rather than "the user" because that is a place the model can
		// actually look: they are the next thing in this prompt.
		b.WriteString("unless the instructions below call for a different format")
	}
	b.WriteString(".\n\n")
	b.WriteString(strings.TrimSpace(prompt))
	if len(skills) > 0 {
		b.WriteString("\n\nYou have these skills available. Call load_skill(name) to read a skill's ")
		b.WriteString("full instructions before acting on its area:\n")
		for _, s := range skills {
			fmt.Fprintf(&b, "- %s: %s\n", s.name, s.description)
		}
	}
	if strings.TrimSpace(guardrail) != "" {
		b.WriteString("\n\nGuardrail: ")
		b.WriteString(strings.TrimSpace(guardrail))
	}
	return b.String()
}

// stripJSONFence removes a surrounding ```json ... ``` (or bare ``` ... ```)
// markdown fence if the model wrapped its answer in one.
func stripJSONFence(s string) string {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "```") {
		return s
	}
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimPrefix(s, "json")
	s = strings.TrimPrefix(s, "JSON")
	if i := strings.LastIndex(s, "```"); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}

// buildRouterSystem assembles the routing system prompt: the user's instruction,
// the route catalog, and the guardrail guidance.
func buildRouterSystem(prompt string, routes []routeSettings, guardrail string) string {
	var b strings.Builder
	b.WriteString("You are a router. Choose exactly one route for the incoming message by ")
	b.WriteString("calling the select_route tool. Use the inspection tools (get_body, ")
	b.WriteString("get_variable, list_variables) to gather what you need before deciding.\n\n")
	b.WriteString(strings.TrimSpace(prompt))
	b.WriteString("\n\nAvailable routes:\n")
	for _, route := range routes {
		fmt.Fprintf(&b, "- %s: %s\n", route.Name, route.Description)
	}
	b.WriteString("\nIf you are not confident in any route, select ")
	b.WriteString(routeGuardrailSentinel)
	b.WriteString(" (the guardrail).")
	if strings.TrimSpace(guardrail) != "" {
		b.WriteString("\nGuardrail guidance: ")
		b.WriteString(strings.TrimSpace(guardrail))
	}
	return b.String()
}

// routerTools builds the inspection tools plus the select_route decision tool.
func routerTools(routeNames []string) []core.LLMTool {
	enum := make([]string, 0, len(routeNames)+1)
	enum = append(enum, routeNames...)
	enum = append(enum, routeGuardrailSentinel)

	return []core.LLMTool{
		{
			Name:        "get_body",
			Description: "Return the current message body as JSON.",
			InputSchema: json.RawMessage(`{"type":"object","properties":{}}`),
		},
		{
			Name:        "list_variables",
			Description: "Return the names of the variables set on the message.",
			InputSchema: json.RawMessage(`{"type":"object","properties":{}}`),
		},
		{
			Name:        "get_variable",
			Description: "Return the value of a named message variable as JSON.",
			InputSchema: json.RawMessage(`{"type":"object","properties":{"name":{"type":"string"}},"required":["name"]}`),
		},
		{
			Name:        "select_route",
			Description: "Choose the route to run for this message.",
			InputSchema: selectRouteSchema(enum),
		},
	}
}

// selectRouteSchema builds the JSON Schema for the select_route tool, restricting
// the route to the known names plus the guardrail sentinel.
func selectRouteSchema(enum []string) json.RawMessage {
	enumJSON, _ := json.Marshal(enum)
	return json.RawMessage(fmt.Sprintf(
		`{"type":"object","properties":{`+
			`"route":{"type":"string","enum":%s,"description":"The route to run."},`+
			`"reason":{"type":"string","description":"A brief justification for the choice."}},`+
			`"required":["route"]}`,
		enumJSON))
}

// errorResult builds a tool result marked as an error so the model can react. It
// takes the call rather than its id so the result carries the tool's name too,
// which a provider addressing its function responses by name needs.
func errorResult(call core.LLMToolCall, message string) core.LLMToolResult {
	return core.LLMToolResult{ToolCallID: call.ID, Tool: call.Name, Content: message, IsError: true}
}

// variableNames returns the message's variable names, sorted for determinism.
func variableNames(msg *types.Message) []string {
	names := make([]string, 0, len(msg.Variables))
	for name := range msg.Variables {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// jsonStringArray marshals a string slice to a JSON array string.
func jsonStringArray(values []string) string {
	raw, _ := json.Marshal(values)
	return string(raw)
}

// resolveLLM binds an AI block to its LLM provider connector by name, asserting
// the shared core.LLMClient interface so any provider satisfies it. The kind
// labels the error.
//
// It returns the caller rather than the client so a block cannot reach a provider
// without the model-call record coming with it — see aicaller.go.
func resolveLLM(kind, name string, deps core.BlockDeps) (*llmCaller, error) {
	if name == "" {
		return nil, fmt.Errorf("%s block requires a connector", kind)
	}
	if deps.Connector == nil {
		return nil, fmt.Errorf("%s block: connector %q requested but no connectors are available", kind, name)
	}
	connector, ok := deps.Connector(name)
	if !ok {
		return nil, fmt.Errorf("%s block: connector %q is not configured", kind, name)
	}
	client, ok := connector.(core.LLMClient)
	if !ok {
		return nil, fmt.Errorf("%s block: connector %q is not an LLM provider", kind, name)
	}
	// The streaming half is optional, so it is asserted rather than required, and
	// asserted here so "does this provider stream" is answered in the same place
	// "is this a provider at all" is.
	streamer, _ := connector.(core.LLMStreamClient)
	// So is the media half, asserted on the same terms. A connector predating
	// core.LLMMedia reports nothing, which is the same answer a text-only model
	// gives and the right one: a block that wants to send a file against it fails
	// to build rather than failing a turn later.
	media, _ := connector.(core.LLMMedia)
	serverTools, _ := connector.(core.LLMProviderTools)
	return &llmCaller{
		client:      client,
		streamer:    streamer,
		media:       media,
		serverTools: serverTools,
		who:         newIdentity(kind, name, providerOf(connector), deps),
	}, nil
}
