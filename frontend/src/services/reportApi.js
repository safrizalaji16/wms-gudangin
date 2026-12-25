import { api } from "./api";

function fileName(response, fallback) {
  const match = /filename="?([^";]+)"?/.exec(response.headers["content-disposition"] || "");
  return match ? match[1] : fallback;
}

// A file request also receives its error message as a file.
async function withReadableError(error) {
  const body = error.response?.data;
  if (body instanceof Blob) {
    error.response.data = await body.text().then(JSON.parse).catch(() => null);
  }
  throw error;
}

function saveFile(blob, name) {
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = name;
  link.click();
  URL.revokeObjectURL(url);
}

async function downloadReport(path, format, filters) {
  const params = Object.fromEntries(Object.entries(filters).filter(([, value]) => value !== ""));
  const response = await api
    .get(path, { params: { ...params, format }, responseType: "blob" })
    .catch(withReadableError);
  saveFile(response.data, fileName(response, `laporan.${format}`));
}

export const downloadStockReport = (format, filters) => downloadReport("/reports/stock", format, filters);

export const downloadMutationReport = (format, filters) => downloadReport("/reports/stock-mutations", format, filters);
