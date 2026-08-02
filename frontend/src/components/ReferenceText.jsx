import { Copy } from "lucide-react";

export default function ReferenceText({ value }) {
  if (!value) return "-";

  async function copy() {
    try {
      await navigator.clipboard.writeText(value);
    } catch {
      // Clipboard can be blocked by browser permissions; the tooltip still exposes the full value.
    }
  }

  return (
    <span className="inline-flex items-center gap-1">
      <span className="truncate-ref" title={value}>{value}</span>
      <button type="button" className="btn btn-ghost btn-sm btn-icon" aria-label={`Salin referensi ${value}`} onClick={copy}>
        <Copy size={14} aria-hidden="true" />
      </button>
    </span>
  );
}
