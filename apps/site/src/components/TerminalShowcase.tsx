import { useQuery } from "@tanstack/react-query";
import { Terminal } from "lucide-react";
import { useState } from "react";
import { fetchTerminalSamples, TERMINAL_SAMPLES } from "../data/catalog";
import { CopyButton } from "./CopyButton";

export function TerminalShowcase() {
  const { data: samples = TERMINAL_SAMPLES } = useQuery({
    queryKey: ["terminal-samples"],
    queryFn: fetchTerminalSamples,
    initialData: TERMINAL_SAMPLES,
  });

  const [activeId, setActiveId] = useState(samples[0]?.id ?? "status");
  const active = samples.find((s) => s.id === activeId) ?? samples[0];

  if (!active) return null;

  return (
    <div className="panel-surface overflow-hidden rounded-2xl">
      <div className="flex flex-wrap items-center justify-between gap-3 border-b border-hairline bg-surface-2 px-4 py-3">
        <div className="flex items-center gap-2">
          <Terminal className="h-4 w-4 text-primary" />
          <span className="font-mono text-xs text-ink-muted">miwifi</span>
          <span className="inline-flex items-center gap-1.5 rounded-full bg-surface-3 px-2 py-0.5 text-[11px] font-medium text-ink-muted">
            <span className="h-1.5 w-1.5 rounded-full bg-success" />
            Keychain session active
          </span>
        </div>

        <div className="flex flex-wrap items-center gap-1" role="tablist" aria-label="CLI output previews">
          {samples.map((sample) => {
            const selected = sample.id === active.id;
            return (
              <button
                key={sample.id}
                type="button"
                role="tab"
                aria-selected={selected}
                onClick={() => setActiveId(sample.id)}
                className={
                  selected
                    ? "rounded-full bg-surface-4 px-3 py-1 font-mono text-xs font-medium text-ink transition-colors"
                    : "rounded-full px-3 py-1 font-mono text-xs text-ink-subtle transition-colors hover:text-ink"
                }
              >
                {sample.label}
              </button>
            );
          })}
        </div>
      </div>

      <div className="flex items-center justify-between border-b border-hairline/70 bg-canvas/60 px-5 py-2.5">
        <div className="flex items-center gap-2 font-mono text-[13px]">
          <span className="text-primary">$</span>
          <span className="text-ink">{active.command}</span>
        </div>
        <CopyButton text={active.command} compact />
      </div>

      <pre className="overflow-x-auto bg-canvas/40 px-5 py-4 font-mono text-[13px] leading-[1.6] text-ink-muted">
        <code>{active.output}</code>
      </pre>
    </div>
  );
}
