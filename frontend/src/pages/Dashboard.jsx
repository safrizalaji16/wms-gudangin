import { useEffect, useState } from "react";
import Table from "../components/Table";
import { getStock } from "../services/stockApi";
import { getWarehouses } from "../services/masterApi";

export default function Dashboard() {
    const [stock, setStock] = useState([]);
    const [warehouses, setWarehouses] = useState([]);
    const [filterWarehouse, setFilterWarehouse] = useState("");

    useEffect(() => {
        getWarehouses().then(data => setWarehouses(data));
    }, []);

    useEffect(() => {
        getStock(filterWarehouse).then(data => setStock(data));
    }, [filterWarehouse]);

    return (
        <div className="space-y-10">

            <div className="flex justify-between items-center">
                <h1 className="text-2xl font-semibold">Laporan Stok</h1>

                <select
                    className="border p-2 rounded"
                    value={filterWarehouse}
                    onChange={(e) => setFilterWarehouse(e.target.value)}
                >
                    <option value="">Semua Gudang</option>
                    {warehouses.map(w => (
                        <option key={w.warehousePK} value={w.warehousePK}>
                            {w.warehouseName}
                        </option>
                    ))}
                </select>
            </div>

            <Table
                columns={["Produk", "Qty Dus", "Qty Pcs"]}
                data={stock.map(s => ({
                    productName: s.productName,
                    qtyDus: s.qtyDus,
                    qtyPcs: s.qtyPcs
                }))}
            />
        </div>
    );
}
