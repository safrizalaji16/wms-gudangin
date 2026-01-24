import { useEffect, useState } from "react";
import Table from "../components/Table";
import { getStock } from "../services/stockApi";

export default function Dashboard() {
    const [stock, setStock] = useState([]);

    useEffect(() => {
        getStock().then(res => setStock(res.data));
    }, []);

    return (
        <div className="space-y-10">

            <div>
                <h1 className="text-2xl font-semibold mb-4">Laporan Stok</h1>

                <Table
                    columns={["Gudang", "Produk", "Qty Dus", "Qty Pcs"]}
                    data={stock}
                />
            </div>

        </div>
    );
}
