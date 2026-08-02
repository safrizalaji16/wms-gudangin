import { useEffect, useState } from "react";
import DataTable from "../components/DataTable";
import ErrorState from "../components/ErrorState";
import FormInput from "../components/FormInput";
import PaginationControls from "../components/PaginationControls";
import SelectInput from "../components/SelectInput";
import PageHeader from "../components/PageHeader";
import FilterBar from "../components/FilterBar";
import Card from "../components/Card";
import Button from "../components/Button";
import { getProducts, getWarehouses } from "../services/masterApi";
import { getStockMutations } from "../services/stockApi";
import { extractApiError, formatDate } from "../utils/format";

export default function StockMutationsPage() {
  const [products, setProducts] = useState([]);
  const [warehouses, setWarehouses] = useState([]);
  const [rows, setRows] = useState([]);
  const [filters, setFilters] = useState({ productId: "", warehouseId: "", startDate: "", endDate: "" });
  const [meta, setMeta] = useState({ page: 1, limit: 10, total: 0, totalPages: 0 });
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    getProducts().then(setProducts).catch(() => setProducts([]));
    getWarehouses().then(setWarehouses).catch(() => setWarehouses([]));
  }, []);

  async function loadRows(page = meta.page, limit = meta.limit, currentFilters = filters) {
    setLoading(true);
    setError("");
    try {
      const data = await getStockMutations({ page, limit, ...currentFilters });
      setRows(data.items || []);
      setMeta({
        page: data.page || page,
        limit: data.limit || limit,
        total: data.total || 0,
        totalPages: data.totalPages || 0,
      });
    } catch (err) {
      setError(extractApiError(err));
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    loadRows(1, 10, filters);
  }, []);

  function updateFilter(name, value) {
    const next = { ...filters, [name]: value };
    setFilters(next);
    loadRows(1, meta.limit, next);
  }

  function resetFilters() {
    const next = { productId: "", warehouseId: "", startDate: "", endDate: "" };
    setFilters(next);
    loadRows(1, meta.limit, next);
  }

  const columns = [
    { key: "createdAt", header: "Waktu", render: (row) => formatDate(row.createdAt) },
    { key: "trxType", header: "Sumber" },
    { key: "trxNo", header: "Referensi" },
    { key: "productSku", header: "SKU" },
    { key: "productName", header: "Produk" },
    { key: "warehouseName", header: "Gudang" },
    { key: "totalPcs", header: "Perubahan PCS", align: "right" },
    { key: "balanceAfterPcs", header: "Saldo Setelah", align: "right" },
  ];

  return (
    <div className="page-stack">
      <PageHeader title="Mutasi Stok" subtitle="Jejak perubahan stok dari transaksi dan koreksi operasional." />

      <FilterBar>
        <SelectInput label="Produk" value={filters.productId} onChange={(event) => updateFilter("productId", event.target.value)}>
          <option value="">Semua produk</option>
          {products.map((product) => (
            <option key={product.productPK} value={product.productPK}>
              {product.sku ? `${product.sku} - ` : ""}{product.productName}
            </option>
          ))}
        </SelectInput>
        <SelectInput label="Gudang" value={filters.warehouseId} onChange={(event) => updateFilter("warehouseId", event.target.value)}>
          <option value="">Semua gudang</option>
          {warehouses.map((warehouse) => (
            <option key={warehouse.warehousePK} value={warehouse.warehousePK}>
              {warehouse.warehouseName}
            </option>
          ))}
        </SelectInput>
        <FormInput label="Tanggal mulai" type="date" value={filters.startDate} onChange={(event) => updateFilter("startDate", event.target.value)} />
        <FormInput label="Tanggal akhir" type="date" value={filters.endDate} onChange={(event) => updateFilter("endDate", event.target.value)} />
        <div className="flex items-end">
          <Button type="button" variant="outline" className="w-full" onClick={resetFilters}>Reset</Button>
        </div>
      </FilterBar>

      <Card padded={false}>
        <div className="p-4">
          {error ? (
            <ErrorState message={error} onRetry={() => loadRows(meta.page, meta.limit, filters)} />
          ) : (
            <>
              <DataTable columns={columns} rows={rows} rowKey="referenceId" loading={loading} emptyMessage="Belum ada mutasi stok." />
              <PaginationControls
                page={meta.page || 1}
                limit={meta.limit || 10}
                total={meta.total || 0}
                totalPages={Math.max(meta.totalPages || 0, 1)}
                onPageChange={(page) => loadRows(page, meta.limit, filters)}
                onLimitChange={(limit) => loadRows(1, limit, filters)}
              />
            </>
          )}
        </div>
      </Card>
    </div>
  );
}
