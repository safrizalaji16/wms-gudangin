import { useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";

import { getSuppliers, getProducts, getWarehouses } from "../services/masterApi";
import { createInbound } from "../services/inboundApi";

export default function InboundCreate() {
    const nav = useNavigate();

    const [suppliers, setSuppliers] = useState([]);
    const [products, setProducts] = useState([]);
    const [warehouses, setWarehouses] = useState([]);

    // HEADER
    const [form, setForm] = useState({
        trxInNo: "",
        trxInSupplId: "",
        whsId: "",
        trxInDate: "",
        trxInNotes: ""
    });

    // DETAIL
    const [detail, setDetail] = useState({
        trxInDProductId: "",
        trxInDQtyDus: "",
        trxInDQtyPcs: ""
    });

    useEffect(() => {
        getSuppliers().then(setSuppliers);
        getProducts().then(setProducts);
        getWarehouses().then(setWarehouses);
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
                    trxInDProductId: detail.trxInDProductId,
                    trxInDQtyDus: Number(detail.trxInDQtyDus),
                    trxInDQtyPcs: Number(detail.trxInDQtyPcs)
                }
            ]
        };

        try {
            await createInbound(payload);
            alert("Inbound berhasil dibuat!");
            nav("/inbound");
        } catch (err) {
            console.error(err);
            alert("Gagal menyimpan inbound");
        }
    }

    return (
        <div className="p-6 max-w-lg mx-auto">
            <h1 className="text-xl font-semibold mb-4">Tambah Inbound</h1>

            <div className="space-y-3">

                <input
                    type="text"
                    name="trxInNo"
                    placeholder="Nomor Inbound"
                    className="border p-2 w-full rounded"
                    onChange={handleHeaderChange}
                />

                <select
                    name="trxInSupplId"
                    className="border p-2 w-full rounded"
                    onChange={handleHeaderChange}
                >
                    <option value="">Pilih Supplier</option>

                    {suppliers.map(s => (
                        <option key={s.supplierPK} value={s.supplierPK}>
                            {s.supplierName}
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
                    name="trxInDate"
                    className="border p-2 w-full rounded"
                    onChange={handleHeaderChange}
                />

                <textarea
                    name="trxInNotes"
                    placeholder="Catatan"
                    className="border p-2 w-full rounded"
                    onChange={handleHeaderChange}
                />

                <hr className="my-4" />

                <h2 className="text-lg font-semibold">Detail Barang</h2>

                <select
                    name="trxInDProductId"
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
                    name="trxInDQtyDus"
                    placeholder="Qty Dus"
                    className="border p-2 w-full rounded"
                    onChange={handleDetailChange}
                />

                <input
                    type="number"
                    name="trxInDQtyPcs"
                    placeholder="Qty Pcs"
                    className="border p-2 w-full rounded"
                    onChange={handleDetailChange}
                />

                <button
                    className="w-full bg-blue-600 text-white py-2 rounded"
                    onClick={handleSubmit}
                >
                    Simpan
                </button>
            </div>
        </div>
    );
}
