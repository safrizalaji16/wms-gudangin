import { useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";
import { getSuppliers, getProducts, getWarehouses } from "../services/masterApi";
import { createInbound } from "../services/inboundApi";

export default function InboundCreate() {
    const nav = useNavigate();
    const [suppliers, setSuppliers] = useState([]);
    const [products, setProducts] = useState([]);
    const [warehouses, setWarehouses] = useState([]);

    const [form, setForm] = useState({
        supplierId: "",
        productId: "",
        warehouseId: "",
        date: "",
        qtyDus: "",
        qtyPcs: "",
        notes: ""
    });

    useEffect(() => {
        getSuppliers().then(res => setSuppliers(res.data));
        getProducts().then(res => setProducts(res.data));
        getWarehouses().then(res => setWarehouses(res.data));
    }, []);

    function handleChange(e) {
        setForm({ ...form, [e.target.name]: e.target.value });
    }

    function handleSubmit() {
        createInbound(form).then(() => nav("/"));
    }

    return (
        <div className="p-6 max-w-lg mx-auto">
            <h1 className="text-xl font-semibold mb-4">Tambah Inbound</h1>

            <div className="space-y-3">

                <select name="supplierId" onChange={handleChange} className="border p-2 w-full rounded">
                    <option value="">Pilih Supplier</option>
                    {suppliers.map(s => (
                        <option key={s.id} value={s.id}>{s.name}</option>
                    ))}
                </select>

                <select name="productId" onChange={handleChange} className="border p-2 w-full rounded">
                    <option value="">Pilih Product</option>
                    {products.map(p => (
                        <option key={p.id} value={p.id}>{p.name}</option>
                    ))}
                </select>

                <select name="warehouseId" onChange={handleChange} className="border p-2 w-full rounded">
                    <option value="">Pilih Warehouse</option>
                    {warehouses.map(w => (
                        <option key={w.id} value={w.id}>{w.name}</option>
                    ))}
                </select>

                <input type="date" name="date" onChange={handleChange} className="border p-2 w-full rounded" />

                <input type="number" name="qtyDus" placeholder="Qty Dus" onChange={handleChange} className="border p-2 w-full rounded" />

                <input type="number" name="qtyPcs" placeholder="Qty Pcs" onChange={handleChange} className="border p-2 w-full rounded" />

                <textarea name="notes" placeholder="Catatan" onChange={handleChange} className="border p-2 w-full rounded"></textarea>

                <button className="w-full bg-blue-600 text-white py-2 rounded" onClick={handleSubmit}>
                    Simpan
                </button>
            </div>
        </div>
    );
}
