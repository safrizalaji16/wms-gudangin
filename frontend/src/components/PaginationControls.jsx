import { ChevronLeft, ChevronRight } from "lucide-react";
import Button from "./Button";

export default function PaginationControls({ page, totalPages, total, limit, onPageChange, onLimitChange }) {
  const safeTotalPages = Math.max(totalPages || 0, 1);
  const start = total ? ((page - 1) * limit) + 1 : 0;
  const end = total ? Math.min(page * limit, total) : 0;

  return (
    <div className="flex flex-col gap-3 border-t border-gray-100 px-1 pt-4 text-sm sm:flex-row sm:items-center sm:justify-between">
      <div className="text-muted">
        Menampilkan {start}-{end} dari {total || 0} data
      </div>
      <div className="flex items-center gap-2">
        <select
          className="form-control"
          value={limit}
          onChange={(event) => onLimitChange(Number(event.target.value))}
          aria-label="Jumlah data per halaman"
        >
          {[10, 20, 50].map((value) => (
            <option key={value} value={value}>{value} / halaman</option>
          ))}
        </select>
        <Button
          type="button"
          variant="outline"
          size="sm"
          icon={ChevronLeft}
          aria-label="Halaman sebelumnya"
          disabled={page <= 1}
          onClick={() => onPageChange(page - 1)}
        />
        <span className="px-2">
          {page} / {safeTotalPages}
        </span>
        <Button
          type="button"
          variant="outline"
          size="sm"
          icon={ChevronRight}
          aria-label="Halaman berikutnya"
          disabled={page >= safeTotalPages}
          onClick={() => onPageChange(page + 1)}
        />
      </div>
    </div>
  );
}
