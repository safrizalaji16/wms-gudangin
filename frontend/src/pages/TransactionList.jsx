import { Link } from "react-router-dom";
import { Plus } from "lucide-react";
import Button from "../components/Button";
import FilterBar from "../components/FilterBar";
import FormInput from "../components/FormInput";
import PagedTable from "../components/PagedTable";
import PageHeader from "../components/PageHeader";
import SearchInput from "../components/SearchInput";
import SelectInput from "../components/SelectInput";
import WarehouseFilter from "../components/WarehouseFilter";
import useCancelTransaction from "../hooks/useCancelTransaction";
import usePagedList from "../hooks/usePagedList";
import { canCancelTransactions } from "../utils/roles";

function documentColumn({ noKey, idKey, path, api }) {
  return {
    key: noKey,
    header: "Nomor",
    // Only cancellable documents have a sortable list endpoint.
    sortKey: api.cancel ? noKey : undefined,
    render: (row) => <Link to={`${path}/${row[idKey]}`} className="link whitespace-nowrap">{row[noKey]}</Link>,
  };
}

export default function TransactionList({ config }) {
  const list = usePagedList(config.api.list, config.filterNames);
  const { cancel, cancellingId } = useCancelTransaction(config, list.reload);

  const columns = [documentColumn(config), ...config.columns];
  if (config.api.cancel && canCancelTransactions()) {
    columns.push({
      key: "actions",
      header: "Aksi",
      render: (row) => (row.status === "ACTIVE" ? (
        <Button variant="outline" size="sm" loading={cancellingId === row[config.idKey]} onClick={() => cancel(row)}>Batalkan</Button>
      ) : null),
    });
  }

  return (
    <div className="page-stack">
      <PageHeader
        title={config.name}
        subtitle={config.create.subtitle}
        actions={<Button to={`${config.path}/create`} icon={Plus}>Buat {config.name}</Button>}
      />

      <FilterBar canReset={list.hasFilters} onReset={list.resetFilters}>
        <SearchInput value={list.filters.search} onChange={(value) => list.setFilter("search", value)} placeholder={config.searchPlaceholder} />
        {config.filterNames.includes("status") ? (
          <SelectInput label="Status" value={list.filters.status} onChange={(event) => list.setFilter("status", event.target.value)}>
            <option value="">Semua status</option>
            <option value="ACTIVE">Aktif</option>
            <option value="CANCELLED">Dibatalkan</option>
          </SelectInput>
        ) : null}
        <WarehouseFilter value={list.filters.warehouseId} onChange={(value) => list.setFilter("warehouseId", value)} />
        <FormInput label="Dari tanggal" type="date" max={list.filters.endDate} value={list.filters.startDate} onChange={(event) => list.setFilter("startDate", event.target.value)} />
        <FormInput label="Sampai tanggal" type="date" min={list.filters.startDate} value={list.filters.endDate} onChange={(event) => list.setFilter("endDate", event.target.value)} />
      </FilterBar>

      <PagedTable list={list} columns={columns} rowKey={config.idKey} emptyMessage={`Belum ada ${config.name.toLowerCase()}.`} />
    </div>
  );
}
