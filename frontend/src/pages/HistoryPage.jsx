import { useEffect, useState } from "react";
import DataTable from "../components/DataTable";
import PaginationControls from "../components/PaginationControls";
import SelectInput from "../components/SelectInput";
import FormInput from "../components/FormInput";
import Modal from "../components/Modal";
import ErrorState from "../components/ErrorState";
import PageHeader from "../components/PageHeader";
import FilterBar from "../components/FilterBar";
import Card from "../components/Card";
import Button from "../components/Button";
import { getWarehouses } from "../services/masterApi";
import { extractApiError, formatDate } from "../utils/format";
import { Eye } from "lucide-react";

export default function HistoryPage({ config }) {
  const [rows, setRows] = useState([]);
  const [meta, setMeta] = useState({ page: 1, limit: 10, total: 0 });
  const [filters, setFilters] = useState({ warehouseId: "", startDate: "", endDate: "" });
  const [warehouses, setWarehouses] = useState([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [selected, setSelected] = useState(null);
  const [detailLoading, setDetailLoading] = useState(false);

  const totalPages = Math.max(meta.totalPages || Math.ceil((meta.total || 0) / (meta.limit || 10)), 1);

  async function loadRows(page = meta.page, limit = meta.limit, currentFilters = filters) {
    setLoading(true);
    setError("");
    try {
      const res = await config.list({ page, limit, ...currentFilters });
      setRows(res.items || []);
      setMeta({
        page: res.page || page,
        limit: res.limit || limit,
        total: res.total || 0,
        totalPages: res.totalPages || 0,
      });
    } catch (err) {
      setError(extractApiError(err));
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    getWarehouses().then(setWarehouses).catch(() => setWarehouses([]));
  }, []);

  useEffect(() => {
    loadRows(1, meta.limit, filters);
  }, [config.key]);

  function updateFilter(name, value) {
    const next = { ...filters, [name]: value };
    setFilters(next);
    loadRows(1, meta.limit, next);
  }

  async function openDetail(row) {
    setDetailLoading(true);
    setSelected(row);
    try {
      setSelected(await config.detail(row[config.idKey]));
    } catch (err) {
      setError(extractApiError(err));
    } finally {
      setDetailLoading(false);
    }
  }

  const columns = [
    ...config.columns,
    { key: "createdAt", header: "Dibuat", render: (row) => formatDate(row.createdAt) },
    {
      key: "actions",
      header: "Aksi",
      render: (row) => (
        <Button type="button" variant="outline" size="sm" icon={Eye} onClick={() => openDetail(row)}>Detail</Button>
      ),
    },
  ];

  return (
    <div className="page-stack">
      <PageHeader title={config.title} subtitle="Riwayat operasional dengan filter gudang dan rentang tanggal." />

      <FilterBar>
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
          <Button
            type="button"
            variant="outline"
            className="w-full"
            onClick={() => {
              const next = { warehouseId: "", startDate: "", endDate: "" };
              setFilters(next);
              loadRows(1, meta.limit, next);
            }}
          >
            Reset
          </Button>
        </div>
      </FilterBar>

      <Card padded={false}>
        <div className="p-4">
          {error ? (
            <ErrorState message={error} onRetry={() => loadRows(meta.page, meta.limit, filters)} />
          ) : (
            <>
              <DataTable columns={columns} rows={rows} rowKey={config.idKey} loading={loading} emptyMessage={`Belum ada riwayat ${config.title.toLowerCase()}.`} />
              <PaginationControls
                page={meta.page || 1}
                limit={meta.limit || 10}
                total={meta.total || 0}
                totalPages={totalPages}
                onPageChange={(page) => loadRows(page, meta.limit, filters)}
                onLimitChange={(limit) => loadRows(1, limit, filters)}
              />
            </>
          )}
        </div>
      </Card>

      <Modal title={`Detail ${config.singular}`} open={!!selected} onClose={() => setSelected(null)}>
        {detailLoading ? (
          <div className="text-sm text-gray-500">Memuat detail...</div>
        ) : selected ? (
          <div className="space-y-4">
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3 text-sm">
              {config.detailFields.map((field) => (
                <div key={field.key}>
                  <div className="text-gray-500">{field.label}</div>
                  <div className="font-medium">{field.format ? field.format(selected[field.key], selected) : selected[field.key] || "-"}</div>
                </div>
              ))}
            </div>
            <DataTable columns={config.itemColumns} rows={selected.items || []} rowKey={config.itemKey} />
          </div>
        ) : null}
      </Modal>
    </div>
  );
}
