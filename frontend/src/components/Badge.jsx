export default function Badge({ children, tone = "default", className = "" }) {
  const toneClass = tone === "default" ? "" : `badge-${tone}`;
  return <span className={["badge", toneClass, className].filter(Boolean).join(" ")}>{children}</span>;
}

export function StatusBadge({ value }) {
  const status = value || "-";
  const normalized = String(status).toUpperCase();
  const tone = normalized === "CANCELLED" ? "danger" : normalized === "COMPLETED" || normalized === "ACTIVE" ? "success" : "primary";
  return <Badge tone={tone}>{status}</Badge>;
}
