import { useEffect, useState } from "react";
import { getOutbound } from "../services/outboundApi";
import Table from "../components/Table";

export default function OutboundList() {
    const [rows, setRows] = useState([]);

    useEffect(() => {
        getOutbound().then(data => {

            const mapped = data.map(item => {
                // hitung total qty dari semua detail
                let totalDus = 0;
                let totalPcs = 0;

                item.details?.forEach(d => {
                    totalDus += d.trxOutDQtyDus || 0;
                    totalPcs += d.trxOutDQtyPcs || 0;
                });

                return {
                    trxNo: item.trxOutNo,               // nomor outbound
                    customerId: item.trxOutSupplId,     // customer id
                    warehouseId: item.whsId,            // warehouse
                    qtyDus: totalDus,
                    qtyPcs: totalPcs,
                    date: item.trxOutDate?.Time || "-", // tanggal
                };
            });

            setRows(mapped);
        });
    }, []);

    return (
        <div>
            <h1 className="text-2xl font-semibold mb-4">Outbound List</h1>

            <Table
                columns={[
                    "Outbound No",
                    "Customer",
                    "Warehouse",
                    "Qty Dus",
                    "Qty Pcs",
                    "Date",
                ]}
                data={rows}
            />
        </div>
    );
}
