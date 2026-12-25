import { useState } from "react";
import { KeyRound, Pencil, Plus } from "lucide-react";
import Badge from "../components/Badge";
import Button from "../components/Button";
import Card from "../components/Card";
import Modal from "../components/Modal";
import PagedTable from "../components/PagedTable";
import PageHeader from "../components/PageHeader";
import RecordForm from "../components/RecordForm";
import SearchInput from "../components/SearchInput";
import usePagedList from "../hooks/usePagedList";
import { notifySuccess } from "../libs/alert";
import { createUser, listUsers, resetUserPassword, updateUser } from "../services/adminApi";
import { formatDateTime } from "../utils/format";
import { roleLabels } from "../utils/labels";

const FILTER_NAMES = ["search"];

const nameField = { name: "name", label: "Nama", required: true, maxLength: 255 };
const roleField = {
  name: "roleCode",
  label: "Role",
  required: true,
  initial: "WAREHOUSE_STAFF",
  options: Object.entries(roleLabels).map(([value, label]) => ({ value, label })),
};
const passwordField = {
  name: "password",
  label: "Password baru",
  type: "password",
  required: true,
  minLength: 8,
  maxLength: 72,
  autoComplete: "new-password",
  helper: "Minimal 8 karakter.",
};
const activeField = {
  name: "isActive",
  label: "Status akun",
  options: [{ value: "true", label: "Aktif" }, { value: "false", label: "Nonaktif" }],
};

// Each dialog edits the same user in a different way.
const dialogs = {
  create: {
    title: () => "Tambah Pengguna",
    fields: [nameField, { name: "email", label: "Email", type: "email", required: true, maxLength: 255 }, roleField, passwordField],
    submit: (_user, payload) => createUser(payload),
    done: (_user, payload) => `Pengguna ${payload.email} dibuat.`,
  },
  edit: {
    title: (user) => `Ubah ${user.name}`,
    fields: [nameField, roleField, activeField],
    record: (user) => ({ ...user, isActive: String(user.isActive) }),
    submit: (user, payload) => updateUser(user.userId, { ...payload, isActive: payload.isActive === "true" }),
    done: (user) => `Pengguna ${user.email} diperbarui.`,
  },
  password: {
    title: (user) => `Reset Password ${user.name}`,
    fields: [{ ...passwordField, helper: "Minimal 8 karakter. Pengguna ini akan keluar dari semua perangkat." }],
    submit: (user, payload) => resetUserPassword(user.userId, payload.password),
    done: (user) => `Password ${user.email} diganti.`,
  },
};

export default function UsersPage() {
  const list = usePagedList(listUsers, FILTER_NAMES);
  const [open, setOpen] = useState(null);
  const dialog = open ? dialogs[open.kind] : null;
  const close = () => setOpen(null);

  async function save(payload) {
    await dialog.submit(open.user, payload);
    notifySuccess(dialog.done(open.user, payload));
    close();
    list.reload();
  }

  const columns = [
    { key: "name", header: "Nama", sortKey: "name" },
    { key: "email", header: "Email", sortKey: "email" },
    { key: "roleCode", header: "Role", sortKey: "roleCode", render: (user) => roleLabels[user.roleCode] || user.roleCode },
    {
      key: "isActive",
      header: "Status",
      sortKey: "isActive",
      render: (user) => <Badge tone={user.isActive ? "success" : "default"}>{user.isActive ? "Aktif" : "Nonaktif"}</Badge>,
    },
    { key: "createdAt", header: "Dibuat", sortKey: "createdAt", render: (user) => formatDateTime(user.createdAt) },
    {
      key: "actions",
      header: "Aksi",
      render: (user) => (
        <div className="flex gap-2">
          <Button variant="outline" size="sm" icon={Pencil} aria-label={`Ubah ${user.name}`} onClick={() => setOpen({ kind: "edit", user })} />
          <Button variant="outline" size="sm" icon={KeyRound} aria-label={`Reset password ${user.name}`} onClick={() => setOpen({ kind: "password", user })} />
        </div>
      ),
    },
  ];

  return (
    <div className="page-stack">
      <PageHeader
        title="Pengguna"
        subtitle="Kelola akun, role, dan akses ke aplikasi."
        actions={<Button icon={Plus} onClick={() => setOpen({ kind: "create" })}>Tambah Pengguna</Button>}
      />

      <Card>
        <div className="max-w-sm">
          <SearchInput label="Cari pengguna" value={list.filters.search} onChange={(value) => list.setFilter("search", value)} placeholder="Nama atau email" />
        </div>
      </Card>

      <PagedTable list={list} columns={columns} rowKey="userId" emptyMessage="Belum ada pengguna." />

      <Modal title={dialog?.title(open.user)} open={!!dialog} onClose={close}>
        {dialog ? <RecordForm fields={dialog.fields} record={dialog.record?.(open.user)} onSubmit={save} onCancel={close} /> : null}
      </Modal>
    </div>
  );
}
