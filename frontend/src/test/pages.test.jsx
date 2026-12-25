import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("../libs/api", () => ({
  default: { get: vi.fn(), post: vi.fn(), put: vi.fn(), delete: vi.fn() },
  apiURL: (path) => `/api${path}`,
}));
vi.mock("../libs/auth", () => ({
  getUser: vi.fn(), isAuthenticated: vi.fn(), saveAuth: vi.fn(), saveUser: vi.fn(), clearAuth: vi.fn(),
}));
vi.mock("../libs/alert", () => ({ notifySuccess: vi.fn(), alertError: vi.fn(), confirmAction: vi.fn() }));

import App from "../App";
import { alertError, confirmAction } from "../libs/alert";
import api from "../libs/api";
import { clearAuth, getUser, isAuthenticated, saveAuth } from "../libs/auth";
import { apiError, page, respond } from "./fakeApi";

const user = (roleCode) => ({ userId: "u1", name: "Rina", email: "rina@example.com", roleCode, isActive: true });
const products = [{ productPK: "p1", sku: "SKU-1", productName: "Beras", pcsPerDus: 12, minStockPcs: 24 }];
const dashboard = {
  totals: { products: 3, warehouses: 1, suppliers: 1, customers: 1, stockPcs: 1500, lowStock: 1, emptyStock: 2 },
  lowStock: [{ productId: "p1", productSku: "SKU-1", productName: "Beras", totalPcs: 0, minStockPcs: 24 }],
  movement: [{ date: "2026-01-01", inPcs: 0, outPcs: 0 }, { date: "2026-01-02", inPcs: 1200, outPcs: 30 }],
  recentInbound: [],
  recentOutbound: [],
};

function open(url, { role = "OWNER", signedIn = true, responses = {} } = {}) {
  getUser.mockReturnValue(user(role));
  isAuthenticated.mockReturnValue(signedIn);
  respond({ "/auth/me": user(role), "/dashboard": dashboard, "/products": products, "/warehouses": [], ...responses });
  render(<MemoryRouter initialEntries={[url]}><App /></MemoryRouter>);
}

beforeEach(() => vi.clearAllMocks());

describe("access", () => {
  it("sends a visitor to the login page and then to the requested page", async () => {
    open("/products", { signedIn: false, responses: { "/auth/login": { token: "t", user: user("OWNER") } } });
    saveAuth.mockImplementation(() => isAuthenticated.mockReturnValue(true));
    expect(screen.queryByRole("heading", { name: "Produk" })).not.toBeInTheDocument();

    await userEvent.type(screen.getByLabelText(/email/i), "rina@example.com");
    await userEvent.type(screen.getByLabelText(/password/i), "rahasia123");
    await userEvent.click(screen.getByRole("button", { name: "Masuk" }));

    expect(await screen.findByRole("heading", { name: "Produk" })).toBeInTheDocument();
    expect(saveAuth).toHaveBeenCalledWith("t", user("OWNER"));
  });

  it("shows why a login failed", async () => {
    open("/login", { signedIn: false, responses: { "/auth/login": apiError(401, "Email atau password salah") } });
    await userEvent.type(screen.getByLabelText(/email/i), "rina@example.com");
    await userEvent.type(screen.getByLabelText(/password/i), "salah");
    await userEvent.click(screen.getByRole("button", { name: "Masuk" }));
    expect(await screen.findByText("Email atau password salah")).toBeInTheDocument();
    expect(saveAuth).not.toHaveBeenCalled();
  });

  // The session was still open when the application loaded.
  it("stays on the login page after a logout", async () => {
    open("/");
    clearAuth.mockImplementationOnce(() => isAuthenticated.mockReturnValue(false));
    await userEvent.click(await screen.findByRole("button", { name: "Keluar" }));
    expect(await screen.findByRole("button", { name: "Masuk" })).toBeInTheDocument();
    expect(clearAuth).toHaveBeenCalledOnce();
  });

  it("keeps user management away from an admin", async () => {
    open("/users", { role: "ADMIN" });
    expect(await screen.findByText("Akses dibatasi")).toBeInTheDocument();
    expect(screen.queryByRole("link", { name: "Pengguna" })).not.toBeInTheDocument();
    expect(api.get).not.toHaveBeenCalledWith("/users", expect.anything());
  });
});

describe("dashboard", () => {
  it("shows totals and offers the chart as a table", async () => {
    open("/");
    expect(await screen.findByText("1.500 pcs")).toBeInTheDocument();
    expect(screen.getByText("3 produk")).toBeInTheDocument();
    expect(screen.getByRole("img", { name: "2 Jan 2026: masuk 1.200 pcs, keluar 30 pcs" })).toBeInTheDocument();

    await userEvent.click(screen.getByRole("button", { name: "Lihat tabel" }));
    expect(within(screen.getByText("2 Jan 2026").closest("tr")).getByText("1.200")).toBeInTheDocument();
  });

  it("offers a retry when loading fails", async () => {
    open("/", { responses: { "/dashboard": apiError(500, "Terjadi kesalahan pada server") } });
    expect(await screen.findByText("Terjadi kesalahan pada server")).toBeInTheDocument();
    respond({ "/dashboard": dashboard });
    await userEvent.click(screen.getByRole("button", { name: "Coba lagi" }));
    expect(await screen.findByText("1.500 pcs")).toBeInTheDocument();
  });
});

describe("master data", () => {
  it("creates a product with numbers, not text", async () => {
    open("/products");
    await userEvent.click(await screen.findByRole("button", { name: "Tambah Produk" }));
    const dialog = within(screen.getByRole("dialog", { name: "Tambah Produk" }));
    await userEvent.type(dialog.getByLabelText(/sku/i), " SKU-9 ");
    await userEvent.type(dialog.getByLabelText(/nama produk/i), "Gula");
    await userEvent.clear(dialog.getByLabelText(/isi per dus/i));
    await userEvent.type(dialog.getByLabelText(/isi per dus/i), "20");
    await userEvent.click(dialog.getByRole("button", { name: "Simpan" }));

    await waitFor(() => expect(api.post).toHaveBeenCalledWith("/products", { sku: "SKU-9", productName: "Gula", pcsPerDus: 20, minStockPcs: 0 }));
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
  });

  it("keeps the dialog open and explains a rejected change", async () => {
    open("/products", { responses: { "/products/p1": apiError(409, "SKU sudah dipakai") } });
    await userEvent.click(await screen.findByRole("button", { name: "Ubah Beras" }));
    const dialog = within(screen.getByRole("dialog"));
    expect(dialog.getByLabelText(/stok minimum/i)).toHaveValue(24);
    await userEvent.click(dialog.getByRole("button", { name: "Simpan" }));
    expect(await dialog.findByText("SKU sudah dipakai")).toBeInTheDocument();
  });

  it("deletes only after confirmation and reports a refusal", async () => {
    open("/products", { responses: { "/products/p1": apiError(409, "Produk masih dipakai") } });
    confirmAction.mockResolvedValueOnce(false).mockResolvedValueOnce(true);
    const button = await screen.findByRole("button", { name: "Hapus Beras" });
    await userEvent.click(button);
    expect(api.delete).not.toHaveBeenCalled();
    await userEvent.click(button);
    await waitFor(() => expect(alertError).toHaveBeenCalledWith("Produk masih dipakai"));
  });

  it("is read-only for warehouse staff", async () => {
    open("/products", { role: "WAREHOUSE_STAFF" });
    expect(await screen.findByText("Beras")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /tambah|ubah|hapus/i })).not.toBeInTheDocument();
  });
});

describe("administration", () => {
  it("sends the account status as a boolean", async () => {
    open("/users", { responses: { "/users": page([user("ADMIN")]), "/users/u1": {} } });
    await userEvent.click(await screen.findByRole("button", { name: "Ubah Rina" }));
    const dialog = within(screen.getByRole("dialog"));
    await userEvent.selectOptions(dialog.getByLabelText(/status akun/i), "Nonaktif");
    await userEvent.click(dialog.getByRole("button", { name: "Simpan" }));
    await waitFor(() => expect(api.put).toHaveBeenCalledWith("/users/u1", { name: "Rina", roleCode: "ADMIN", isActive: false }));
  });

  it("signs out after a password change", async () => {
    open("/account", { responses: { "/auth/password": null } });
    await userEvent.type(await screen.findByLabelText(/password saat ini/i), "password-lama");
    await userEvent.type(screen.getByLabelText(/password baru/i), "password-baru");
    await userEvent.click(screen.getByRole("button", { name: "Ganti Password" }));
    await waitFor(() => expect(clearAuth).toHaveBeenCalled());
    expect(api.put).toHaveBeenCalledWith("/auth/password", { currentPassword: "password-lama", newPassword: "password-baru" });
  });
});

describe("report export", () => {
  it("is offered to managers only", async () => {
    open("/stock", { role: "WAREHOUSE_STAFF", responses: { "/stock": [] } });
    expect(await screen.findByText("Belum ada stok.")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /unduh/i })).not.toBeInTheDocument();
  });

  it("reads the refusal of a file request", async () => {
    const refusal = apiError(400);
    // jsdom has no Blob.text().
    refusal.response.data = Object.assign(new Blob(), { text: async () => '{"message":"Laporan terlalu besar"}' });
    open("/stock", { responses: { "/stock": [], "/reports/stock": refusal } });
    await userEvent.click(await screen.findByRole("button", { name: "Unduh PDF" }));
    await waitFor(() => expect(alertError).toHaveBeenCalledWith("Laporan terlalu besar"));
  });
});
