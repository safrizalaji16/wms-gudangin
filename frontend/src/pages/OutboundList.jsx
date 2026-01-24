import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { getOutbound } from "../services/outboundApi";
import Table from "../components/Table";

export default function OutboundList() {
    const [rows, setRows] = useState([]);

    useEffect(() => {
        getOutbound().then(data => {

            const mapped = data.map(item => {
                let totalDus = 0;
                let totalPcs = 0;

                item.details?.forEach(d => {
                    totalDus += d.trxOutDQtyDus || 0;
                    totalPcs += d.trxOutDQtyPcs || 0;
                });

                return {
                    trxNo: item.trxOutNo,
                    customerId: item.trxOutSupplId,
                    warehouseId: item.whsId,
                    qtyDus: totalDus,
                    qtyPcs: totalPcs,
                    date: item.trxOutDate?.Time || "-",
                };
            });

            setRows(mapped);
        });
    }, []);

    return (
        <div>

            {/* HEADER + BUTTON */}
            <div className="flex justify-between items-center mb-4">
                <h1 className="text-2xl font-semibold">Outbound List</h1>

                <Link
                    to="/outbound/create"
                    className="px-4 py-2 bg-green-600 text-white rounded hover:bg-green-700"
                >
                    + Create Outbound
                </Link>
            </div>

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
