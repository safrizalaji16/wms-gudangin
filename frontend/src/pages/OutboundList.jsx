import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { cancelOutbound, getOutboundPage } from "../services/outboundApi";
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

export default function OutboundList() {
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
            const data = await getOutboundPage({ page, limit });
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
        { key: "trxOutNo", header: "No Barang Keluar" },
        { key: "customerName", header: "Pelanggan", render: (row) => row.customerName || row.trxOutSupplId },
        { key: "warehouseName", header: "Gudang", render: (row) => row.warehouseName || row.whsId },
        {
            key: "qtyDus",
            header: "Qty Dus",
            align: "right",
            render: (row) => (row.details || []).reduce((total, item) => total + (item.trxOutDQtyDus || 0), 0),
        },
        {
            key: "qtyPcs",
            header: "Qty Pcs",
            align: "right",
            render: (row) => (row.details || []).reduce((total, item) => total + (item.trxOutDQtyPcs || 0), 0),
        },
        { key: "status", header: "Status", render: (row) => <StatusBadge value={row.status} /> },
        { key: "trxOutDate", header: "Tanggal", render: (row) => formatDate(row.trxOutDate) },
    ];
    columns.push({
        key: "detail",
        header: "Detail",
        render: (row) => (
            <Link to={`/outbound/${row.trxOutPK}`}>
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
        const result = await confirmWithReason(`Cancel outbound ${row.trxOutNo}?`);
        if (!result.isConfirmed) return;
        try {
            await cancelOutbound(row.trxOutPK, result.value.trim());
            await alertSuccess("Transaksi barang keluar dibatalkan.");
            await loadRows(meta.page, meta.limit);
        } catch (err) {
            await alertError(extractApiError(err));
        }
    }

    return (
        <div className="page-stack">
            <PageHeader
                title="Barang Keluar"
                subtitle="Daftar transaksi pengeluaran barang dari gudang."
                actions={canCreate ? (
                    <Link to="/outbound/create"><Button type="button" icon={Plus}>Buat Barang Keluar</Button></Link>
                ) : null}
            />

            <Card padded={false}>
                <div className="p-4">
                    {error ? (
                        <ErrorState message={error} onRetry={() => loadRows(meta.page, meta.limit)} />
                    ) : (
                        <>
                            <DataTable columns={columns} rows={rows} rowKey="trxOutPK" loading={loading} emptyMessage="Belum ada transaksi barang keluar." />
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
