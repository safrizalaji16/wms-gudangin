export const transactionStatuses = {
  ACTIVE: { label: "Aktif", tone: "success" },
  CANCELLED: { label: "Dibatalkan", tone: "danger" },
  RECONCILED: { label: "Disesuaikan", tone: "success" },
};

export const stockStatuses = {
  SAFE: { label: "Aman", tone: "success" },
  LOW: { label: "Menipis", tone: "warning" },
  EMPTY: { label: "Habis", tone: "danger" },
};

export const mutationSources = {
  inbound: "Barang masuk",
  outbound: "Barang keluar",
  inbound_cancel: "Batal barang masuk",
  outbound_cancel: "Batal barang keluar",
  stock_adjustment: "Penyesuaian stok",
  stock_opname: "Stok opname",
};

export const roleLabels = {
  OWNER: "Pemilik",
  ADMIN: "Admin",
  WAREHOUSE_STAFF: "Staf Gudang",
};

export const auditActions = {
  CREATE: { label: "Dibuat", tone: "success" },
  UPDATE: { label: "Diubah", tone: "primary" },
  DELETE: { label: "Dihapus", tone: "danger" },
  STOCK_CHANGE: { label: "Stok diubah", tone: "warning" },
  CANCEL: { label: "Dibatalkan", tone: "danger" },
};

export const auditEntities = {
  inbound: "Barang masuk",
  outbound: "Barang keluar",
  stock_adjustment: "Penyesuaian stok",
  stock_opname: "Stok opname",
  product: "Produk",
  supplier: "Pemasok",
  customer: "Pelanggan",
  warehouse: "Gudang",
  user: "Pengguna",
};
