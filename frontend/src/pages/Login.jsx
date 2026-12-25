import { useEffect, useState } from "react";
import { useLocation, useNavigate, useSearchParams } from "react-router-dom";
import Button from "../components/Button";
import ErrorState from "../components/ErrorState";
import FormInput from "../components/FormInput";
import Logo from "../components/Logo";
import { saveAuth } from "../libs/auth";
import { login } from "../services/accountApi";
import { extractApiError } from "../utils/errors";

export default function Login() {
  const navigate = useNavigate();
  const { state } = useLocation();
  const [searchParams] = useSearchParams();
  const [form, setForm] = useState({ email: "", password: "" });
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    document.title = "Masuk · Gudangin WMS";
  }, []);

  const setField = (event) => setForm((current) => ({ ...current, [event.target.name]: event.target.value }));

  async function handleSubmit(event) {
    event.preventDefault();
    setError("");
    setLoading(true);
    try {
      const { token, user } = await login({ email: form.email.trim(), password: form.password });
      saveAuth(token, user);
      navigate(state?.from || "/", { replace: true });
    } catch (failure) {
      setError(extractApiError(failure));
      setLoading(false);
    }
  }

  return (
    <main className="flex min-h-screen items-center justify-center p-4">
      <div className="card w-full max-w-sm p-7">
        <div className="mb-6 flex items-center gap-3">
          <Logo size={40} />
          <div>
            <h1 className="text-xl font-semibold tracking-tight text-gray-900">Gudangin WMS</h1>
            <p className="text-sm text-muted">Masuk untuk melanjutkan</p>
          </div>
        </div>

        <form onSubmit={handleSubmit} className="space-y-4">
          {searchParams.has("expired") && !error ? (
            <div className="notice notice-warning" role="status">Sesi Anda berakhir. Silakan masuk lagi.</div>
          ) : null}
          {error ? <ErrorState title="Tidak bisa masuk" message={error} /> : null}
          <FormInput label="Email" type="email" name="email" autoComplete="username" autoFocus required value={form.email} onChange={setField} />
          <FormInput label="Password" type="password" name="password" autoComplete="current-password" required value={form.password} onChange={setField} />
          <Button type="submit" loading={loading} className="w-full">Masuk</Button>
        </form>
      </div>
    </main>
  );
}
