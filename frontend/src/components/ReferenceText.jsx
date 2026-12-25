import { useEffect, useState } from "react";
import { Check, Copy } from "lucide-react";

const CONFIRMATION_MS = 1500;

export default function ReferenceText({ value }) {
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    if (!copied) return undefined;
    const timer = setTimeout(() => setCopied(false), CONFIRMATION_MS);
    return () => clearTimeout(timer);
  }, [copied]);

  if (!value) return "-";

  async function copy() {
    try {
      await navigator.clipboard.writeText(value);
      setCopied(true);
    } catch {
      // The browser can block the clipboard; the tooltip still shows the full value.
    }
  }

  const Icon = copied ? Check : Copy;
  return (
    <span className="inline-flex items-center gap-1">
      <span className="truncate-ref" title={value}>{value}</span>
      <button type="button" className="btn btn-ghost btn-sm btn-icon" aria-label={copied ? "Tersalin" : `Salin ${value}`} onClick={copy}>
        <Icon size={14} aria-hidden="true" />
      </button>
    </span>
  );
}
