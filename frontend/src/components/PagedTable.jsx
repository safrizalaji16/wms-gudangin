import Card from "./Card";
import DataTable from "./DataTable";
import ErrorState from "./ErrorState";
import PaginationControls from "./PaginationControls";

// `list` is the result of usePagedList.
export default function PagedTable({ list, columns, rowKey, emptyMessage }) {
  if (list.error) return <ErrorState message={list.error} onRetry={list.reload} />;

  return (
    <Card>
      <DataTable
        columns={columns}
        rows={list.items}
        rowKey={rowKey}
        sort={list}
        loading={list.loading}
        emptyMessage={list.hasFilters ? "Tidak ada data yang cocok." : emptyMessage}
        emptyDescription={list.hasFilters ? "Coba ubah kata kunci atau filter." : undefined}
      />
      <PaginationControls
        page={list.page}
        limit={list.limit}
        total={list.total}
        totalPages={list.totalPages}
        onPageChange={list.setPage}
        onLimitChange={list.setLimit}
      />
    </Card>
  );
}
