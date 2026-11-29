/**
 * The fold, which is where the order lives: what the panel can show is exactly what
 * this preserves.
 */

import { describe, expect, it } from "vitest";

import { acknowledge, answerOf, newTurn, reduce, settle, takeIn, type Segment, type Turn } from "./turns";
import type { AgentEvent } from "./frames";

/** Fold a run's worth of frames into one turn. */
function run(...events: AgentEvent[]): Turn {
  return events.reduce(reduce, newTurn("t1", "agent"));
}

/** The shape of a turn, as a reader would describe it. */
function shape(turn: Turn): string[] {
  return turn.segments.map((s) => s.kind);
}

const text = (t: string, iteration = 1): AgentEvent => ({ type: "text", iteration, text: t });
const thinking = (t: string, iteration = 1): AgentEvent => ({ type: "thinking", iteration, text: t });
const call = (id: string, iteration = 1): AgentEvent => ({
  type: "tool_call",
  iteration,
  tool: "octo_api",
  toolCallId: id,
});
const result = (id: string, isError = false, iteration = 1): AgentEvent => ({
  type: "tool_result",
  iteration,
  tool: "octo_api",
  toolCallId: id,
  isError,
});

const asking = (id: string, authorizationId = "auth_1", iteration = 1): AgentEvent => ({
  type: "tool_authorization",
  iteration,
  tool: "octo_api",
  toolCallId: id,
  authorizationId,
  expiresInSeconds: 180,
});
const answered = (allowed: boolean, authorizationId = "auth_1", iteration = 1): AgentEvent => ({
  type: "signal",
  iteration,
  signal: "authorize",
  authorizationId,
  allowed,
});

/** The tool runs of the first tools segment. */
function runs(turn: Turn) {
  const segment = turn.segments.find((s) => s.kind === "tools");
  return segment?.kind === "tools" ? segment.runs : [];
}

describe("authorization", () => {
  // The question belongs on the call it is about, which is already on screen: the
  // agent reports the call before it asks about it.
  it("attaches a pending question to the call it is about", () => {
    const turn = run(call("c1"), asking("c1"));

    expect(shape(turn)).toEqual(["tools"]);
    expect(runs(turn)[0].authorization).toEqual({
      id: "auth_1",
      state: "pending",
      expiresInSeconds: 180,
    });
  });

  // A decision is not a log line. The chip asked, so the chip says what happened —
  // a signal segment here would repeat it in the transcript as loose text.
  it("settles the call rather than writing a signal into the transcript", () => {
    const turn = run(call("c1"), asking("c1"), answered(true));

    expect(shape(turn)).toEqual(["tools"]);
    expect(runs(turn)[0].authorization?.state).toBe("allowed");
  });

  it("records a denial as one", () => {
    const turn = run(call("c1"), asking("c1"), answered(false));

    expect(runs(turn)[0].authorization?.state).toBe("denied");
  });

  // Matched on the authorization id, not the tool call: a person may have answered
  // from another tab, and the decision is about the call rather than about who
  // clicked. An id for a call this turn does not hold changes nothing.
  it("ignores a decision about a call it does not have", () => {
    const turn = run(call("c1"), asking("c1"), answered(true, "auth_other"));

    expect(runs(turn)[0].authorization?.state).toBe("pending");
  });

  // Nobody answered, and the run denied it on their behalf. A chip left asking
  // would offer a button that answers nothing.
  it("stops asking once the result lands, however it landed", () => {
    const turn = run(call("c1"), asking("c1"), result("c1", true));

    expect(runs(turn)[0].authorization?.state).toBe("denied");
    expect(runs(turn)[0].failed).toBe(true);
  });

  // A call somebody allowed and a call that ran freely are not the same thing to
  // read back later, so the decision survives the result.
  it("keeps an answered decision when the result lands", () => {
    const turn = run(call("c1"), asking("c1"), answered(true), result("c1"));

    expect(runs(turn)[0].authorization?.state).toBe("allowed");
    expect(runs(turn)[0].done).toBe(true);
  });

  // A flow whose emit list carries tool_authorization without tool_call would otherwise
  // ask nobody, and every gated call would be denied on the timeout, unasked.
  it("opens a chip for a question that has none", () => {
    const turn = run(asking("c1"));

    expect(shape(turn)).toEqual(["tools"]);
    expect(runs(turn)[0]).toMatchObject({
      id: "c1",
      tool: "octo_api",
      done: false,
      authorization: { id: "auth_1", state: "pending" },
    });
  });

  // And that chip closes like any other when the result lands.
  it("closes a chip it opened itself", () => {
    const turn = run(asking("c1"), answered(true), result("c1"));

    expect(runs(turn)[0].done).toBe(true);
    expect(runs(turn)[0].authorization?.state).toBe("allowed");
  });

  // Every other signal still reads as one: this is about the calls it holds, not
  // about the messages posted to it.
  it("leaves other signals in the transcript", () => {
    const turn = run(call("c1"), { type: "signal", iteration: 1, signal: "stop" });

    expect(shape(turn)).toEqual(["tools", "signal"]);
  });
});

describe("reduce", () => {
  it("joins tokens of the same kind into one segment", () => {
    const turn = run(text("You have "), text("three."));

    expect(shape(turn)).toEqual(["text"]);
    expect(answerOf(turn)).toBe("You have three.");
  });

  it("starts a new segment when the kind of work changes", () => {
    const turn = run(thinking("let me look"), call("c1"), thinking("now I know"), text("Three."));

    expect(shape(turn)).toEqual(["thinking", "tools", "thinking", "text"]);
  });

  // Two rounds of tool calls with nothing said between them are two decisions:
  // the second was made because of what the first returned. Without the turn
  // counter they collapse into one list and the round trip disappears.
  it("keeps two rounds of tool calls apart", () => {
    const turn = run(call("c1", 1), result("c1", false, 1), call("c2", 2), result("c2", false, 2));

    expect(shape(turn)).toEqual(["tools", "tools"]);
  });

  it("groups calls made in the same round", () => {
    const turn = run(call("c1"), call("c2"));

    expect(shape(turn)).toEqual(["tools"]);
    expect((turn.segments[0] as Extract<Segment, { kind: "tools" }>).runs).toHaveLength(2);
  });

  // A result arrives after the branch that ran it returned, by which time the
  // agent may have opened another round — so the chip to close is not always in
  // the last segment.
  it("closes a tool in an earlier round", () => {
    const turn = run(call("c1", 1), call("c2", 2), result("c1", true, 2));

    const first = turn.segments[0] as Extract<Segment, { kind: "tools" }>;
    expect(first.runs[0]).toMatchObject({ id: "c1", done: true, failed: true });
    const second = turn.segments[1] as Extract<Segment, { kind: "tools" }>;
    expect(second.runs[0]).toMatchObject({ id: "c2", done: false });
  });

  it("takes the gauge from a finished model turn", () => {
    const turn = run({ type: "turn_end", iteration: 1, contextTokens: 1200, contextMaxTokens: 16000 });

    expect(turn.context).toEqual({ used: 1200, max: 16000 });
  });

  it("brackets a compaction and closes it with what it dropped", () => {
    const turn = run(
      { type: "compaction_start", iteration: 2, strategy: "summarize" },
      { type: "compaction_end", iteration: 2, dropped: 12 },
    );

    expect(turn.segments).toEqual([
      { kind: "compaction", iter: 2, strategy: "summarize", done: true, dropped: 12 },
    ]);
  });

  it("gathers the classifier's changes into one segment it closes on memory_end", () => {
    const turn = run(
      { type: "memory_start", iteration: 1 },
      { type: "memory", iteration: 1, action: "remembered", name: "diet", value: "Is vegetarian.", source: "classifier" },
      { type: "memory", iteration: 1, action: "forgotten", name: "pet", source: "classifier" },
      { type: "memory_end", iteration: 1, count: 2 },
    );

    expect(turn.segments).toEqual([
      {
        kind: "memory",
        iter: 1,
        done: true,
        changes: [
          { action: "remembered", name: "diet", value: "Is vegetarian." },
          { action: "forgotten", name: "pet", value: undefined },
        ],
      },
    ]);
  });

  it("shows a change from the agent's own tool as a finished segment", () => {
    const turn = run(
      { type: "memory", iteration: 1, action: "remembered", name: "lang", value: "Prefers Go.", source: "tool" },
      { type: "memory", iteration: 2, action: "updated", name: "lang", value: "Prefers Rust.", source: "tool" },
    );

    expect(turn.segments.map((s) => s.kind === "memory" && [s.iter, s.done, s.changes.length])).toEqual([
      [1, true, 1],
      [2, true, 1],
    ]);
  });

  // A stream can be joined late, or a kind filtered out of `emit`. An end with no
  // start must not invent one, or the panel reports a compaction that it never saw
  // begin and cannot say anything about.
  it("ignores the end of a compaction it never saw start", () => {
    const turn = run({ type: "compaction_end", iteration: 2, dropped: 12 });

    expect(turn.segments).toEqual([]);
  });

  // Only the unanswered kind reaches the fold: one he read is written into the
  // conversation where he read it, which is takeIn's job rather than this one's.
  it("records a message he accepted and never reached", () => {
    const turn = run(text("looking"), {
      type: "signal",
      iteration: 2,
      signal: "unanswered",
      text: "actually, focus on pricing",
    });

    expect(shape(turn)).toEqual(["text", "signal"]);
  });

  // The closing frame repeats what streamed, so it is taken only when nothing
  // did — which is the guardrail path, the one case where it is the whole answer.
  it("takes the final answer only when nothing streamed", () => {
    expect(answerOf(run({ type: "done", text: "the guardrail's reply" }))).toBe(
      "the guardrail's reply",
    );
    expect(answerOf(run(text("streamed."), { type: "done", text: "the whole answer" }))).toBe(
      "streamed.",
    );
  });

  it("turns a guardrail reason into something a reader can act on", () => {
    expect(run({ type: "guardrail", reason: "exceeded max iterations" }).note).toContain(
      "ran out of steps",
    );
    // A reason this build has never heard of still gets a sentence.
    expect(run({ type: "guardrail", reason: "who knows" }).note).toBeTruthy();
  });

  it("leaves the turn untouched by a gauge with no budget behind it", () => {
    const turn = run({ type: "turn_end", iteration: 1, contextTokens: 1200 });
    expect(turn.context).toBeUndefined();
  });
});

/**
 * A message sent while he was working. The runtime answers the request that carried it
 * with nothing, so this state is all that stands between the reader and a bubble they
 * cannot tell was read.
 */
describe("takeIn", () => {
  /** Mid-run: the agent has said something, and a steered message is waiting. */
  const running = (said: string): Turn[] => [
    newTurn("u0", "user", "how many integrations"),
    { ...newTurn("a1", "agent"), segments: [{ kind: "text", iter: 1, text: "Looking…" }], streaming: true },
    { ...newTurn("u1", "user", said), delivery: "pending" },
  ];

  const shapeOf = (turns: Turn[]) => turns.map((t) => `${t.role}:${t.id}`);

  // The whole point. What the run does next is done *because* of this message, so
  // it belongs under it — a new stretch of reasoning and its tools, not more
  // segments appended to the answer the message interrupted.
  it("puts the message between what came before it and what comes after", () => {
    const turns = takeIn(running("and the logs?"), "a1", "a2", "and the logs?");

    expect(shapeOf(turns)).toEqual(["user:u0", "agent:a1", "user:u1", "agent:a2"]);
    expect(turns[3].streaming).toBe(true);
    expect(turns[1].streaming).toBe(false);
  });

  it("marks the message read where it now sits", () => {
    const turns = takeIn(running("and the logs?"), "a1", "a2", "and the logs?");

    expect(turns[2].delivery).toBe("taken");
  });

  // The gauge describes the conversation, not the turn. Dropping it until the next
  // model turn reports would read as the context having been lost with the turn.
  it("carries the context gauge into the turn it opens", () => {
    const before = running("and the logs?");
    before[1] = { ...before[1], context: { used: 900, max: 16000 } };

    expect(takeIn(before, "a1", "a2", "and the logs?")[3].context).toEqual({ used: 900, max: 16000 });
  });

  // Two messages read in the same iteration arrive as two frames back to back.
  // Closing a turn that never got to say anything would leave a gap between them.
  it("drops the turn it closes when nothing was said in it", () => {
    const first = takeIn(running("and the logs?"), "a1", "a2", "and the logs?");
    const second = takeIn([...first, { ...newTurn("u2", "user", "and traces?"), delivery: "pending" }],
      "a2", "a3", "and traces?");

    expect(shapeOf(second)).toEqual(["user:u0", "agent:a1", "user:u1", "user:u2", "agent:a3"]);
  });

  // A second tab, or this one after a reload. It really did join the conversation
  // and really did shape what follows, so a reply that changes direction with
  // nothing to show for it would read as a model going strange.
  it("writes in a message this window never sent", () => {
    const turns = takeIn(running("mine"), "a1", "a2", "from the other tab");

    expect(turns.map((t) => [t.role, answerOf(t)])).toEqual([
      ["user", "how many integrations"],
      ["agent", "Looking…"],
      ["user", "from the other tab"],
      ["agent", ""],
      ["user", "mine"],
    ]);
    // And the one still waiting is left waiting.
    expect(turns[4].delivery).toBe("pending");
  });
});

/**
 * A message the run took responsibility for and never answered. Nothing followed from
 * it, so there is no position in the conversation to give it — it is only marked.
 */
describe("acknowledge", () => {
  const waiting = (id: string, said: string): Turn => ({
    ...newTurn(id, "user", said),
    delivery: "pending",
  });

  it("marks one he accepted and never reached", () => {
    const turns = acknowledge([waiting("u1", "and the logs?")], "unanswered", "and the logs?");

    expect(turns?.[0].delivery).toBe("missed");
  });

  it("leaves a message already accounted for alone", () => {
    const settled: Turn = { ...newTurn("u1", "user", "and the logs?"), delivery: "taken" };

    expect(acknowledge([settled], "unanswered", "and the logs?")).toBeNull();
  });

  it("reports no match for a message this window never sent", () => {
    expect(acknowledge([waiting("u1", "mine")], "unanswered", "somebody else's")).toBeNull();
  });

  it("ignores a signal that says nothing about delivery", () => {
    expect(acknowledge([waiting("u1", "mine")], "stop", "mine")).toBeNull();
  });
});

describe("settle", () => {
  // Nothing more is coming: the acknowledgement only ever arrives on the stream
  // the run owns, so a message still waiting when it closes was never taken.
  it("gives up on whatever was still waiting when the run ended", () => {
    const turns = settle([
      { ...newTurn("u1", "user", "taken"), delivery: "taken" },
      { ...newTurn("u2", "user", "waiting"), delivery: "pending" },
      newTurn("u3", "user", "an ordinary question"),
    ]);

    expect(turns.map((t) => t.delivery)).toEqual(["taken", "missed", undefined]);
  });
});
