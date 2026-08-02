import { useEffect, useMemo, useState } from "react";
import DataTable from "../components/DataTable";
import PaginationControls from "../components/PaginationControls";
import SearchInput from "../components/SearchInput";
import FormInput from "../components/FormInput";
import Modal from "../components/Modal";
import ErrorState from "../components/ErrorState";
import PageHeader from "../components/PageHeader";
import Card from "../components/Card";
import Button from "../components/Button";
import { alertError, alertSuccess, confirm } from "../libs/alert";
import { extractApiError, formatDate } from "../utils/format";
import { canManageMasterData } from "../utils/roles";
import { Edit, Plus, Trash2 } from "lucide-react";

export default function MasterDataPage({ config }) {
  const canWrite = canManageMasterData();
  const [rows, setRows] = useState([]);
  const [meta, setMeta] = useState({ page: 1, limit: 10, total: 0 });
  const [search, setSearch] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editing, setEditing] = useState(null);
  const [form, setForm] = useState(config.initialForm);
  const [formError, setFormError] = useState("");

  const totalPages = Math.max(Math.ceil((meta.total || 0) / (meta.limit || 10)), 1);

  const loadRows = async (page = meta.page, limit = meta.limit, currentSearch = search) => {
    setLoading(true);
    setError("");
    try {
      const res = await config.list({ page, limit, search: currentSearch });
      setRows(res.data || []);
      setMeta(res.meta || { page, limit, total: res.data?.length || 0 });
    } catch (err) {
      setError(extractApiError(err));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadRows(1, meta.limit, search);
  }, [config.key]);

  useEffect(() => {
    const timer = setTimeout(() => loadRows(1, meta.limit, search), 300);
    return () => clearTimeout(timer);
  }, [search]);

  const columns = useMemo(() => {
    const base = config.columns.map((column) => ({
      ...column,
      render: column.render || ((row) => row[column.key] ?? "-"),
    }));
    base.push({
      key: "updatedAt",
      header: "Diperbarui",
      render: (row) => formatDate(row.updatedAt),
    });
    if (canWrite) {
      base.push({
        key: "actions",
        header: "Aksi",
        render: (row) => (
          <div className="flex gap-2">
            <Button type="button" variant="outline" size="sm" icon={Edit} onClick={() => openEdit(row)}>
              Edit
            </Button>
            <Button type="button" variant="outline" size="sm" icon={Trash2} onClick={() => handleDelete(row)}>
              Hapus
            </Button>
          </div>
        ),
      });
    }
    return base;
  }, [config, canWrite]);

  function openCreate() {
    setEditing(null);
    setForm(config.initialForm);
    setFormError("");
    setDialogOpen(true);
  }

  function openEdit(row) {
    setEditing(row);
    setForm(config.toForm(row));
    setFormError("");
    setDialogOpen(true);
  }

  function updateField(name, value) {
    setForm((current) => ({ ...current, [name]: value }));
  }

  async function handleSubmit(event) {
    event.preventDefault();
    setFormError("");
    try {
      const payload = config.toPayload(form);
      if (editing) {
        await config.update(editing[config.idKey], payload);
        await alertSuccess(`${config.singular} berhasil diperbarui.`);
      } else {
        await config.create(payload);
        await alertSuccess(`${config.singular} berhasil dibuat.`);
      }
      setDialogOpen(false);
      await loadRows(meta.page, meta.limit, search);
    } catch (err) {
      const message = extractApiError(err);
      setFormError(message);
      await alertError(message);
    }
  }

  async function handleDelete(row) {
    const result = await confirm(`Hapus ${config.singular.toLowerCase()} "${config.getName(row)}"?`);
    if (!result.isConfirmed) return;
    try {
      await config.delete(row[config.idKey]);
      await alertSuccess(`${config.singular} berhasil dihapus.`);
      await loadRows(meta.page, meta.limit, search);
    } catch (err) {
      await alertError(extractApiError(err));
    }
  }

  return (
    <div className="page-stack">
      <PageHeader
        title={config.title}
        subtitle={canWrite ? config.subtitle : "Akses baca tersedia untuk role Anda. Perubahan data tetap dibatasi oleh backend."}
        actions={canWrite ? (
          <Button type="button" icon={Plus} onClick={openCreate}>
            Buat {config.singular}
          </Button>
        ) : null}
      />

      <Card>
        <SearchInput value={search} onChange={setSearch} placeholder={`Cari ${config.title.toLowerCase()}...`} />
      </Card>

      <Card padded={false}>
        <div className="p-4">
          {error ? (
            <ErrorState message={error} onRetry={() => loadRows(meta.page, meta.limit, search)} />
          ) : (
            <>
              <DataTable columns={columns} rows={rows} rowKey={config.idKey} loading={loading} emptyMessage={`Belum ada data ${config.title.toLowerCase()}.`} />
              <PaginationControls
                page={meta.page || 1}
                limit={meta.limit || 10}
                total={meta.total || 0}
                totalPages={totalPages}
                onPageChange={(page) => loadRows(page, meta.limit, search)}
                onLimitChange={(limit) => loadRows(1, limit, search)}
              />
            </>
          )}
        </div>
      </Card>

      <Modal title={`${editing ? "Edit" : "Buat"} ${config.singular}`} open={dialogOpen} onClose={() => setDialogOpen(false)}>
        <form className="space-y-4" onSubmit={handleSubmit}>
          {formError && <div className="bg-red-50 border border-red-200 text-red-700 text-sm rounded p-3">{formError}</div>}
          {config.fields.map((field) => (
            <FormInput
              key={field.name}
              label={field.label}
              name={field.name}
              type={field.type || "text"}
              min={field.min}
              value={form[field.name] ?? ""}
              required={field.required}
              helper={field.helper}
              onChange={(event) => updateField(field.name, field.type === "number" ? Number(event.target.value) : event.target.value)}
            />
          ))}
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" onClick={() => setDialogOpen(false)}>Batal</Button>
            <Button type="submit">Simpan</Button>
          </div>
        </form>
      </Modal>
    </div>
  );
}
