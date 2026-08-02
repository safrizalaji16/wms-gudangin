export function formatDate(value) {
  if (!value) return "-";
  const raw = value.Time || value.time || value;
  if (!raw) return "-";
  const date = new Date(raw);
  if (Number.isNaN(date.getTime())) return "-";
  return date.toLocaleDateString("id-ID");
}

export function extractApiError(error) {
  const data = error?.response?.data;
  if (!data) return error?.message || "Request failed";
  if (data.errors && typeof data.errors === "object" && !Array.isArray(data.errors)) {
    return Object.values(data.errors).join(", ");
  }
  if (Array.isArray(data.errors) && data.errors.length > 0) {
    return data.errors.join(", ");
  }
  return data.message || "Request failed";
}

export function toPaginatedPayload(data, fallbackPage = 1, fallbackLimit = 10) {
  if (data?.items) return data;
  const items = Array.isArray(data) ? data : [];
  return {
    items,
    total: items.length,
    page: fallbackPage,
    limit: fallbackLimit,
    totalPages: items.length > 0 ? 1 : 0,
  };
}
