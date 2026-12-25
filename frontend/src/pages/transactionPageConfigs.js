import { createElement } from "react";
import { StatusBadge } from "../components/Badge";
import { customerApi, supplierApi } from "../services/masterApi";
import { inboundApi, outboundApi, stockAdjustmentApi, stockOpnameApi } from "../services/transactionApi";
import { isBlankQuantity } from "../utils/documentItems";
import { formatDate, formatDateTime, formatNumber, formatSignedNumber } from "../utils/format";

const QUANTITY_REQUIRED = "Jumlah harus lebih dari nol.";

const numberColumn = (key, header, format = formatNumber) => ({
  key,
  header,
  align: "right",
  render: (row) => format(row[key]),
});

const productColumns = [
  { key: "productSku", header: "SKU", nowrap: true },
  { key: "productName", header: "Produk" },
];

const statusColumn = {
  key: "status",
  header: "Status",
  sortKey: "status",
  render: (row) => createElement(StatusBadge, { value: row.status }),
};

const createdByField = {
  key: "createdByName",
  label: "Dibuat Oleh",
  format: (value, row) => value || row.createdByEmail,
};

const createdAtField = { key: "createdAt", label: "Waktu Dicatat", format: formatDateTime };

const sumPcs = (row) => formatNumber(row.details.reduce((total, item) => total + item.totalPcs, 0));

// Inbound and outbound are the same document with different field prefixes. The
// outbound customer still travels as `trxOutSupplId`, a name inherited from the
// first version of the schema.
function goodsConfig({ prefix, name, path, api, partner, create }) {
  const field = (suffix) => `${prefix}${suffix}`;

  return {
    name,
    path,
    api,
    idKey: field("PK"),
    noKey: field("No"),
    itemsKey: "details",
    itemKey: field("DPK"),
    filterNames: ["search", "status", "warehouseId", "startDate", "endDate"],
    searchPlaceholder: `Nomor atau nama ${partner.label.toLowerCase()}`,
    columns: [
      { key: field("Date"), header: "Tanggal", sortKey: field("Date"), nowrap: true, render: (row) => formatDate(row[field("Date")]) },
      { key: partner.nameKey, header: partner.label, sortKey: partner.nameKey },
      { key: "warehouseName", header: "Gudang", sortKey: "warehouseName" },
      { key: "itemCount", header: "Produk", align: "right", render: (row) => formatNumber(row.details.length) },
      { key: "totalPcs", header: "Total Pcs", align: "right", render: sumPcs },
      statusColumn,
    ],
    fields: [
      { key: field("Date"), label: "Tanggal Transaksi", format: formatDate },
      { key: partner.nameKey, label: partner.label },
      { key: "warehouseName", label: "Gudang" },
      createdAtField,
      { key: field("Notes"), label: "Catatan" },
    ],
    itemColumns: [
      ...productColumns,
      numberColumn(field("DQtyDus"), "Dus"),
      numberColumn(field("DQtyPcs"), "Pcs"),
      numberColumn("pcsPerDus", "Isi/Dus"),
      numberColumn("totalPcs", "Total Pcs"),
    ],
    create: {
      ...create,
      partner,
      dated: true,
      noteMaxLength: 255,
      toPayload: ({ number, date, partnerId, warehouseId, note, items }) => ({
        [field("No")]: number,
        [field("Date")]: date,
        [field("SupplId")]: partnerId,
        whsId: warehouseId,
        [field("Notes")]: note,
        details: items.map((item) => ({
          [field("DProductId")]: item.productId,
          [field("DQtyDus")]: Number(item.qtyDus || 0),
          [field("DQtyPcs")]: Number(item.qtyPcs || 0),
        })),
      }),
    },
  };
}

export const transactionPages = {
  inbound: goodsConfig({
    prefix: "trxIn",
    name: "Barang Masuk",
    path: "/inbound",
    api: inboundApi,
    partner: { label: "Pemasok", nameKey: "supplierName", idKey: "supplierPK", load: supplierApi.all },
    create: {
      numberPrefix: "BM",
      subtitle: "Catat penerimaan barang. Stok gudang tujuan bertambah saat disimpan.",
      warehouseLabel: "Gudang Tujuan",
      validateQuantity: (total) => (total > 0 ? "" : QUANTITY_REQUIRED),
    },
  }),

  outbound: goodsConfig({
    prefix: "trxOut",
    name: "Barang Keluar",
    path: "/outbound",
    api: outboundApi,
    partner: { label: "Pelanggan", nameKey: "customerName", idKey: "customerPK", load: customerApi.all },
    create: {
      numberPrefix: "BK",
      subtitle: "Catat pengeluaran barang. Stok gudang asal berkurang saat disimpan.",
      warehouseLabel: "Gudang Asal",
      usesStock: true,
      describeStock: (total, available) => ({
        label: "Stok tersedia",
        value: formatNumber(available),
        hint: total > available ? "Stok tidak cukup" : "",
        isProblem: total > available,
      }),
      validateQuantity: (total, available) => {
        if (total <= 0) return QUANTITY_REQUIRED;
        return total > available ? `Stok tidak cukup: tersedia ${formatNumber(available)} pcs.` : "";
      },
    },
  }),

  stockAdjustments: {
    name: "Penyesuaian Stok",
    path: "/stock-adjustments",
    api: stockAdjustmentApi,
    idKey: "adjustmentId",
    noKey: "adjustmentNo",
    itemsKey: "items",
    itemKey: "adjustmentItemId",
    filterNames: ["search", "warehouseId", "startDate", "endDate"],
    searchPlaceholder: "Nomor atau catatan",
    columns: [
      { key: "createdAt", header: "Waktu", render: (row) => formatDateTime(row.createdAt) },
      { key: "warehouseName", header: "Gudang" },
      { key: "createdByName", header: "Dibuat Oleh", render: (row) => createdByField.format(row.createdByName, row) || "-" },
      { key: "note", header: "Catatan" },
    ],
    fields: [{ key: "warehouseName", label: "Gudang" }, createdByField, createdAtField, { key: "note", label: "Catatan" }],
    itemColumns: [
      ...productColumns,
      numberColumn("qtyPcs", "Perubahan (Pcs)", formatSignedNumber),
      numberColumn("balanceAfterPcs", "Stok Setelahnya"),
    ],
    create: {
      numberPrefix: "PS",
      subtitle: "Koreksi stok karena barang rusak, hilang, atau salah catat.",
      warehouseLabel: "Gudang",
      noteLabel: "Alasan penyesuaian",
      hasDirection: true,
      usesStock: true,
      describeStock: (total, available) => ({
        label: "Stok setelahnya",
        value: formatNumber(available + total),
        hint: available + total < 0 ? "Stok menjadi minus" : `Sekarang ${formatNumber(available)}`,
        isProblem: available + total < 0,
      }),
      validateQuantity: (total, available) => {
        if (total === 0) return QUANTITY_REQUIRED;
        return available + total < 0 ? `Stok hanya ${formatNumber(available)} pcs.` : "";
      },
      toPayload: ({ number, warehouseId, note, items }) => ({
        adjustmentNo: number,
        warehouseId,
        note,
        items: items.map((item) => ({ productId: item.productId, qtyPcs: item.totalPcs })),
      }),
    },
  },

  stockOpnames: {
    name: "Stok Opname",
    path: "/stock-opnames",
    api: stockOpnameApi,
    idKey: "opnameId",
    noKey: "opnameNo",
    itemsKey: "items",
    itemKey: "opnameItemId",
    filterNames: ["search", "warehouseId", "startDate", "endDate"],
    searchPlaceholder: "Nomor atau catatan",
    columns: [
      { key: "createdAt", header: "Waktu", render: (row) => formatDateTime(row.createdAt) },
      { key: "warehouseName", header: "Gudang" },
      { key: "createdByName", header: "Dibuat Oleh", render: (row) => createdByField.format(row.createdByName, row) || "-" },
      { key: "note", header: "Catatan" },
      { ...statusColumn, sortKey: undefined },
    ],
    fields: [{ key: "warehouseName", label: "Gudang" }, createdByField, createdAtField, { key: "note", label: "Catatan" }],
    itemColumns: [
      ...productColumns,
      numberColumn("systemPcs", "Stok Sistem"),
      numberColumn("countedPcs", "Hasil Hitung"),
      numberColumn("differencePcs", "Selisih", formatSignedNumber),
    ],
    create: {
      numberPrefix: "SO",
      numberMaxLength: 96,
      subtitle: "Masukkan hasil hitung fisik. Selisih dengan stok sistem disesuaikan otomatis.",
      warehouseLabel: "Gudang",
      canFillFromStock: true,
      usesStock: true,
      describeStock: (total, available, item) => ({
        label: "Stok sistem",
        value: formatNumber(available),
        hint: isBlankQuantity(item) ? "Belum dihitung" : `Selisih ${formatSignedNumber(total - available)}`,
      }),
      validateQuantity: (total, available, item) =>
        isBlankQuantity(item) ? "Isi hasil hitung. Tulis 0 bila barangnya tidak ada." : "",
      toPayload: ({ number, warehouseId, note, items }) => ({
        opnameNo: number,
        warehouseId,
        note,
        items: items.map((item) => ({ productId: item.productId, countedPcs: item.totalPcs })),
      }),
    },
  },
};
