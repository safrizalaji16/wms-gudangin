import { ArrowDown, ArrowUp, ChevronsUpDown } from "lucide-react";
import EmptyState from "./EmptyState";
import LoadingSkeleton from "./LoadingSkeleton";

const cellClass = (column) => [column.align === "right" ? "numeric" : "", column.nowrap ? "whitespace-nowrap" : ""].filter(Boolean).join(" ");

function SortableHeader({ column, sort }) {
  const direction = sort.sortBy === column.sortKey ? sort.sortDir : "";
  const Icon = { asc: ArrowUp, desc: ArrowDown }[direction] || ChevronsUpDown;
  return (
    <button type="button" className={`sort-button ${direction ? "active" : ""}`} onClick={() => sort.toggleSort(column.sortKey)}>
      {column.header}
      <Icon size={13} aria-hidden="true" />
    </button>
  );
}

function ariaSort(column, sort) {
  if (!sort || !column.sortKey) return undefined;
  if (sort.sortBy !== column.sortKey) return "none";
  return sort.sortDir === "desc" ? "descending" : "ascending";
}

// Pass `sort` ({ sortBy, sortDir, toggleSort }) to make every column with a
// `sortKey` sortable.
export default function DataTable({ columns, rows, rowKey, sort, loading = false, emptyMessage = "Belum ada data.", emptyDescription }) {
  const hasRows = rows?.length > 0;
  if (loading && !hasRows) return <LoadingSkeleton rows={6} />;
  if (!hasRows) return <EmptyState message={emptyMessage} description={emptyDescription} />;

  return (
    <div className={`table-shell ${loading ? "is-refreshing" : ""}`} aria-busy={loading}>
      <table className="data-table">
        <thead>
          <tr>
            {columns.map((column) => (
              <th key={column.key} scope="col" className={cellClass(column)} aria-sort={ariaSort(column, sort)}>
                {sort && column.sortKey ? <SortableHeader column={column} sort={sort} /> : column.header}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((row, index) => (
            <tr key={row[rowKey] || index}>
              {columns.map((column) => (
                <td key={column.key} className={cellClass(column)}>
                  {column.render ? column.render(row) : row[column.key] || "-"}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
