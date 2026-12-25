import Swal from "sweetalert2";

const dialogClasses = {
  popup: "dialog-popup",
  title: "dialog-title",
  actions: "dialog-actions",
  input: "form-control dialog-input",
  confirmButton: "btn btn-primary",
  cancelButton: "btn btn-outline",
};

const dangerClasses = { ...dialogClasses, confirmButton: "btn btn-danger" };

const dialog = Swal.mixin({
  buttonsStyling: false,
  reverseButtons: true,
  confirmButtonText: "Tutup",
  cancelButtonText: "Batal",
  customClass: dialogClasses,
});

const toast = Swal.mixin({
  toast: true,
  position: "top-end",
  showConfirmButton: false,
  timer: 3500,
  timerProgressBar: true,
});

// Messages can hold names typed by users, so they always go through the
// escaped `text` and `titleText` options, never `title` or `html`.
export const notifySuccess = (message) => {
  toast.fire({ icon: "success", titleText: message });
};

export const alertError = (message) =>
  dialog.fire({ icon: "error", titleText: "Tidak berhasil", text: message });

export const confirmAction = async ({ title, text, confirmText }) => {
  const result = await dialog.fire({
    icon: "warning",
    titleText: title,
    text,
    showCancelButton: true,
    confirmButtonText: confirmText,
    customClass: dangerClasses,
  });
  return result.isConfirmed;
};

export const askCancellationReason = async (documentName) => {
  const result = await dialog.fire({
    icon: "warning",
    titleText: `Batalkan ${documentName}?`,
    text: "Stok akan dikembalikan seperti sebelum transaksi ini. Pembatalan tidak dapat diurungkan.",
    input: "textarea",
    inputLabel: "Alasan pembatalan",
    inputAttributes: { maxlength: "500" },
    inputValidator: (value) => (value?.trim() ? null : "Alasan pembatalan wajib diisi"),
    showCancelButton: true,
    confirmButtonText: "Batalkan Transaksi",
    cancelButtonText: "Kembali",
    customClass: dangerClasses,
  });
  return result.isConfirmed ? result.value.trim() : null;
};
