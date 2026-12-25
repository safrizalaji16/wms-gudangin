const numberFormat = new Intl.NumberFormat("id-ID");
const dateFormat = new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric" });
const dateTimeFormat = new Intl.DateTimeFormat("id-ID", {
  day: "numeric",
  month: "short",
  year: "numeric",
  hour: "2-digit",
  minute: "2-digit",
});

const DATE_ONLY = /^(\d{4})-(\d{2})-(\d{2})$/;

// A plain date has no time zone, so it must not be read as midnight UTC.
function toDate(value) {
  if (!value) return null;
  const parts = DATE_ONLY.exec(value);
  const date = parts ? new Date(Number(parts[1]), Number(parts[2]) - 1, Number(parts[3])) : new Date(value);
  return Number.isNaN(date.getTime()) ? null : date;
}

export function formatDate(value) {
  const date = toDate(value);
  return date ? dateFormat.format(date) : "-";
}

export function formatDateTime(value) {
  const date = toDate(value);
  return date ? dateTimeFormat.format(date) : "-";
}

export function formatNumber(value) {
  return numberFormat.format(Number(value) || 0);
}

export function formatSignedNumber(value) {
  const number = Number(value) || 0;
  if (number === 0) return "0";
  return `${number > 0 ? "+" : "−"}${numberFormat.format(Math.abs(number))}`;
}

const pad = (value) => String(value).padStart(2, "0");

export function todayISO(now = new Date()) {
  return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;
}

export function suggestDocumentNo(prefix, now = new Date()) {
  const time = `${pad(now.getHours())}${pad(now.getMinutes())}${pad(now.getSeconds())}`;
  return `${prefix}-${todayISO(now).replaceAll("-", "")}-${time}`;
}
