import { Link } from "react-router-dom";
import { AlertTriangle, Boxes, Package, PackageMinus, PackagePlus, Warehouse } from "lucide-react";
import { StatusBadge, StockStatusBadge } from "../components/Badge";
import Button from "../components/Button";
import Card from "../components/Card";
import DataTable from "../components/DataTable";
import ErrorState from "../components/ErrorState";
import LoadingSkeleton from "../components/LoadingSkeleton";
import MovementChart from "../components/MovementChart";
import PageHeader from "../components/PageHeader";
import StatCard from "../components/StatCard";
import useResource from "../hooks/useResource";
import { getDashboard } from "../services/dashboardApi";
import { formatDate, formatNumber } from "../utils/format";

// The stock report, emptiest products first.
const RESTOCK_PATH = "/stock?sortBy=totalPcs";

const lowStockColumns = [
  {
    key: "productName",
    header: "Produk",
    render: (row) => (
      <>
        <Link to={`/stock/products?productId=${row.productId}`} className="link">{row.productName}</Link>
        <div className="text-xs text-muted">{row.productSku}</div>
      </>
    ),
  },
  { key: "totalPcs", header: "Stok", align: "right", render: (row) => formatNumber(row.totalPcs) },
  { key: "minStockPcs", header: "Minimum", align: "right", render: (row) => formatNumber(row.minStockPcs) },
  { key: "status", header: "Status", render: (row) => <StockStatusBadge value={row.totalPcs > 0 ? "LOW" : "EMPTY"} /> },
];

const recentColumns = ({ path, idKey, noKey, dateKey, partnerKey, partnerLabel }) => [
  { key: noKey, header: "Nomor", render: (row) => <Link to={`${path}/${row[idKey]}`} className="link whitespace-nowrap">{row[noKey]}</Link> },
  { key: dateKey, header: "Tanggal", render: (row) => formatDate(row[dateKey]) },
  { key: partnerKey, header: partnerLabel },
  { key: "status", header: "Status", render: (row) => <StatusBadge value={row.status} /> },
];

const recentInboundColumns = recentColumns({
  path: "/inbound", idKey: "trxInPK", noKey: "trxInNo", dateKey: "trxInDate", partnerKey: "supplierName", partnerLabel: "Pemasok",
});
const recentOutboundColumns = recentColumns({
  path: "/outbound", idKey: "trxOutPK", noKey: "trxOutNo", dateKey: "trxOutDate", partnerKey: "customerName", partnerLabel: "Pelanggan",
});

const seeAll = (to) => <Button to={to} variant="outline" size="sm">Lihat semua</Button>;

function Summary({ totals, lowStock, movement, recentInbound, recentOutbound }) {
  const needsRestock = totals.lowStock + totals.emptyStock;

  return (
    <>
      <div className="grid grid-cols-2 gap-3 sm:gap-4 xl:grid-cols-4">
        <StatCard label="Total stok" value={`${formatNumber(totals.stockPcs)} pcs`} helper="Di semua gudang" icon={Boxes} to="/stock" />
        <StatCard
          label="Perlu diisi ulang"
          value={`${formatNumber(needsRestock)} produk`}
          helper={`${formatNumber(totals.lowStock)} menipis, ${formatNumber(totals.emptyStock)} habis`}
          icon={AlertTriangle}
          tone={needsRestock > 0 ? "warning" : "success"}
          to={RESTOCK_PATH}
        />
        <StatCard label="Produk" value={formatNumber(totals.products)} helper={`${formatNumber(totals.suppliers)} pemasok, ${formatNumber(totals.customers)} pelanggan`} icon={Package} to="/products" />
        <StatCard label="Gudang" value={formatNumber(totals.warehouses)} helper="Lokasi penyimpanan" icon={Warehouse} to="/warehouses" />
      </div>

      <div className="grid grid-cols-1 items-start gap-4 xl:grid-cols-5">
        <div className="min-w-0 xl:col-span-3"><MovementChart days={movement} /></div>
        <Card title="Stok menipis dan habis" subtitle="Diurutkan dari yang paling mendesak." actions={seeAll(RESTOCK_PATH)} className="min-w-0 xl:col-span-2">
          <DataTable columns={lowStockColumns} rows={lowStock} rowKey="productId" emptyMessage="Semua stok aman." />
        </Card>
      </div>

      <div className="grid grid-cols-1 items-start gap-4 xl:grid-cols-2">
        <Card title="Barang masuk terbaru" actions={seeAll("/inbound")} className="min-w-0">
          <DataTable columns={recentInboundColumns} rows={recentInbound} rowKey="trxInPK" emptyMessage="Belum ada barang masuk." />
        </Card>
        <Card title="Barang keluar terbaru" actions={seeAll("/outbound")} className="min-w-0">
          <DataTable columns={recentOutboundColumns} rows={recentOutbound} rowKey="trxOutPK" emptyMessage="Belum ada barang keluar." />
        </Card>
      </div>
    </>
  );
}

export default function Dashboard() {
  const { data, error, reload } = useResource(getDashboard);

  return (
    <div className="page-stack">
      <PageHeader
        title="Dasbor"
        subtitle="Kondisi stok dan transaksi terbaru di semua gudang."
        actions={(
          <>
            <Button to="/outbound/create" variant="outline" icon={PackageMinus}>Barang Keluar</Button>
            <Button to="/inbound/create" icon={PackagePlus}>Barang Masuk</Button>
          </>
        )}
      />
      {error ? <ErrorState message={error} onRetry={reload} /> : null}
      {data ? <Summary {...data} /> : null}
      {!data && !error ? <Card><LoadingSkeleton rows={8} /></Card> : null}
    </div>
  );
}
