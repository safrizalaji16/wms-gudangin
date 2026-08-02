import { AlertCircle } from "lucide-react";
import Button from "./Button";

export default function ErrorState({ message, onRetry }) {
  return (
    <div className="rounded-lg border border-red-200 bg-red-50 p-4 text-sm text-red-700">
      <div className="flex items-start gap-3">
        <AlertCircle size={18} aria-hidden="true" />
        <div>
          <div className="font-semibold">Terjadi kesalahan</div>
          <div className="mt-1">{message}</div>
        </div>
      </div>
      {onRetry && (
        <Button type="button" variant="outline" size="sm" className="mt-3" onClick={onRetry}>Coba lagi</Button>
      )}
    </div>
  );
}
