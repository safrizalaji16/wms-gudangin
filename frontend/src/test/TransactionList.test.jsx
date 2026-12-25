import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { beforeEach, expect, it, vi } from "vitest";

vi.mock("../libs/api", () => ({ default: { get: vi.fn(), post: vi.fn(), put: vi.fn(), delete: vi.fn() } }));
vi.mock("../libs/auth", () => ({ getUser: vi.fn() }));
vi.mock("../libs/alert", () => ({ notifySuccess: vi.fn(), alertError: vi.fn(), askCancellationReason: vi.fn() }));

import { askCancellationReason } from "../libs/alert";
import api from "../libs/api";
import { getUser } from "../libs/auth";
import TransactionList from "../pages/TransactionList";
import { transactionPages } from "../pages/transactionPageConfigs";
import { page, respond } from "./fakeApi";

const transaction = (id, status) => ({
  trxInPK: id, trxInNo: `BM-${id}`, status, supplierName: "PT Sumber", warehouseName: "Gudang Utama", trxInDate: "2026-01-02",
  details: [{ totalPcs: 24 }, { totalPcs: 6 }],
});

beforeEach(() => {
  vi.clearAllMocks();
  respond({
    "/inbound": page([transaction("1", "ACTIVE"), transaction("2", "CANCELLED")]),
    "/inbound/1/cancel": {},
    "/warehouses": [{ warehousePK: "w1", warehouseName: "Gudang Utama" }],
  });
});

function open(role, url = "/inbound") {
  getUser.mockReturnValue({ roleCode: role });
  render(<MemoryRouter initialEntries={[url]}><TransactionList config={transactionPages.inbound} /></MemoryRouter>);
}

const rowOf = async (number) => (await screen.findByText(number)).closest("tr");
const listRequests = () => api.get.mock.calls.filter(([path]) => path === "/inbound").map(([, { params }]) => params);

it("shows the total of a transaction and links to its detail", async () => {
  open("WAREHOUSE_STAFF");
  const row = await rowOf("BM-1");
  expect(within(row).getByText("30")).toBeInTheDocument();
  expect(within(row).getByRole("link", { name: "BM-1" })).toHaveAttribute("href", "/inbound/1");
});

it("does not offer cancellation to warehouse staff", async () => {
  open("WAREHOUSE_STAFF");
  await rowOf("BM-1");
  expect(screen.queryByRole("button", { name: "Batalkan" })).not.toBeInTheDocument();
});

it("cancels an active transaction with a reason", async () => {
  askCancellationReason.mockResolvedValue("salah input");
  open("ADMIN");
  expect(within(await rowOf("BM-2")).queryByRole("button", { name: "Batalkan" })).not.toBeInTheDocument();
  await userEvent.click(within(await rowOf("BM-1")).getByRole("button", { name: "Batalkan" }));

  await waitFor(() => expect(api.post).toHaveBeenCalledWith("/inbound/1/cancel", { reason: "salah input" }));
  await waitFor(() => expect(listRequests()).toHaveLength(2));
});

it("cancels nothing when the reason dialog is dismissed", async () => {
  askCancellationReason.mockResolvedValue(null);
  open("OWNER");
  await userEvent.click(within(await rowOf("BM-1")).getByRole("button", { name: "Batalkan" }));
  expect(api.post).not.toHaveBeenCalled();
});

it("restores filters from the address and goes back to page one when they change", async () => {
  open("OWNER", "/inbound?page=1&status=ACTIVE&unknown=x");
  await rowOf("BM-1");
  expect(listRequests()[0]).toEqual({ page: 1, limit: 10, status: "ACTIVE" });

  await userEvent.type(screen.getByLabelText("Cari"), "sumber");
  await waitFor(() => expect(listRequests().at(-1)).toEqual({ page: 1, limit: 10, status: "ACTIVE", search: "sumber" }));
  expect(listRequests()).toHaveLength(2);

  await userEvent.click(screen.getByRole("button", { name: "Reset" }));
  await waitFor(() => expect(listRequests().at(-1)).toEqual({ page: 1, limit: 10 }));
});

it("sorts ascending, then descending, then not at all", async () => {
  open("OWNER");
  await rowOf("BM-1");
  const sort = () => userEvent.click(screen.getByRole("button", { name: "Tanggal" }));

  await sort();
  await waitFor(() => expect(listRequests().at(-1)).toMatchObject({ sortBy: "trxInDate", sortDir: "asc" }));
  expect(screen.getByRole("columnheader", { name: "Tanggal" })).toHaveAttribute("aria-sort", "ascending");
  await sort();
  await waitFor(() => expect(listRequests().at(-1)).toMatchObject({ sortBy: "trxInDate", sortDir: "desc" }));
  await sort();
  await waitFor(() => expect(listRequests().at(-1)).toEqual({ page: 1, limit: 10 }));
});

it("returns to the last page that exists", async () => {
  open("OWNER", "/inbound?page=9");
  await rowOf("BM-1");
  expect(listRequests().map((params) => params.page)).toEqual([9, 1]);
});
