import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Link, MemoryRouter, Route, Routes } from "react-router-dom";
import { beforeEach, expect, it, vi } from "vitest";

vi.mock("../libs/api", () => ({ default: { get: vi.fn(), post: vi.fn(), put: vi.fn(), delete: vi.fn() } }));
vi.mock("../libs/auth", () => ({ getUser: () => ({ roleCode: "OWNER" }) }));

import api from "../libs/api";
import TransactionDetail from "../pages/TransactionDetail";
import { transactionPages } from "../pages/transactionPageConfigs";

const transaction = (id, changes) => ({ trxInPK: id, trxInNo: `BM-${id}`, status: "ACTIVE", details: [], ...changes });
const response = (data) => ({ data: { data } });

function open(id) {
  render(
    <MemoryRouter initialEntries={[`/inbound/${id}`]}>
      <Link to="/inbound/new">Berikutnya</Link>
      <Routes><Route path="/inbound/:id" element={<TransactionDetail config={transactionPages.inbound} />} /></Routes>
    </MemoryRouter>
  );
}

beforeEach(() => vi.clearAllMocks());

it("does not overwrite the current transaction with an older response", async () => {
  let resolveOld;
  api.get
    .mockImplementationOnce(() => new Promise((resolve) => { resolveOld = resolve; }))
    .mockResolvedValue(response(transaction("new")));
  open("old");
  await userEvent.click(screen.getByText("Berikutnya"));
  expect(await screen.findByRole("heading", { name: "BM-new" })).toBeInTheDocument();
  await act(async () => resolveOld(response(transaction("old"))));
  expect(screen.queryByText("BM-old")).not.toBeInTheDocument();
});

it("explains a cancellation and does not offer another one", async () => {
  api.get.mockResolvedValue(response(transaction("1", {
    status: "CANCELLED", cancellationReason: "salah gudang", cancelledAt: "2026-01-02T03:04:05Z",
  })));
  open("1");
  expect(await screen.findByText("Alasan: salah gudang")).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Batalkan Transaksi" })).not.toBeInTheDocument();
});
