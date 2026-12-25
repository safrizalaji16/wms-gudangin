let lastRowId = 0;

export const newItem = (values) => {
  lastRowId += 1;
  return { rowId: lastRowId, productId: "", direction: "in", qtyDus: "", qtyPcs: "", ...values };
};

export const isBlankQuantity = (item) => item.qtyDus === "" && item.qtyPcs === "";

export function totalPcs(item, product) {
  const pcs = Number(item.qtyDus || 0) * (product?.pcsPerDus || 1) + Number(item.qtyPcs || 0);
  return item.direction === "out" ? -pcs : pcs;
}

// Returns a message per invalid row, keyed by row ID.
export function validateItems(items, { productsById, availableOf, validateQuantity }) {
  const errors = {};
  const seen = new Set();
  items.forEach((item) => {
    if (!item.productId) {
      errors[item.rowId] = "Pilih produk.";
    } else if (seen.has(item.productId)) {
      errors[item.rowId] = "Produk ini sudah ada di baris lain.";
    } else {
      const message = validateQuantity(totalPcs(item, productsById.get(item.productId)), availableOf(item.productId), item);
      if (message) errors[item.rowId] = message;
    }
    seen.add(item.productId);
  });
  return errors;
}
