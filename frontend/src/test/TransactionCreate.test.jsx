import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("../libs/api", () => ({ default: { get: vi.fn(), post: vi.fn(), put: vi.fn(), delete: vi.fn() } }));
vi.mock("../libs/alert", () => ({ notifySuccess: vi.fn(), confirmAction: vi.fn() }));

import api from "../libs/api";
import TransactionCreate from "../pages/TransactionCreate";
import { transactionPages } from "../pages/transactionPageConfigs";
import { apiError, respond } from "./fakeApi";

const responses = {
  "/products": [
    { productPK: "p1", sku: "SKU-1", productName: "Beras", pcsPerDus: 12 },
    { productPK: "p2", sku: "SKU-2", productName: "Gula", pcsPerDus: 10 },
  ],
  "/suppliers": [{ supplierPK: "s1", supplierName: "PT Sumber" }],
  "/customers": [{ customerPK: "c1", customerName: "Toko Jaya" }],
  "/warehouses": [{ warehousePK: "w1", warehouseName: "Gudang Utama" }],
  "/stock": [{ productId: "p1", totalPcs: 5 }],
  "/inbound": {},
  "/outbound": {},
  "/stock-adjustments": {},
  "/stock-opnames": {},
};

beforeEach(() => {
  vi.clearAllMocks();
  respond(responses);
});

const row = (number) => screen.getByRole("group", { name: `Barang ${number}` });

async function open(config) {
  render(<MemoryRouter><TransactionCreate config={config} /></MemoryRouter>);
  await userEvent.selectOptions(await screen.findByLabelText(/^gudang/i), await screen.findByRole("option", { name: "Gudang Utama" }));
}

async function fillRow(number, product, { dus, pcs } = {}) {
  await userEvent.type(within(row(number)).getByRole("combobox", { name: /produk/i }), `${product}{Enter}`);
  if (dus !== undefined) await userEvent.type(within(row(number)).getByLabelText("Dus"), String(dus));
  if (pcs !== undefined) await userEvent.type(within(row(number)).getByLabelText("Pcs"), String(pcs));
}

const save = () => userEvent.click(screen.getByRole("button", { name: "Simpan" }));
const sentPayload = () => api.post.mock.calls[0][1];

describe("barang masuk", () => {
  async function openInbound() {
    await open(transactionPages.inbound);
    await userEvent.selectOptions(screen.getByLabelText(/pemasok/i), "PT Sumber");
  }

  it("sends every row with its dus and pcs", async () => {
    await openInbound();
    await fillRow(1, "Beras", { dus: 2, pcs: 5 });
    expect(within(row(1)).getByText("29")).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "Tambah Baris" }));
    await fillRow(2, "SKU-2", { pcs: 3 });
    await save();

    await waitFor(() => expect(api.post).toHaveBeenCalledTimes(1));
    expect(sentPayload()).toMatchObject({
      trxInNo: expect.stringMatching(/^BM-\d{8}-\d{6}$/),
      trxInDate: expect.stringMatching(/^\d{4}-\d{2}-\d{2}$/),
      trxInSupplId: "s1",
      whsId: "w1",
      details: [
        { trxInDProductId: "p1", trxInDQtyDus: 2, trxInDQtyPcs: 5 },
        { trxInDProductId: "p2", trxInDQtyDus: 0, trxInDQtyPcs: 3 },
      ],
    });
  });

  it("removes the chosen row and keeps the others", async () => {
    await openInbound();
    await fillRow(1, "Beras", { pcs: 1 });
    await userEvent.click(screen.getByRole("button", { name: "Tambah Baris" }));
    await fillRow(2, "Gula", { pcs: 2 });
    await userEvent.click(screen.getByRole("button", { name: "Hapus barang 1" }));

    expect(within(row(1)).getByRole("combobox")).toHaveValue("Gula");
    expect(within(row(1)).getByLabelText("Pcs")).toHaveValue(2);
    expect(screen.getByRole("button", { name: "Hapus barang 1" })).toBeDisabled();
  });

  it("refuses a product that is listed twice", async () => {
    await openInbound();
    await fillRow(1, "Beras", { pcs: 1 });
    await userEvent.click(screen.getByRole("button", { name: "Tambah Baris" }));
    await fillRow(2, "Beras", { pcs: 1 });
    await save();

    expect(within(row(2)).getByText(/sudah ada di baris lain/i)).toBeInTheDocument();
    expect(api.post).not.toHaveBeenCalled();
  });

  it("refuses an empty quantity", async () => {
    await openInbound();
    await fillRow(1, "Beras");
    await save();

    expect(within(row(1)).getByText(/lebih dari nol/i)).toBeInTheDocument();
    expect(api.post).not.toHaveBeenCalled();
  });

  it("keeps the form when the API refuses the document", async () => {
    respond({ ...responses, "/inbound": apiError(409, "Nomor barang masuk sudah dipakai") });
    await openInbound();
    await fillRow(1, "Beras", { pcs: 1 });
    await save();

    expect(await screen.findByText("Nomor barang masuk sudah dipakai")).toBeInTheDocument();
    expect(within(row(1)).getByRole("combobox")).toHaveValue("Beras");
    expect(screen.getByRole("button", { name: "Simpan" })).toBeEnabled();
  });
});

describe("barang keluar", () => {
  it("shows the stock and refuses more than is available", async () => {
    await open(transactionPages.outbound);
    await userEvent.selectOptions(screen.getByLabelText(/pelanggan/i), "Toko Jaya");
    await fillRow(1, "Beras", { pcs: 6 });

    expect(within(row(1)).getByText("Stok tersedia")).toBeInTheDocument();
    expect(within(row(1)).getByText("Stok tidak cukup")).toBeInTheDocument();
    await save();
    expect(within(row(1)).getByText(/tersedia 5 pcs/i)).toBeInTheDocument();
    expect(api.post).not.toHaveBeenCalled();
  });
});

describe("penyesuaian stok", () => {
  it("sends a reduction as a negative quantity", async () => {
    await open(transactionPages.stockAdjustments);
    await fillRow(1, "Beras", { pcs: 2 });
    await userEvent.selectOptions(within(row(1)).getByLabelText("Jenis"), "Kurangi");
    expect(within(row(1)).getByText("3")).toBeInTheDocument();
    await save();

    await waitFor(() => expect(api.post).toHaveBeenCalledTimes(1));
    expect(sentPayload().items).toEqual([{ productId: "p1", qtyPcs: -2 }]);
  });

  it("refuses to make the stock negative", async () => {
    await open(transactionPages.stockAdjustments);
    await fillRow(1, "Beras", { dus: 1 });
    await userEvent.selectOptions(within(row(1)).getByLabelText("Jenis"), "Kurangi");
    await save();

    expect(within(row(1)).getByText("Stok hanya 5 pcs.")).toBeInTheDocument();
    expect(api.post).not.toHaveBeenCalled();
  });
});

describe("stok opname", () => {
  it("fills the rows from the warehouse and tells a zero from an uncounted row", async () => {
    await open(transactionPages.stockOpnames);
    const fill = screen.getByRole("button", { name: "Isi dari Stok Gudang" });
    await waitFor(() => expect(fill).toBeEnabled());
    await userEvent.click(fill);
    expect(within(row(1)).getByRole("combobox")).toHaveValue("Beras");
    expect(screen.queryByRole("group", { name: "Barang 2" })).not.toBeInTheDocument();

    await save();
    expect(within(row(1)).getByText(/isi hasil hitung/i)).toBeInTheDocument();

    await userEvent.type(within(row(1)).getByLabelText("Pcs"), "0");
    expect(within(row(1)).getByText("Selisih −5")).toBeInTheDocument();
    await save();
    await waitFor(() => expect(api.post).toHaveBeenCalledTimes(1));
    expect(sentPayload().items).toEqual([{ productId: "p1", countedPcs: 0 }]);
  });
});
