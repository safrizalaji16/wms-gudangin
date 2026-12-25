import { Link } from "react-router-dom";
import { StockStatusBadge } from "../components/Badge";
import ExportButtons from "../components/ExportButtons";
import FilterBar from "../components/FilterBar";
import PagedTable from "../components/PagedTable";
import PageHeader from "../components/PageHeader";
import SearchInput from "../components/SearchInput";
import WarehouseFilter from "../components/WarehouseFilter";
import usePagedList from "../hooks/usePagedList";
import { downloadStockReport } from "../services/reportApi";
import { listStock } from "../services/stockApi";
import { formatDateTime, formatNumber } from "../utils/format";

const FILTER_NAMES = ["search", "warehouseId"];

const columns = [
  { key: "productSku", header: "SKU", sortKey: "productSku", nowrap: true },
  {
    key: "productName",
    header: "Produk",
    sortKey: "productName",
    render: (row) => <Link to={`/stock/products?productId=${row.productId}`} className="link">{row.productName}</Link>,
  },
  { key: "warehouseName", header: "Gudang", render: (row) => row.warehouseName || "Semua gudang" },
  { key: "qtyDus", header: "Dus", align: "right", render: (row) => formatNumber(row.qtyDus) },
  { key: "qtyPcs", header: "Pcs", align: "right", render: (row) => formatNumber(row.qtyPcs) },
  { key: "totalPcs", header: "Total Pcs", align: "right", sortKey: "totalPcs", render: (row) => formatNumber(row.totalPcs) },
  { key: "minStockPcs", header: "Minimum", align: "right", render: (row) => formatNumber(row.minStockPcs) },
  { key: "stockStatus", header: "Status", render: (row) => <StockStatusBadge value={row.stockStatus} /> },
  { key: "updatedAt", header: "Diperbarui", sortKey: "updatedAt", render: (row) => formatDateTime(row.updatedAt) },
];

export default function StockReportPage() {
  const list = usePagedList(listStock, FILTER_NAMES);

  return (
    <div className="page-stack">
      <PageHeader
        title="Laporan Stok"
        subtitle="Saldo stok saat ini. Pilih gudang untuk melihat saldo satu lokasi."
        actions={<ExportButtons download={downloadStockReport} filters={list.filters} />}
      />

      <FilterBar canReset={list.hasFilters} onReset={list.resetFilters}>
        <SearchInput label="Cari produk" value={list.filters.search} onChange={(value) => list.setFilter("search", value)} placeholder="Nama atau SKU" />
        <WarehouseFilter value={list.filters.warehouseId} onChange={(value) => list.setFilter("warehouseId", value)} />
      </FilterBar>

      <PagedTable list={list} columns={columns} rowKey="productId" emptyMessage="Belum ada stok." />
    </div>
  );
}
