import { ChevronLeft, ChevronRight } from "lucide-react";
import { formatNumber } from "../utils/format";
import Button from "./Button";

const PAGE_SIZES = [10, 20, 50, 100];

export default function PaginationControls({ page, totalPages, total, limit, onPageChange, onLimitChange }) {
  const start = total ? (page - 1) * limit + 1 : 0;
  const end = Math.min(page * limit, total);

  return (
    <nav aria-label="Navigasi halaman" className="flex flex-col gap-3 px-1 pt-4 text-sm sm:flex-row sm:items-center sm:justify-between">
      <div className="text-muted">
        Menampilkan {formatNumber(start)}–{formatNumber(end)} dari {formatNumber(total)} data
      </div>
      <div className="flex items-center gap-2">
        <select
          className="form-control w-auto"
          value={limit}
          onChange={(event) => onLimitChange(Number(event.target.value))}
          aria-label="Jumlah data per halaman"
        >
          {PAGE_SIZES.map((value) => (
            <option key={value} value={value}>{value} / halaman</option>
          ))}
        </select>
        <Button variant="outline" size="sm" icon={ChevronLeft} aria-label="Halaman sebelumnya" disabled={page <= 1} onClick={() => onPageChange(page - 1)} />
        <span className="whitespace-nowrap px-2 tabular-nums">{formatNumber(page)} / {formatNumber(totalPages)}</span>
        <Button variant="outline" size="sm" icon={ChevronRight} aria-label="Halaman berikutnya" disabled={page >= totalPages} onClick={() => onPageChange(page + 1)} />
      </div>
    </nav>
  );
}
