import { Check, Copy } from "lucide-react";
import { useState } from "react";

interface CopyButtonProps {
  text: string;
  label?: string;
  compact?: boolean;
}

export function CopyButton({ text, label = "复制", compact = false }: CopyButtonProps) {
  const [copied, setCopied] = useState(false);

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(text);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 1600);
    } catch {
      // Clipboard API unavailable in non-secure contexts.
    }
  };

  return (
    <button
      type="button"
      onClick={handleCopy}
      aria-label={copied ? "已复制" : label}
      className={
        compact
          ? "inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-md border border-hairline bg-surface-2 px-2 py-1 text-xs font-medium text-ink-muted transition-colors hover:border-hairline-strong hover:text-ink"
          : "inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-lg border border-hairline bg-surface-2 px-3 py-1.5 text-xs font-medium text-ink-muted transition-colors hover:border-hairline-strong hover:text-ink"
      }
    >
      {copied ? <Check className="h-3.5 w-3.5 text-success" /> : <Copy className="h-3.5 w-3.5" />}
      <span>{copied ? "已复制" : label}</span>
    </button>
  );
}
