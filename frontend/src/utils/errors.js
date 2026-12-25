const FALLBACK_MESSAGE = "Terjadi kesalahan. Silakan coba lagi.";

// The API reports invalid fields as a map of field path to message.
export function fieldErrors(error) {
  const errors = error?.response?.data?.errors;
  return errors && typeof errors === "object" && !Array.isArray(errors) ? errors : {};
}

export function extractApiError(error) {
  if (error?.response) {
    const invalidFields = Object.values(fieldErrors(error));
    if (invalidFields.length > 0) return invalidFields.join(", ");
    return error.response.data?.message || FALLBACK_MESSAGE;
  }
  if (error?.code === "ECONNABORTED") return "Server terlalu lama merespons. Silakan coba lagi.";
  if (error?.isAxiosError) return "Tidak dapat terhubung ke server. Periksa koneksi Anda lalu coba lagi.";
  return FALLBACK_MESSAGE;
}
