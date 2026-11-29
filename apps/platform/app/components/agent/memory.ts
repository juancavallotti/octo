/**
 * What the agent kept about the person, as the panel reads and folds it.
 *
 * Kept apart from the general parser and fold because it is one subject end to
 * end: the three frames, and the one segment they build.
 */

import type { AgentEvent, MemoryEvent } from "./frames";
import type { Segment } from "./turns";

/** One change to what is kept about the person. */
export type MemoryChange = Pick<MemoryEvent, "action" | "name" | "value">;

const ACTIONS = new Set<unknown>(["remembered", "updated", "forgotten"]);

/**
 * Parse a memory frame. A change with no name, or an action this build does not
 * know, has nothing to show: which fact, and what became of it, is the whole frame.
 */
export function parseMemoryEvent(frame: Record<string, unknown>, iteration?: number): AgentEvent | null {
  switch (frame.type) {
    case "memory": {
      const name = typeof frame.name === "string" ? frame.name : "";
      if (!name.trim() || !ACTIONS.has(frame.action)) return null;
      return {
        type: "memory",
        iteration,
        action: frame.action as MemoryEvent["action"],
        name,
        value: typeof frame.value === "string" ? frame.value : undefined,
        source: frame.source === "tool" || frame.source === "classifier" ? frame.source : undefined,
      };
    }
    case "memory_start":
      return { type: "memory_start", iteration };
    case "memory_end":
      return {
        type: "memory_end",
        iteration,
        count: typeof frame.count === "number" && Number.isFinite(frame.count) ? frame.count : undefined,
      };
    default:
      return null;
  }
}

/**
 * Add a change to the memory segment it belongs to: the classifier's open one, or
 * the one just before it on the same turn, so a run of changes reads as one line.
 */
export function noteMemory(segments: Segment[], iter: number, event: MemoryEvent): Segment[] {
  const change: MemoryChange = { action: event.action, name: event.name, value: event.value };
  const last = segments.at(-1);
  if (last && last.kind === "memory" && (!last.done || last.iter === iter)) {
    return [...segments.slice(0, -1), { ...last, changes: [...last.changes, change] }];
  }
  return [...segments, { kind: "memory", iter, changes: [change], done: true }];
}

/** Close the classifier's segment, if the panel saw it open. */
export function finishMemory(segments: Segment[]): Segment[] {
  const open = segments.findLastIndex((s) => s.kind === "memory" && !s.done);
  if (open < 0) return segments;
  const segment = segments[open] as Extract<Segment, { kind: "memory" }>;
  return segments.with(open, { ...segment, done: true });
}
