import { useEffect, useState } from "react";
import { getInbound } from "../services/inboundApi";
import Table from "../components/Table";

export default function InboundList() {
    const [rows, setRows] = useState([]);

    useEffect(() => {
        getInbound().then(data => {

            const mapped = data.map(item => {
                // hitung total dari semua detail
                let totalDus = 0;
                let totalPcs = 0;

                item.details.forEach(d => {
                    totalDus += d.trxInDQtyDus || 0;
                    totalPcs += d.trxInDQtyPcs || 0;
                });

                return {
                    trxNo: item.trxInNo,
                    supplierId: item.trxInSupplId,
                    warehouseId: item.whsId,
                    qtyDus: totalDus,
                    qtyPcs: totalPcs,
                    date: item.trxInDate?.Time || "-",
                };
            });

            setRows(mapped);
        });
    }, []);

    return (
        <div>
            <h1 className="text-2xl font-semibold mb-4">Inbound List</h1>

            <Table
                columns={["Inbound No", "Supplier", "Warehouse", "Qty Dus", "Qty Pcs", "Date"]}
                data={rows}
            />
        </div>
    );
}
