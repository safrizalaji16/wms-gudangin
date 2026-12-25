import { AlertCircle } from "lucide-react";
import Button from "./Button";

export default function ErrorState({ title = "Terjadi kesalahan", message, onRetry }) {
  return (
    <div className="notice notice-danger" role="alert">
      <AlertCircle size={18} aria-hidden="true" className="mt-0.5 shrink-0" />
      <div>
        <div className="font-semibold">{title}</div>
        <div className="mt-1">{message}</div>
        {onRetry ? <Button variant="outline" size="sm" className="mt-3" onClick={onRetry}>Coba lagi</Button> : null}
      </div>
    </div>
  );
}
