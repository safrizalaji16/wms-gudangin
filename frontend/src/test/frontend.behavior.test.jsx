import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { beforeEach, describe, expect, it, vi } from "vitest";
import ProtectedRoute from "../components/ProtectedRoute";
import InboundCreate from "../pages/InboundCreate";
import InboundList from "../pages/InboundList";
import OutboundCreate from "../pages/OutboundCreate";
import { canManageMasterData } from "../utils/roles";

vi.mock("../libs/auth", () => ({
  isAuthenticated: vi.fn(),
  getUser: vi.fn(),
}));

vi.mock("../utils/roles", () => ({
  canManageMasterData: vi.fn(),
}));

vi.mock("../libs/alert", () => ({
  alertError: vi.fn(),
  alertSuccess: vi.fn(),
  confirmWithReason: vi.fn(),
}));

vi.mock("../services/masterApi", () => ({
  getProducts: vi.fn(),
  getSuppliers: vi.fn(),
  getWarehouses: vi.fn(),
  getCustomers: vi.fn(),
}));

vi.mock("../services/inboundApi", () => ({
  createInbound: vi.fn(),
  getInboundPage: vi.fn(),
  cancelInbound: vi.fn(),
}));

vi.mock("../services/outboundApi", () => ({
  createOutbound: vi.fn(),
}));

vi.mock("../services/stockApi", () => ({
  getStock: vi.fn(),
}));

import { getProducts, getSuppliers, getWarehouses, getCustomers } from "../services/masterApi";
import { createInbound, getInboundPage } from "../services/inboundApi";
import { createOutbound } from "../services/outboundApi";
import { getStock } from "../services/stockApi";
import { isAuthenticated } from "../libs/auth";

const products = [
  { productPK: "product-1", sku: "SKU-1", productName: "Product One", pcsPerDus: 12 },
  { productPK: "product-2", sku: "SKU-2", productName: "Product Two", pcsPerDus: 10 },
];
const warehouses = [{ warehousePK: "warehouse-1", warehouseName: "Gudang Utama" }];
const suppliers = [{ supplierPK: "supplier-1", supplierName: "Supplier A" }];
const customers = [{ customerPK: "customer-1", customerName: "Customer A" }];

beforeEach(() => {
  vi.clearAllMocks();
  getProducts.mockResolvedValue(products);
  getWarehouses.mockResolvedValue(warehouses);
  getSuppliers.mockResolvedValue(suppliers);
  getCustomers.mockResolvedValue(customers);
  getStock.mockResolvedValue([{ productId: "product-1", totalPcs: 5 }]);
  createInbound.mockResolvedValue({ success: true });
  createOutbound.mockResolvedValue({ success: true });
  canManageMasterData.mockReturnValue(false);
});

function renderWithRouter(ui, initialEntries = ["/"]) {
  return render(<MemoryRouter initialEntries={initialEntries}>{ui}</MemoryRouter>);
}

async function chooseSmartProduct(index, name) {
  const inputs = screen.getAllByPlaceholderText("Cari / tambah Product...");
  await userEvent.clear(inputs[index]);
  await userEvent.type(inputs[index], name);
  await userEvent.click(await screen.findByText(name));
}

async function fillInboundHeader() {
  await userEvent.type(screen.getByLabelText(/inbound no/i), "IN-TEST");
  await userEvent.type(screen.getByLabelText(/^date$/i), "2026-01-01");
  await userEvent.selectOptions(screen.getByLabelText(/supplier/i), "supplier-1");
  await userEvent.selectOptions(screen.getByLabelText(/warehouse/i), "warehouse-1");
}

async function fillOutboundHeader() {
  await userEvent.type(screen.getByLabelText(/outbound no/i), "OUT-TEST");
  await userEvent.type(screen.getByLabelText(/^date$/i), "2026-01-01");
  await userEvent.selectOptions(screen.getByLabelText(/customer/i), "customer-1");
  await userEvent.selectOptions(screen.getByLabelText(/warehouse/i), "warehouse-1");
}

describe("protected routes", () => {
  it("redirects unauthenticated users to login", () => {
    isAuthenticated.mockReturnValue(false);

    renderWithRouter(
      <Routes>
        <Route path="/login" element={<div>Login Page</div>} />
        <Route path="/private" element={<ProtectedRoute><div>Private</div></ProtectedRoute>} />
      </Routes>,
      ["/private"],
    );

    expect(screen.getByText("Login Page")).toBeInTheDocument();
  });

  it("allows authenticated users to access protected content", () => {
    isAuthenticated.mockReturnValue(true);

    renderWithRouter(
      <Routes>
        <Route path="/private" element={<ProtectedRoute><div>Private</div></ProtectedRoute>} />
      </Routes>,
      ["/private"],
    );

    expect(screen.getByText("Private")).toBeInTheDocument();
  });
});

describe("multi-item inbound", () => {
  it("adds and removes rows", async () => {
    renderWithRouter(<InboundCreate />);

    expect(await screen.findByText("Product Details")).toBeInTheDocument();
    expect(screen.getAllByPlaceholderText("Cari / tambah Product...")).toHaveLength(1);

    await userEvent.click(screen.getByRole("button", { name: /add row/i }));
    expect(screen.getAllByPlaceholderText("Cari / tambah Product...")).toHaveLength(2);

    await userEvent.click(screen.getAllByRole("button", { name: /remove/i })[1]);
    expect(screen.getAllByPlaceholderText("Cari / tambah Product...")).toHaveLength(1);
  });

  it("blocks duplicate products", async () => {
    renderWithRouter(<InboundCreate />);
    await screen.findByText("Product Details");
    await fillInboundHeader();

    await userEvent.click(screen.getByRole("button", { name: /add row/i }));
    await chooseSmartProduct(0, "Product One");
    await chooseSmartProduct(1, "Product One");
    const qtyInputs = screen.getAllByLabelText(/qty pcs/i);
    await userEvent.clear(qtyInputs[0]);
    await userEvent.type(qtyInputs[0], "1");
    await userEvent.clear(qtyInputs[1]);
    await userEvent.type(qtyInputs[1], "1");
    await userEvent.click(screen.getByRole("button", { name: /save inbound/i }));

    expect(await screen.findByText(/duplicate products/i)).toBeInTheDocument();
    expect(createInbound).not.toHaveBeenCalled();
  });

  it("blocks zero quantity rows", async () => {
    renderWithRouter(<InboundCreate />);
    await screen.findByText("Product Details");
    await fillInboundHeader();

    await chooseSmartProduct(0, "Product One");
    await userEvent.click(screen.getByRole("button", { name: /save inbound/i }));

    expect(await screen.findByText(/quantity must be greater than zero/i)).toBeInTheDocument();
    expect(createInbound).not.toHaveBeenCalled();
  });
});

describe("multi-item outbound", () => {
  it("adds and removes rows and shows available stock", async () => {
    renderWithRouter(<OutboundCreate />);
    await screen.findByText("Product Details");

    await userEvent.selectOptions(screen.getByLabelText(/warehouse/i), "warehouse-1");
    await waitFor(() => expect(getStock).toHaveBeenCalledWith("warehouse-1"));
    await chooseSmartProduct(0, "Product One");

    expect(screen.getByText("Available PCS")).toBeInTheDocument();
    expect(screen.getByText("5")).toBeInTheDocument();

    await userEvent.click(screen.getByRole("button", { name: /add row/i }));
    expect(screen.getAllByPlaceholderText("Cari / tambah Product...")).toHaveLength(2);
    await userEvent.click(screen.getAllByRole("button", { name: /remove/i })[1]);
    expect(screen.getAllByPlaceholderText("Cari / tambah Product...")).toHaveLength(1);
  });

  it("blocks insufficient requested quantity", async () => {
    renderWithRouter(<OutboundCreate />);
    await screen.findByText("Product Details");
    await fillOutboundHeader();

    await chooseSmartProduct(0, "Product One");
    await userEvent.clear(screen.getByLabelText(/qty pcs/i));
    await userEvent.type(screen.getByLabelText(/qty pcs/i), "6");
    await userEvent.click(screen.getByRole("button", { name: /save outbound/i }));

    expect(await screen.findByText(/requested quantity exceeds available stock/i)).toBeInTheDocument();
    expect(createOutbound).not.toHaveBeenCalled();
  });
});

describe("role and cancellation UI", () => {
  it("hides active cancellation action for warehouse staff", async () => {
    canManageMasterData.mockReturnValue(false);
    getInboundPage.mockResolvedValue({
      items: [{ trxInPK: "in-1", trxInNo: "IN-1", status: "ACTIVE", details: [] }],
      total: 1,
      page: 1,
      limit: 10,
      totalPages: 1,
    });

    renderWithRouter(<InboundList />);

    expect(await screen.findByText("IN-1")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /^cancel$/i })).not.toBeInTheDocument();
  });

  it("shows cancel for active owner rows but not cancelled rows", async () => {
    canManageMasterData.mockReturnValue(true);
    getInboundPage.mockResolvedValue({
      items: [
        { trxInPK: "in-1", trxInNo: "IN-1", status: "ACTIVE", details: [] },
        { trxInPK: "in-2", trxInNo: "IN-2", status: "CANCELLED", details: [] },
      ],
      total: 2,
      page: 1,
      limit: 10,
      totalPages: 1,
    });

    renderWithRouter(<InboundList />);

    const activeRow = (await screen.findByText("IN-1")).closest("tr");
    const cancelledRow = screen.getByText("IN-2").closest("tr");
    expect(within(activeRow).getByRole("button", { name: /^cancel$/i })).toBeInTheDocument();
    expect(within(cancelledRow).queryByRole("button", { name: /^cancel$/i })).not.toBeInTheDocument();
  });
});
