import { stockStatuses, transactionStatuses } from "../utils/labels";

export default function Badge({ children, tone = "default", className = "" }) {
  const toneClass = tone === "default" ? "" : `badge-${tone}`;
  return <span className={["badge", toneClass, className].filter(Boolean).join(" ")}>{children}</span>;
}

function LabelBadge({ labels, value }) {
  const { label, tone } = labels[value] || { label: value || "-", tone: "default" };
  return <Badge tone={tone}>{label}</Badge>;
}

export function StatusBadge({ value }) {
  return <LabelBadge labels={transactionStatuses} value={value} />;
}

export function StockStatusBadge({ value }) {
  return <LabelBadge labels={stockStatuses} value={value} />;
}
