import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { Boxes, Package, Plus, Warehouse } from "lucide-react";
import DataTable from "../components/DataTable";
import PageHeader from "../components/PageHeader";
import StatCard from "../components/StatCard";
import Card from "../components/Card";
import SelectInput from "../components/SelectInput";
import Button from "../components/Button";
import { StatusBadge } from "../components/Badge";
import { getStock } from "../services/stockApi";
import { getProducts, getWarehouses } from "../services/masterApi";
import { canManageInventoryTransactions } from "../utils/roles";

export default function Dashboard() {
    const [stock, setStock] = useState([]);
    const [products, setProducts] = useState([]);
    const [warehouses, setWarehouses] = useState([]);
    const [filterWarehouse, setFilterWarehouse] = useState("");
    const [loading, setLoading] = useState(false);
    const canCreateInbound = canManageInventoryTransactions();

    useEffect(() => {
        getWarehouses().then(data => setWarehouses(data));
        getProducts().then(data => setProducts(data)).catch(() => setProducts([]));
    }, []);

    useEffect(() => {
        setLoading(true);
        getStock(filterWarehouse).then(data => setStock(data)).finally(() => setLoading(false));
    }, [filterWarehouse]);

    const totalPcs = stock.reduce((total, row) => total + (Number(row.totalPcs) || 0), 0);
    const lowOrEmptyStock = stock.filter((row) => Number(row.totalPcs || 0) <= 0).length;
    const columns = [
        {
            key: "product",
            header: "Produk",
            render: (row) => (
                <div>
                    <div className="font-semibold text-gray-900">{row.productName || row.productId || "-"}</div>
                    <div className="text-xs text-muted">{row.productSku || row.sku || "-"}</div>
                </div>
            ),
        },
        { key: "warehouseName", header: "Gudang", render: (row) => row.warehouseName || row.warehouseId || "-", },
        { key: "qtyDus", header: "Qty Dus", align: "right" },
        { key: "qtyPcs", header: "Qty Pcs", align: "right" },
        { key: "totalPcs", header: "Total PCS", align: "right" },
        { key: "status", header: "Status", render: (row) => <StatusBadge value={Number(row.totalPcs || 0) <= 0 ? "EMPTY" : "ACTIVE"} /> },
    ];

    return (
        <div className="page-stack">
            <PageHeader
                title="Dasbor"
                subtitle="Ringkasan stok berdasarkan data operasional Gudangin."
                actions={canCreateInbound ? (
                    <Link to="/inbound/create">
                        <Button type="button" icon={Plus}>Buat Barang Masuk</Button>
                    </Link>
                ) : null}
            />

            <Card>
                <div className="max-w-xs">
                    <SelectInput label="Filter gudang" value={filterWarehouse} onChange={(e) => setFilterWarehouse(e.target.value)}>
                        <option value="">Semua Gudang</option>
                        {warehouses.map(w => (
                            <option key={w.warehousePK} value={w.warehousePK}>
                                {w.warehouseName}
                            </option>
                        ))}
                    </SelectInput>
                </div>
            </Card>

            <div className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-4">
                <StatCard label="Total Produk" value={products.length} helper="Dari master produk" icon={Package} />
                <StatCard label="Total Stok PCS" value={totalPcs.toLocaleString("id-ID")} helper="Berdasarkan filter aktif" icon={Boxes} />
                <StatCard label="Total Gudang" value={warehouses.length} helper="Dari master gudang" icon={Warehouse} />
                <StatCard label="Stok Rendah/Kosong" value={lowOrEmptyStock} helper="Baris stok dengan total PCS 0" icon={Boxes} />
            </div>

            <Card padded={false}>
                <div className="border-b px-4 py-3">
                    <h2 className="font-semibold text-gray-900">Overview Stok</h2>
                    <p className="text-sm text-muted">SKU, produk, gudang, dus, pcs, dan total pcs.</p>
                </div>
                <div className="p-4">
                    <DataTable columns={columns} rows={stock} rowKey="stockId" loading={loading} emptyMessage="Belum ada data stok" />
                </div>
            </Card>
        </div>
    );
}
