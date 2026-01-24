import { useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";

import {
    getSuppliers,
    getProducts,
    getWarehouses,
    createSupplier,
    createProduct,
    createWarehouse
} from "../services/masterApi";

import { createInbound } from "../services/inboundApi";

import SmartSelect from "../components/SmartSelect";

export default function InboundCreate() {
    const nav = useNavigate();

    const [suppliers, setSuppliers] = useState([]);
    const [products, setProducts] = useState([]);
    const [warehouses, setWarehouses] = useState([]);

    const [form, setForm] = useState({
        trxInNo: "",
        trxInSupplId: "",
        whsId: "",
        trxInDate: "",
        trxInNotes: ""
    });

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

                <SmartSelect
                    label="Supplier"
                    items={suppliers}
                    labelKey="supplierName"
                    valueKey="supplierPK"
                    value={form.trxInSupplId}
                    onChange={(v) =>
                        setForm({ ...form, trxInSupplId: v })
                    }
                    onCreate={async (name) => {
                        const created = await createSupplier(name);
                        setSuppliers((prev) => [...prev, created]);
                        return created;
                    }}
                />

                <SmartSelect
                    label="Warehouse"
                    items={warehouses}
                    labelKey="warehouseName"
                    valueKey="warehousePK"
                    value={form.whsId}
                    onChange={(v) =>
                        setForm({ ...form, whsId: v })
                    }
                    onCreate={async (name) => {
                        const created = await createWarehouse(name);
                        setWarehouses((prev) => [...prev, created]);
                        return created;
                    }}
                />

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

                <SmartSelect
                    label="Produk"
                    items={products}
                    labelKey="productName"
                    valueKey="productPK"
                    value={detail.trxInDProductId}
                    onChange={(v) =>
                        setDetail({ ...detail, trxInDProductId: v })
                    }
                    onCreate={async (name) => {
                        const created = await createProduct(name);
                        setProducts((prev) => [...prev, created]);
                        return created;
                    }}
                />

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
