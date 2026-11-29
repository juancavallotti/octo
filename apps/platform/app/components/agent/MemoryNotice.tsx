"use client";

import { Brain } from "lucide-react";
import type { MemoryChange } from "./turns";

const VERBS: Record<MemoryChange["action"], string> = {
  remembered: "Remembered",
  updated: "Updated",
  forgotten: "Forgot",
};

/**
 * What he kept about the person this turn.
 *
 * Said out loud because memory is the one thing he carries out of a conversation:
 * someone who can see what was kept can correct it, and someone who cannot finds
 * out later, from an answer that knew more than they expected.
 */
export default function MemoryNotice({
  changes,
  done,
}: {
  changes: MemoryChange[];
  /** False while the classifier is still reading the exchange. */
  done: boolean;
}) {
  if (done && changes.length === 0) return null;
  return (
    <div className="flex items-start gap-1.5 text-[11px] text-zinc-500 dark:text-zinc-400">
      <Brain size={12} className={`mt-0.5 shrink-0 ${done ? "" : "animate-pulse text-violet-500"}`} />
      <ul className="space-y-0.5">
        {changes.map((c, i) => (
          <li key={`${c.name}-${i}`}>
            {VERBS[c.action]} <span className="font-medium text-zinc-600 dark:text-zinc-300">{c.name}</span>
            {c.value ? <span>: {c.value}</span> : null}
          </li>
        ))}
        {done ? null : <li>Remembering…</li>}
      </ul>
    </div>
  );
}
