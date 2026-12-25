import { useCallback } from "react";
import { useParams } from "react-router-dom";
import { ArrowLeft, XCircle } from "lucide-react";
import { StatusBadge } from "../components/Badge";
import Button from "../components/Button";
import Card from "../components/Card";
import DataTable from "../components/DataTable";
import ErrorState from "../components/ErrorState";
import LoadingSkeleton from "../components/LoadingSkeleton";
import PageHeader from "../components/PageHeader";
import useCancelTransaction from "../hooks/useCancelTransaction";
import useResource from "../hooks/useResource";
import { formatDateTime } from "../utils/format";
import { canCancelTransactions } from "../utils/roles";

function CancellationNotice({ transaction }) {
  return (
    <div className="notice notice-danger">
      <XCircle size={18} aria-hidden="true" className="mt-0.5 shrink-0" />
      <div>
        <div className="font-semibold">Dibatalkan pada {formatDateTime(transaction.cancelledAt)}</div>
        <div className="mt-1">Alasan: {transaction.cancellationReason || "-"}</div>
      </div>
    </div>
  );
}

export default function TransactionDetail({ config }) {
  const { id } = useParams();
  const { api } = config;
  const load = useCallback(() => api.get(id), [api, id]);
  const { data: transaction, error, loading, reload } = useResource(load);
  const { cancel, cancellingId } = useCancelTransaction(config, reload);

  const backButton = <Button to={config.path} variant="outline" icon={ArrowLeft}>Kembali</Button>;

  if (!transaction) {
    return (
      <div className="page-stack">
        <PageHeader title={config.name} actions={backButton} />
        {error ? <ErrorState message={error} onRetry={reload} /> : <Card>{loading ? <LoadingSkeleton rows={6} /> : null}</Card>}
      </div>
    );
  }

  const canCancel = api.cancel && canCancelTransactions() && transaction.status === "ACTIVE";

  return (
    <div className="page-stack">
      <PageHeader
        title={transaction[config.noKey]}
        subtitle={`Detail ${config.name.toLowerCase()}`}
        actions={(
          <>
            {backButton}
            {canCancel ? (
              <Button variant="danger" icon={XCircle} loading={!!cancellingId} onClick={() => cancel(transaction)}>Batalkan Transaksi</Button>
            ) : null}
          </>
        )}
      />

      {transaction.status === "CANCELLED" ? <CancellationNotice transaction={transaction} /> : null}

      <Card title="Ringkasan" actions={transaction.status ? <StatusBadge value={transaction.status} /> : null}>
        <dl className="grid grid-cols-1 gap-4 text-sm sm:grid-cols-2 lg:grid-cols-3">
          {config.fields.map((field) => (
            <div key={field.key} className="min-w-0">
              <dt className="text-muted">{field.label}</dt>
              <dd className="mt-0.5 break-words font-medium">
                {(field.format ? field.format(transaction[field.key], transaction) : transaction[field.key]) || "-"}
              </dd>
            </div>
          ))}
        </dl>
      </Card>

      <Card title="Daftar Barang">
        <DataTable columns={config.itemColumns} rows={transaction[config.itemsKey]} rowKey={config.itemKey} emptyMessage="Tidak ada barang." />
      </Card>
    </div>
  );
}
