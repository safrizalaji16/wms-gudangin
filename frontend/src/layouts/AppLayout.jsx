import { NavLink, Outlet, useNavigate } from "react-router-dom";
import { useState } from "react";
import LoadingOverlay from "../components/LoadingOverlay";
import { clearAuth, getUser } from "../libs/auth";
import Badge from "../components/Badge";
import Button from "../components/Button";
import {
    Boxes,
    ClipboardList,
    FileText,
    Home,
    LogOut,
    Menu,
    Package,
    PackageCheck,
    PackageMinus,
    PackagePlus,
    RefreshCw,
    Scale,
    Truck,
    Users,
    Warehouse,
    X,
} from "lucide-react";

export default function AppLayout() {
    const [loading, setLoading] = useState(false);
    const [sidebarOpen, setSidebarOpen] = useState(false);
    const nav = useNavigate();
    const user = getUser();

    function handleLogout() {
        clearAuth();
        nav("/login");
    }

    const sections = [
        {
            label: "Overview",
            items: [{ to: "/", label: "Dasbor", icon: Home }],
        },
        {
            label: "Inventory",
            items: [
                { to: "/inbound", label: "Barang Masuk", icon: PackagePlus },
                { to: "/outbound", label: "Barang Keluar", icon: PackageMinus },
                { to: "/stock/products", label: "Stok per Produk", icon: Boxes },
                { to: "/stock/mutations", label: "Mutasi Stok", icon: RefreshCw },
                { to: "/stock-adjustments", label: "Penyesuaian Stok", icon: Scale },
                { to: "/stock-opnames", label: "Stok Opname", icon: ClipboardList },
            ],
        },
        {
            label: "Master Data",
            items: [
                { to: "/products", label: "Produk", icon: Package },
                { to: "/suppliers", label: "Pemasok", icon: Truck },
                { to: "/customers", label: "Pelanggan", icon: Users },
                { to: "/warehouses", label: "Gudang", icon: Warehouse },
            ],
        },
        {
            label: "System",
            items: [{ href: "/api/docs", label: "API Documentation", icon: FileText }],
        },
    ];

    const sidebar = (
        <aside className={`sidebar ${sidebarOpen ? "open" : ""}`}>
            <div className="flex h-16 items-center justify-between border-b px-5">
                <div>
                    <div className="text-lg font-bold text-gray-900">Gudangin</div>
                    <div className="text-xs text-muted">Warehouse Management</div>
                </div>
                <Button type="button" variant="ghost" size="sm" icon={X} aria-label="Tutup navigasi" className="lg:hidden" onClick={() => setSidebarOpen(false)} />
            </div>

            <nav className="flex-1 overflow-y-auto px-3 py-4">
                {sections.map((section) => (
                    <div key={section.label} className="mb-5">
                        <div className="px-3 pb-2 text-[11px] font-bold uppercase tracking-normal text-gray-400">{section.label}</div>
                        <div className="grid gap-1">
                            {section.items.map((item) => {
                                const Icon = item.icon;
                                if (item.href) {
                                    return (
                                        <a key={item.href} href={item.href} className="flex items-center gap-3 rounded-lg px-3 py-2 text-sm font-medium text-gray-600 hover:bg-gray-50 hover:text-blue-700">
                                            <Icon size={17} aria-hidden="true" />
                                            {item.label}
                                        </a>
                                    );
                                }
                                return (
                                    <NavLink
                                        key={item.to}
                                        to={item.to}
                                        end={item.to === "/"}
                                        onClick={() => setSidebarOpen(false)}
                                        className={({ isActive }) => [
                                            "flex items-center gap-3 rounded-lg px-3 py-2 text-sm font-medium transition",
                                            isActive ? "bg-blue-50 text-blue-700" : "text-gray-600 hover:bg-gray-50 hover:text-blue-700",
                                        ].join(" ")}
                                    >
                                        <Icon size={17} aria-hidden="true" />
                                        {item.label}
                                    </NavLink>
                                );
                            })}
                        </div>
                    </div>
                ))}
            </nav>

            <div className="border-t p-4">
                <div className="mb-3 min-w-0">
                    <div className="truncate text-sm font-semibold text-gray-900">{user?.name || user?.email || "Pengguna Gudangin"}</div>
                    <div className="truncate text-xs text-muted">{user?.email || "Sesi aktif"}</div>
                </div>
                {user?.roleCode ? <Badge tone="primary">{user.roleCode}</Badge> : null}
                <Button type="button" variant="ghost" size="sm" icon={LogOut} className="mt-3 w-full justify-start" onClick={handleLogout}>
                    Logout
                </Button>
            </div>
        </aside>
    );

    return (
        <div className="app-shell">
            <LoadingOverlay loading={loading} />

            {sidebar}
            {sidebarOpen ? <div className="sidebar-backdrop" onClick={() => setSidebarOpen(false)} /> : null}

            <div className="main-shell">
                <header className="topbar">
                    <div className="flex items-center gap-3">
                        <Button type="button" variant="ghost" icon={Menu} aria-label="Buka navigasi" onClick={() => setSidebarOpen(true)} />
                        <div>
                            <div className="text-sm font-semibold text-gray-900">Gudangin WMS</div>
                            <div className="text-xs text-muted">Operasional gudang dan stok</div>
                        </div>
                    </div>
                    <div className="hidden items-center gap-3 sm:flex">
                        {user?.roleCode ? <Badge tone="primary">{user.roleCode}</Badge> : null}
                        <div className="text-right">
                            <div className="text-sm font-semibold text-gray-900">{user?.name || user?.email || "Pengguna"}</div>
                            <div className="text-xs text-muted">{user?.email || "Sesi aktif"}</div>
                        </div>
                    </div>
                </header>

                <main className="content-wrap">
                    <Outlet context={{ setLoading }} />
                </main>
            </div>

        </div>
    );
}
