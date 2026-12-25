import { Link } from "react-router-dom";
import ExportButtons from "../components/ExportButtons";
import FilterBar from "../components/FilterBar";
import FormInput from "../components/FormInput";
import PagedTable from "../components/PagedTable";
import PageHeader from "../components/PageHeader";
import SelectInput from "../components/SelectInput";
import SmartSelect from "../components/SmartSelect";
import WarehouseFilter from "../components/WarehouseFilter";
import usePagedList from "../hooks/usePagedList";
import useResource from "../hooks/useResource";
import { productApi } from "../services/masterApi";
import { downloadMutationReport } from "../services/reportApi";
import { listStockMutations } from "../services/stockApi";
import { formatDateTime, formatNumber, formatSignedNumber } from "../utils/format";
import { mutationSources } from "../utils/labels";

const FILTER_NAMES = ["productId", "warehouseId", "source", "startDate", "endDate"];

const documentPaths = {
  inbound: "/inbound",
  inbound_cancel: "/inbound",
  outbound: "/outbound",
  outbound_cancel: "/outbound",
  stock_adjustment: "/stock-adjustments",
  stock_opname: "/stock-opnames",
};

function DocumentLink({ mutation: { trxType, trxNo, referenceId } }) {
  const path = documentPaths[trxType];
  return path && referenceId ? <Link to={`${path}/${referenceId}`} className="link whitespace-nowrap">{trxNo}</Link> : trxNo || "-";
}

const columns = [
  { key: "createdAt", header: "Waktu", render: (row) => formatDateTime(row.createdAt) },
  { key: "trxType", header: "Sumber", render: (row) => mutationSources[row.trxType] || row.trxType },
  { key: "trxNo", header: "Dokumen", render: (row) => <DocumentLink mutation={row} /> },
  { key: "productSku", header: "SKU", nowrap: true },
  { key: "productName", header: "Produk" },
  { key: "warehouseName", header: "Gudang" },
  { key: "totalPcs", header: "Perubahan (Pcs)", align: "right", render: (row) => formatSignedNumber(row.totalPcs) },
  { key: "balanceAfterPcs", header: "Stok Setelahnya", align: "right", render: (row) => formatNumber(row.balanceAfterPcs) },
];

export default function StockMutationsPage() {
  const list = usePagedList(listStockMutations, FILTER_NAMES);
  const products = useResource(productApi.all);
  const { filters, setFilter } = list;

  return (
    <div className="page-stack">
      <PageHeader
        title="Mutasi Stok"
        subtitle="Riwayat setiap perubahan stok dan saldo setelahnya."
        actions={<ExportButtons download={downloadMutationReport} filters={filters} />}
      />

      <FilterBar canReset={list.hasFilters} onReset={list.resetFilters}>
        <SmartSelect
          label="Produk"
          placeholder="Semua produk"
          items={products.data || []}
          labelKey="productName"
          codeKey="sku"
          valueKey="productPK"
          value={filters.productId}
          onChange={(value) => setFilter("productId", value)}
          error={products.error}
        />
        <WarehouseFilter value={filters.warehouseId} onChange={(value) => setFilter("warehouseId", value)} />
        <SelectInput label="Sumber" value={filters.source} onChange={(event) => setFilter("source", event.target.value)}>
          <option value="">Semua sumber</option>
          {Object.entries(mutationSources).map(([value, label]) => <option key={value} value={value}>{label}</option>)}
        </SelectInput>
        <FormInput label="Dari tanggal" type="date" max={filters.endDate} value={filters.startDate} onChange={(event) => setFilter("startDate", event.target.value)} />
        <FormInput label="Sampai tanggal" type="date" min={filters.startDate} value={filters.endDate} onChange={(event) => setFilter("endDate", event.target.value)} />
      </FilterBar>

      <PagedTable list={list} columns={columns} rowKey="mutationId" emptyMessage="Belum ada mutasi stok." />
    </div>
  );
}
