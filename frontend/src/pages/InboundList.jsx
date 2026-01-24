import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { getInbound } from "../services/inboundApi";
import Table from "../components/Table";

export default function InboundList() {
    const [rows, setRows] = useState([]);

    useEffect(() => {
        getInbound().then(data => {
            const mapped = data.map(item => {
                let totalDus = 0;
                let totalPcs = 0;

                item.details?.forEach(d => {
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

            {/* HEADER + BUTTON */}
            <div className="flex justify-between items-center mb-4">
                <h1 className="text-2xl font-semibold">Inbound List</h1>

                <Link
                    to="/inbound/create"
                    className="px-4 py-2 bg-blue-600 text-white rounded hover:bg-blue-700"
                >
                    + Create Inbound
                </Link>
            </div>

            {/* TABLE */}
            <Table
                columns={[
                    "Inbound No",
                    "Supplier",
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
