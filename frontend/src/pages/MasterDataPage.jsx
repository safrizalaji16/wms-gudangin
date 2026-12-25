import { useState } from "react";
import { Pencil, Plus, Trash2 } from "lucide-react";
import Button from "../components/Button";
import Card from "../components/Card";
import Modal from "../components/Modal";
import PagedTable from "../components/PagedTable";
import PageHeader from "../components/PageHeader";
import RecordForm from "../components/RecordForm";
import SearchInput from "../components/SearchInput";
import usePagedList from "../hooks/usePagedList";
import { alertError, confirmAction, notifySuccess } from "../libs/alert";
import { extractApiError } from "../utils/errors";
import { formatDateTime } from "../utils/format";
import { canManageMasterData } from "../utils/roles";

const FILTER_NAMES = ["search"];
const NEW_RECORD = {};

export default function MasterDataPage({ config }) {
  const { api, name, idKey, nameKey } = config;
  const canWrite = canManageMasterData();
  const list = usePagedList(api.list, FILTER_NAMES);
  const [editing, setEditing] = useState(null);
  const isNew = editing === NEW_RECORD;
  const lowerName = name.toLowerCase();

  async function save(payload) {
    await (isNew ? api.create(payload) : api.update(editing[idKey], payload));
    notifySuccess(`${name} ${payload[nameKey]} tersimpan.`);
    setEditing(null);
    list.reload();
  }

  async function remove(row) {
    const confirmed = await confirmAction({
      title: `Hapus ${row[nameKey]}?`,
      text: `${name} yang sudah dipakai di transaksi tidak dapat dihapus.`,
      confirmText: "Hapus",
    });
    if (!confirmed) return;
    try {
      await api.remove(row[idKey]);
      notifySuccess(`${name} ${row[nameKey]} dihapus.`);
      list.reload();
    } catch (error) {
      await alertError(extractApiError(error));
    }
  }

  const columns = [
    ...config.columns,
    { key: "updatedAt", header: "Diperbarui", sortKey: "updatedAt", render: (row) => formatDateTime(row.updatedAt) },
  ];
  if (canWrite) {
    columns.push({
      key: "actions",
      header: "Aksi",
      render: (row) => (
        <div className="flex gap-2">
          <Button variant="outline" size="sm" icon={Pencil} aria-label={`Ubah ${row[nameKey]}`} onClick={() => setEditing(row)} />
          <Button variant="outline" size="sm" icon={Trash2} aria-label={`Hapus ${row[nameKey]}`} onClick={() => remove(row)} />
        </div>
      ),
    });
  }

  return (
    <div className="page-stack">
      <PageHeader
        title={name}
        subtitle={canWrite ? config.subtitle : "Anda dapat melihat data ini, tetapi tidak mengubahnya."}
        actions={canWrite ? <Button icon={Plus} onClick={() => setEditing(NEW_RECORD)}>Tambah {name}</Button> : null}
      />

      <Card>
        <div className="max-w-sm">
          <SearchInput label={`Cari ${lowerName}`} value={list.filters.search} onChange={(value) => list.setFilter("search", value)} placeholder={config.searchPlaceholder} />
        </div>
      </Card>

      <PagedTable list={list} columns={columns} rowKey={idKey} emptyMessage={`Belum ada ${lowerName}.`} />

      <Modal title={`${isNew ? "Tambah" : "Ubah"} ${name}`} open={!!editing} onClose={() => setEditing(null)}>
        <RecordForm fields={config.fields} record={isNew ? null : editing} onSubmit={save} onCancel={() => setEditing(null)} />
      </Modal>
    </div>
  );
}
