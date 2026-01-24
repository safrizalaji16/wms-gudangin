// src/pages/OutboundCreate.jsx
import { useState } from "react";
import { useNavigate } from "react-router-dom";

export default function OutboundCreate() {
    const nav = useNavigate();
    const [form, setForm] = useState({
        customer: "",
        product: "",
        qtyDus: "",
        qtyPcs: ""
    });

    function handleChange(e) {
        setForm({ ...form, [e.target.name]: e.target.value });
    }

    return (
        <div className="p-6 max-w-lg mx-auto">
            <h1 className="text-xl font-semibold mb-4">Tambah Outbound</h1>

            <div className="space-y-3">
                <input name="customer" placeholder="Customer"
                    onChange={handleChange} className="border p-2 w-full rounded" />

                <input name="product" placeholder="Product"
                    onChange={handleChange} className="border p-2 w-full rounded" />

                <input name="qtyDus" placeholder="Qty Dus" type="number"
                    onChange={handleChange} className="border p-2 w-full rounded" />

                <input name="qtyPcs" placeholder="Qty Pcs" type="number"
                    onChange={handleChange} className="border p-2 w-full rounded" />

                <button
                    className="w-full bg-green-600 text-white py-2 rounded"
                    onClick={() => nav("/")}
                >
                    Simpan
                </button>
            </div>
        </div>
    );
}
