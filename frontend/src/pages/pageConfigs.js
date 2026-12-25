import { createElement } from "react";
import ReferenceText from "../components/ReferenceText";
import { customerApi, productApi, supplierApi, warehouseApi } from "../services/masterApi";
import { formatNumber } from "../utils/format";

const idColumn = (key, header) => ({
  key,
  header,
  render: (row) => createElement(ReferenceText, { value: row[key] }),
});

// Suppliers, customers and warehouses are a name with an ID.
const namedMaster = ({ name, subtitle, api, idKey, nameKey, nameLabel, idLabel }) => ({
  name,
  subtitle,
  searchPlaceholder: nameLabel,
  api,
  idKey,
  nameKey,
  fields: [{ name: nameKey, label: nameLabel, required: true, maxLength: 255 }],
  columns: [{ key: nameKey, header: nameLabel, sortKey: nameKey }, idColumn(idKey, idLabel)],
});

export const masterPages = {
  products: {
    name: "Produk",
    subtitle: "Kelola SKU, isi per dus, dan batas stok minimum.",
    searchPlaceholder: "Nama atau SKU",
    api: productApi,
    idKey: "productPK",
    nameKey: "productName",
    fields: [
      { name: "sku", label: "SKU", required: true, maxLength: 100, helper: "Kode unik produk, misalnya nomor barcode." },
      { name: "productName", label: "Nama produk", required: true, maxLength: 255 },
      { name: "pcsPerDus", label: "Isi per dus (pcs)", type: "number", min: 1, max: 100000, initial: 1, required: true },
      {
        name: "minStockPcs",
        label: "Stok minimum (pcs)",
        type: "number",
        min: 0,
        initial: 0,
        required: true,
        helper: "Produk ditandai Menipis saat stoknya sama dengan atau di bawah angka ini.",
      },
    ],
    columns: [
      { key: "sku", header: "SKU", sortKey: "sku", nowrap: true },
      { key: "productName", header: "Nama produk", sortKey: "productName" },
      { key: "pcsPerDus", header: "Isi/Dus", align: "right", sortKey: "pcsPerDus", render: (row) => formatNumber(row.pcsPerDus) },
      { key: "minStockPcs", header: "Stok Minimum", align: "right", sortKey: "minStockPcs", render: (row) => formatNumber(row.minStockPcs) },
      idColumn("productPK", "ID Produk"),
    ],
  },
  suppliers: namedMaster({
    name: "Pemasok",
    subtitle: "Kelola pemasok untuk transaksi barang masuk.",
    api: supplierApi,
    idKey: "supplierPK",
    nameKey: "supplierName",
    nameLabel: "Nama pemasok",
    idLabel: "ID Pemasok",
  }),
  customers: namedMaster({
    name: "Pelanggan",
    subtitle: "Kelola pelanggan untuk transaksi barang keluar.",
    api: customerApi,
    idKey: "customerPK",
    nameKey: "customerName",
    nameLabel: "Nama pelanggan",
    idLabel: "ID Pelanggan",
  }),
  warehouses: namedMaster({
    name: "Gudang",
    subtitle: "Kelola lokasi gudang untuk transaksi dan laporan stok.",
    api: warehouseApi,
    idKey: "warehousePK",
    nameKey: "warehouseName",
    nameLabel: "Nama gudang",
    idLabel: "ID Gudang",
  }),
};
