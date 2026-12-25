import { useEffect, useState } from "react";
import { NavLink, Outlet, useLocation, useNavigate } from "react-router-dom";
import {
  BarChart3,
  Boxes,
  ClipboardList,
  FileText,
  History,
  Home,
  LogOut,
  Menu,
  Package,
  PackageMinus,
  PackagePlus,
  RefreshCw,
  Scale,
  Truck,
  UserCog,
  UserRound,
  Users,
  Warehouse,
  X,
} from "lucide-react";
import Button from "../components/Button";
import ErrorBoundary from "../components/ErrorBoundary";
import Logo from "../components/Logo";
import { apiURL } from "../libs/api";
import { clearAuth, getUser, saveUser } from "../libs/auth";
import { getProfile } from "../services/accountApi";
import { roleLabels } from "../utils/labels";
import { canManageUsers } from "../utils/roles";

const sections = [
  { label: "Ringkasan", items: [{ to: "/", label: "Dasbor", icon: Home }] },
  {
    label: "Transaksi",
    items: [
      { to: "/inbound", label: "Barang Masuk", icon: PackagePlus },
      { to: "/outbound", label: "Barang Keluar", icon: PackageMinus },
      { to: "/stock-adjustments", label: "Penyesuaian Stok", icon: Scale },
      { to: "/stock-opnames", label: "Stok Opname", icon: ClipboardList },
    ],
  },
  {
    label: "Stok & Laporan",
    items: [
      { to: "/stock", label: "Laporan Stok", icon: BarChart3 },
      { to: "/stock/products", label: "Stok per Produk", icon: Boxes },
      { to: "/stock/mutations", label: "Mutasi Stok", icon: RefreshCw },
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
    label: "Sistem",
    allowed: canManageUsers,
    items: [
      { to: "/users", label: "Pengguna", icon: UserCog },
      { to: "/audit-logs", label: "Log Audit", icon: History },
      { href: apiURL("/docs"), label: "Dokumentasi API", icon: FileText },
    ],
  },
];

// Overviews whose path is also the start of other pages.
const EXACT_PATHS = ["/", "/stock"];

function NavItem({ item: { to, href, label, icon: Icon }, onNavigate }) {
  const content = (
    <>
      <Icon size={17} aria-hidden="true" />
      {label}
    </>
  );
  if (href) return <a href={href} target="_blank" rel="noreferrer" className="nav-item">{content}</a>;
  return <NavLink to={to} end={EXACT_PATHS.includes(to)} onClick={onNavigate} className="nav-item">{content}</NavLink>;
}

export default function AppLayout() {
  const navigate = useNavigate();
  const { pathname } = useLocation();
  const [user, setUser] = useState(getUser);
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const closeSidebar = () => setSidebarOpen(false);

  // The stored profile can be outdated when an OWNER changed the role.
  useEffect(() => {
    let isCurrent = true;
    getProfile().then((profile) => {
      if (!isCurrent) return;
      saveUser(profile);
      setUser(profile);
    }).catch(() => {
      // The stored profile stays; pages report their own connection problems.
    });
    return () => {
      isCurrent = false;
    };
  }, []);

  function handleLogout() {
    clearAuth();
    navigate("/login", { replace: true });
  }

  return (
    <div className="app-shell">
      <aside className={`sidebar ${sidebarOpen ? "open" : ""}`}>
        <div className="flex h-16 shrink-0 items-center justify-between border-b px-5">
          <div className="flex items-center gap-3">
            <Logo />
            <div>
              <div className="font-bold leading-tight text-gray-900">Gudangin</div>
              <div className="text-xs text-muted">Manajemen Gudang</div>
            </div>
          </div>
          <Button variant="ghost" size="sm" icon={X} aria-label="Tutup navigasi" className="lg:hidden" onClick={closeSidebar} />
        </div>

        <nav aria-label="Menu utama" className="flex-1 overflow-y-auto px-3 py-4">
          {sections.filter(({ allowed }) => !allowed || allowed()).map((section) => (
            <div key={section.label} className="mb-4">
              <div className="px-3 pb-1.5 text-xs font-semibold text-gray-500">{section.label}</div>
              <div className="grid gap-0.5">
                {section.items.map((item) => <NavItem key={item.label} item={item} onNavigate={closeSidebar} />)}
              </div>
            </div>
          ))}
        </nav>

        <div className="shrink-0 border-t p-3">
          <NavLink to="/account" onClick={closeSidebar} className="nav-item">
            <UserRound size={17} aria-hidden="true" className="shrink-0" />
            <span className="min-w-0">
              <span className="block truncate">{user?.name || user?.email || "Akun Saya"}</span>
              <span className="block truncate text-xs font-normal text-muted">{roleLabels[user?.roleCode] || user?.email}</span>
            </span>
          </NavLink>
          <button type="button" className="nav-item w-full" onClick={handleLogout}>
            <LogOut size={17} aria-hidden="true" />
            Keluar
          </button>
        </div>
      </aside>
      {sidebarOpen ? <div className="sidebar-backdrop" onClick={closeSidebar} /> : null}

      <div className="main-shell">
        <header className="topbar lg:hidden">
          <Button variant="ghost" icon={Menu} aria-label="Buka navigasi" onClick={() => setSidebarOpen(true)} />
          <Logo size={26} />
          <span className="font-semibold text-gray-900">Gudangin</span>
        </header>

        <main className="content-wrap">
          <ErrorBoundary key={pathname}>
            <Outlet />
          </ErrorBoundary>
        </main>
      </div>
    </div>
  );
}
