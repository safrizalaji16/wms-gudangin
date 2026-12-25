import Badge from "../components/Badge";
import FilterBar from "../components/FilterBar";
import FormInput from "../components/FormInput";
import PagedTable from "../components/PagedTable";
import PageHeader from "../components/PageHeader";
import SearchInput from "../components/SearchInput";
import SelectInput from "../components/SelectInput";
import usePagedList from "../hooks/usePagedList";
import { listAuditLogs } from "../services/adminApi";
import { formatDateTime } from "../utils/format";
import { auditActions, auditEntities } from "../utils/labels";

const FILTER_NAMES = ["search", "action", "entityType", "startDate", "endDate"];

const columns = [
  { key: "createdAt", header: "Waktu", render: (row) => formatDateTime(row.createdAt) },
  { key: "userName", header: "Pengguna", render: (row) => row.userName || row.userEmail || "Sistem" },
  {
    key: "action",
    header: "Aksi",
    render: (row) => {
      const { label, tone } = auditActions[row.action] || { label: row.action, tone: "default" };
      return <Badge tone={tone}>{label}</Badge>;
    },
  },
  { key: "entityType", header: "Data", render: (row) => auditEntities[row.entityType] || row.entityType },
  { key: "description", header: "Keterangan" },
];

export default function AuditLogPage() {
  const list = usePagedList(listAuditLogs, FILTER_NAMES);
  const { filters, setFilter } = list;

  return (
    <div className="page-stack">
      <PageHeader title="Log Audit" subtitle="Siapa mengubah apa, dan kapan." />

      <FilterBar canReset={list.hasFilters} onReset={list.resetFilters}>
        <SearchInput value={filters.search} onChange={(value) => setFilter("search", value)} placeholder="Keterangan atau pengguna" />
        <SelectInput label="Aksi" value={filters.action} onChange={(event) => setFilter("action", event.target.value)}>
          <option value="">Semua aksi</option>
          {Object.entries(auditActions).map(([value, { label }]) => <option key={value} value={value}>{label}</option>)}
        </SelectInput>
        <SelectInput label="Data" value={filters.entityType} onChange={(event) => setFilter("entityType", event.target.value)}>
          <option value="">Semua data</option>
          {Object.entries(auditEntities).map(([value, label]) => <option key={value} value={value}>{label}</option>)}
        </SelectInput>
        <FormInput label="Dari tanggal" type="date" max={filters.endDate} value={filters.startDate} onChange={(event) => setFilter("startDate", event.target.value)} />
        <FormInput label="Sampai tanggal" type="date" min={filters.startDate} value={filters.endDate} onChange={(event) => setFilter("endDate", event.target.value)} />
      </FilterBar>

      <PagedTable list={list} columns={columns} rowKey="auditId" emptyMessage="Belum ada aktivitas." />
    </div>
  );
}
