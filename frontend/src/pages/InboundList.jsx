import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { cancelInbound, getInboundPage } from "../services/inboundApi";
import DataTable from "../components/DataTable";
import PaginationControls from "../components/PaginationControls";
import ErrorState from "../components/ErrorState";
import PageHeader from "../components/PageHeader";
import Card from "../components/Card";
import Button from "../components/Button";
import { StatusBadge } from "../components/Badge";
import { extractApiError, formatDate } from "../utils/format";
import { canManageMasterData } from "../utils/roles";
import { alertError, alertSuccess, confirmWithReason } from "../libs/alert";
import { Eye, Plus, XCircle } from "lucide-react";

export default function InboundList() {
    const [rows, setRows] = useState([]);
    const [meta, setMeta] = useState({ page: 1, limit: 10, total: 0, totalPages: 1 });
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState("");
    const canCancel = canManageMasterData();
    const canCreate = true;

    async function loadRows(page = meta.page, limit = meta.limit) {
        setLoading(true);
        setError("");
        try {
            const data = await getInboundPage({ page, limit });
            setRows(data.items || []);
            setMeta({
                page: data.page || page,
                limit: data.limit || limit,
                total: data.total || 0,
                totalPages: data.totalPages || 1,
            });
        } catch (err) {
            setError(extractApiError(err));
        } finally {
            setLoading(false);
        }
    }

    useEffect(() => {
        loadRows(1, 10);
    }, []);

    const columns = [
        { key: "trxInNo", header: "No Barang Masuk" },
        { key: "supplierName", header: "Pemasok", render: (row) => row.supplierName || row.trxInSupplId },
        { key: "warehouseName", header: "Gudang", render: (row) => row.warehouseName || row.whsId },
        {
            key: "qtyDus",
            header: "Qty Dus",
            align: "right",
            render: (row) => (row.details || []).reduce((total, item) => total + (item.trxInDQtyDus || 0), 0),
        },
        {
            key: "qtyPcs",
            header: "Qty Pcs",
            align: "right",
            render: (row) => (row.details || []).reduce((total, item) => total + (item.trxInDQtyPcs || 0), 0),
        },
        { key: "status", header: "Status", render: (row) => <StatusBadge value={row.status} /> },
        { key: "trxInDate", header: "Tanggal", render: (row) => formatDate(row.trxInDate) },
    ];
    columns.push({
        key: "detail",
        header: "Detail",
        render: (row) => (
            <Link to={`/inbound/${row.trxInPK}`}>
                <Button type="button" variant="outline" size="sm" icon={Eye}>Detail</Button>
            </Link>
        ),
    });
    if (canCancel) {
        columns.push({
            key: "actions",
            header: "Aksi",
            render: (row) => row.status === "CANCELLED" ? "-" : (
                <Button type="button" variant="outline" size="sm" icon={XCircle} onClick={() => handleCancel(row)}>Cancel</Button>
            ),
        });
    }

    async function handleCancel(row) {
        const result = await confirmWithReason(`Cancel inbound ${row.trxInNo}?`);
        if (!result.isConfirmed) return;
        try {
            await cancelInbound(row.trxInPK, result.value.trim());
            await alertSuccess("Transaksi barang masuk dibatalkan.");
            await loadRows(meta.page, meta.limit);
        } catch (err) {
            await alertError(extractApiError(err));
        }
    }

    return (
        <div className="page-stack">
            <PageHeader
                title="Barang Masuk"
                subtitle="Daftar transaksi penerimaan barang ke gudang."
                actions={canCreate ? (
                    <Link to="/inbound/create"><Button type="button" icon={Plus}>Buat Barang Masuk</Button></Link>
                ) : null}
            />

            <Card padded={false}>
                <div className="p-4">
                    {error ? (
                        <ErrorState message={error} onRetry={() => loadRows(meta.page, meta.limit)} />
                    ) : (
                        <>
                            <DataTable columns={columns} rows={rows} rowKey="trxInPK" loading={loading} emptyMessage="Belum ada transaksi barang masuk." />
                            <PaginationControls
                                page={meta.page}
                                limit={meta.limit}
                                total={meta.total}
                                totalPages={meta.totalPages}
                                onPageChange={(page) => loadRows(page, meta.limit)}
                                onLimitChange={(limit) => loadRows(1, limit)}
                            />
                        </>
                    )}
                </div>
            </Card>
        </div>
    );
}
