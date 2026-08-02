import { useEffect, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import DataTable from "../components/DataTable";
import ErrorState from "../components/ErrorState";
import PageHeader from "../components/PageHeader";
import Card from "../components/Card";
import Button from "../components/Button";
import { StatusBadge } from "../components/Badge";
import { alertError, alertSuccess, confirmWithReason } from "../libs/alert";
import { cancelInbound, getInboundById } from "../services/inboundApi";
import { cancelOutbound, getOutboundById } from "../services/outboundApi";
import { extractApiError, formatDate } from "../utils/format";
import { canManageMasterData } from "../utils/roles";
import { ArrowLeft, XCircle } from "lucide-react";

export default function TransactionDetail({ config }) {
  const { id } = useParams();
  const navigate = useNavigate();
  const [transaction, setTransaction] = useState(null);
  const [loading, setLoading] = useState(false);
  const [cancelling, setCancelling] = useState(false);
  const [error, setError] = useState("");
  const canCancel = canManageMasterData();

  async function loadDetail() {
    setLoading(true);
    setError("");
    try {
      setTransaction(await config.get(id));
    } catch (err) {
      setError(extractApiError(err));
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    loadDetail();
  }, [id, config.key]);

  async function handleCancel() {
    if (!transaction) return;
    const result = await confirmWithReason(`Cancel ${config.singular.toLowerCase()} ${transaction[config.noKey]}?`);
    if (!result.isConfirmed) return;
    try {
      setCancelling(true);
      await config.cancel(transaction[config.idKey], result.value.trim());
      await alertSuccess(`${config.singular} dibatalkan.`);
      await loadDetail();
    } catch (err) {
      await alertError(extractApiError(err));
    } finally {
      setCancelling(false);
    }
  }

  if (error) {
    return <ErrorState message={error} onRetry={loadDetail} />;
  }

  if (loading && !transaction) {
    return <Card>Memuat detail...</Card>;
  }

  if (!transaction) return null;

  const status = transaction.status || "-";
  const showCancel = canCancel && status !== "CANCELLED";

  return (
    <div className="page-stack">
      <PageHeader
        title={config.title}
        subtitle={transaction[config.noKey] || transaction[config.idKey]}
        actions={(
          <>
          {showCancel ? (
            <Button type="button" variant="danger" icon={XCircle} loading={cancelling} onClick={handleCancel}>
              Batalkan Transaksi
            </Button>
          ) : null}
          <Button type="button" variant="outline" icon={ArrowLeft} onClick={() => navigate(config.backPath)}>
            Kembali
          </Button>
          </>
        )}
      />

      <Card>
        <div className="mb-4 flex items-center justify-between gap-3">
          <div>
            <h2 className="font-semibold text-gray-900">Ringkasan Transaksi</h2>
            <p className="text-sm text-muted">Informasi gudang, partner, status, dan waktu transaksi.</p>
          </div>
          <StatusBadge value={status} />
        </div>
        <div className="grid grid-cols-1 gap-3 text-sm sm:grid-cols-2 lg:grid-cols-3">
        {config.fields.map((field) => (
          <div key={field.key}>
            <div className="text-gray-500">{field.label}</div>
            <div className="font-medium">{field.key === "status" ? <StatusBadge value={transaction[field.key]} /> : field.format ? field.format(transaction[field.key], transaction) : transaction[field.key] || "-"}</div>
          </div>
        ))}
        </div>
      </Card>

      {status === "CANCELLED" ? (
        <div className="rounded-lg border border-red-200 bg-red-50 p-4 text-sm">
          <div className="font-medium text-red-700">Pembatalan</div>
          <div className="text-red-700 mt-1">{transaction.cancellationReason || "-"}</div>
        </div>
      ) : null}

      <Card padded={false}>
        <div className="border-b px-4 py-3">
          <h2 className="font-semibold text-gray-900">Detail Item</h2>
        </div>
        <div className="p-4">
          <DataTable columns={config.itemColumns} rows={transaction.details || []} rowKey={config.itemKey} emptyMessage="Belum ada item transaksi." />
        </div>
      </Card>

      <Link to={config.backPath} className="inline-flex text-sm font-semibold text-blue-700 hover:underline">
        Kembali ke daftar
      </Link>
    </div>
  );
}

export const transactionPages = {
  inbound: {
    key: "inbound",
    title: "Detail Barang Masuk",
    singular: "Barang masuk",
    backPath: "/inbound",
    idKey: "trxInPK",
    noKey: "trxInNo",
    itemKey: "trxInDPK",
    get: getInboundById,
    cancel: cancelInbound,
    fields: [
      { key: "trxInNo", label: "No Barang Masuk" },
      { key: "status", label: "Status" },
      { key: "warehouseName", label: "Gudang", format: (value, row) => value || row.whsId },
      { key: "supplierName", label: "Pemasok", format: (value, row) => value || row.trxInSupplId },
      { key: "trxInDate", label: "Tanggal Transaksi", format: formatDate },
      { key: "createdAt", label: "Dibuat", format: formatDate },
      { key: "trxInNotes", label: "Catatan" },
    ],
    itemColumns: [
      { key: "productSku", header: "SKU" },
      { key: "productName", header: "Produk" },
      { key: "trxInDQtyDus", header: "Qty Dus", align: "right" },
      { key: "trxInDQtyPcs", header: "Qty Pcs", align: "right" },
      { key: "pcsPerDus", header: "Pcs/Dus", align: "right" },
      { key: "totalPcs", header: "Total PCS", align: "right" },
    ],
  },
  outbound: {
    key: "outbound",
    title: "Detail Barang Keluar",
    singular: "Barang keluar",
    backPath: "/outbound",
    idKey: "trxOutPK",
    noKey: "trxOutNo",
    itemKey: "trxOutDPK",
    get: getOutboundById,
    cancel: cancelOutbound,
    fields: [
      { key: "trxOutNo", label: "No Barang Keluar" },
      { key: "status", label: "Status" },
      { key: "warehouseName", label: "Gudang", format: (value, row) => value || row.whsId },
      { key: "customerName", label: "Pelanggan", format: (value, row) => value || row.trxOutSupplId },
      { key: "trxOutDate", label: "Tanggal Transaksi", format: formatDate },
      { key: "createdAt", label: "Dibuat", format: formatDate },
      { key: "trxOutNotes", label: "Catatan" },
    ],
    itemColumns: [
      { key: "productSku", header: "SKU" },
      { key: "productName", header: "Produk" },
      { key: "trxOutDQtyDus", header: "Qty Dus", align: "right" },
      { key: "trxOutDQtyPcs", header: "Qty Pcs", align: "right" },
      { key: "pcsPerDus", header: "Pcs/Dus", align: "right" },
      { key: "totalPcs", header: "Total PCS", align: "right" },
    ],
  },
};
