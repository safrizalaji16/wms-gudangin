import { useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";

import { getCustomers, getProducts, getWarehouses } from "../services/masterApi";
import { createOutbound } from "../services/outboundApi";

export default function OutboundCreate() {
    const nav = useNavigate();

    const [customers, setCustomers] = useState([]);
    const [products, setProducts] = useState([]);
    const [warehouses, setWarehouses] = useState([]);

    const [form, setForm] = useState({
        trxOutNo: "",
        trxOutSupplId: "",
        whsId: "",
        trxOutDate: "",
        trxOutNotes: ""
    });

    const [detail, setDetail] = useState({
        trxOutDProductId: "",
        trxOutDQtyDus: "",
        trxOutDQtyPcs: ""
    });

    useEffect(() => {
        getCustomers().then(data => setCustomers(data));
        getProducts().then(data => setProducts(data));
        getWarehouses().then(data => setWarehouses(data));
    }, []);


    function handleHeaderChange(e) {
        setForm({ ...form, [e.target.name]: e.target.value });
    }

    function handleDetailChange(e) {
        setDetail({ ...detail, [e.target.name]: e.target.value });
    }

    async function handleSubmit() {
        const payload = {
            ...form,
            details: [
                {
                    trxOutDProductId: detail.trxOutDProductId,
                    trxOutDQtyDus: Number(detail.trxOutDQtyDus),
                    trxOutDQtyPcs: Number(detail.trxOutDQtyPcs)
                }
            ]
        };

        try {
            await createOutbound(payload);
            alert("Outbound berhasil dibuat!");
            nav("/outbound");
        } catch (err) {
            console.error(err);
            alert("Gagal menyimpan outbound.");
        }
    }

    return (
        <div className="p-6 max-w-lg mx-auto">
            <h1 className="text-xl font-semibold mb-4">Tambah Outbound</h1>

            <div className="space-y-3">

                <input
                    type="text"
                    name="trxOutNo"
                    placeholder="Nomor Outbound"
                    className="border p-2 w-full rounded"
                    onChange={handleHeaderChange}
                />

                <select
                    name="trxOutSupplId"
                    className="border p-2 w-full rounded"
                    onChange={handleHeaderChange}
                >
                    <option value="">Pilih Customer</option>

                    {customers.map(c => (
                        <option key={c.customerPK} value={c.customerPK}>
                            {c.customerName}
                        </option>
                    ))}
                </select>

                <select
                    name="whsId"
                    className="border p-2 w-full rounded"
                    onChange={handleHeaderChange}
                >
                    <option value="">Pilih Warehouse</option>

                    {warehouses.map(w => (
                        <option key={w.warehousePK} value={w.warehousePK}>
                            {w.warehouseName}
                        </option>
                    ))}
                </select>

                <input
                    type="date"
                    name="trxOutDate"
                    className="border p-2 w-full rounded"
                    onChange={handleHeaderChange}
                />

                <textarea
                    name="trxOutNotes"
                    placeholder="Catatan"
                    className="border p-2 w-full rounded"
                    onChange={handleHeaderChange}
                />

                <hr className="my-4" />

                <h2 className="text-lg font-semibold">Detail Barang</h2>

                <select
                    name="trxOutDProductId"
                    className="border p-2 w-full rounded"
                    onChange={handleDetailChange}
                >
                    <option value="">Pilih Produk</option>

                    {products.map(p => (
                        <option key={p.productPK} value={p.productPK}>
                            {p.productName}
                        </option>
                    ))}
                </select>

                <input
                    type="number"
                    name="trxOutDQtyDus"
                    placeholder="Qty Dus"
                    className="border p-2 w-full rounded"
                    onChange={handleDetailChange}
                />

                <input
                    type="number"
                    name="trxOutDQtyPcs"
                    placeholder="Qty Pcs"
                    className="border p-2 w-full rounded"
                    onChange={handleDetailChange}
                />

                <button
                    className="w-full bg-green-600 text-white py-2 rounded"
                    onClick={handleSubmit}
                >
                    Simpan
                </button>
            </div>
        </div>
    );
}
