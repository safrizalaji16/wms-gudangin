import { useNavigate } from "react-router-dom";
import Card from "../components/Card";
import PageHeader from "../components/PageHeader";
import RecordForm from "../components/RecordForm";
import { notifySuccess } from "../libs/alert";
import { clearAuth, getUser } from "../libs/auth";
import { changePassword } from "../services/accountApi";
import { roleLabels } from "../utils/labels";

const passwordFields = [
  { name: "currentPassword", label: "Password saat ini", type: "password", required: true, autoComplete: "current-password" },
  {
    name: "newPassword",
    label: "Password baru",
    type: "password",
    required: true,
    minLength: 8,
    maxLength: 72,
    autoComplete: "new-password",
    helper: "Minimal 8 karakter.",
  },
];

export default function AccountPage() {
  const navigate = useNavigate();
  const user = getUser();
  const profile = [["Nama", user?.name], ["Email", user?.email], ["Role", roleLabels[user?.roleCode]]];

  // A new password ends every session of this account, including this one.
  async function submit(payload) {
    await changePassword(payload);
    clearAuth();
    notifySuccess("Password diganti. Silakan masuk lagi.");
    navigate("/login", { replace: true });
  }

  return (
    <div className="page-stack">
      <PageHeader title="Akun Saya" subtitle="Lihat profil dan ganti password." />
      <div className="grid items-start gap-4 lg:grid-cols-2">
        <Card title="Profil">
          <dl className="grid gap-4 text-sm">
            {profile.map(([label, value]) => (
              <div key={label}>
                <dt className="text-muted">{label}</dt>
                <dd className="mt-0.5 break-words font-medium">{value || "-"}</dd>
              </div>
            ))}
          </dl>
        </Card>
        <Card title="Ganti Password" subtitle="Anda akan keluar dari semua perangkat setelah menggantinya.">
          <RecordForm fields={passwordFields} submitLabel="Ganti Password" onSubmit={submit} />
        </Card>
      </div>
    </div>
  );
}
