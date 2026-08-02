import { useEffect, useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";
import FormInput from "../components/FormInput";
import SelectInput from "../components/SelectInput";
import SmartSelect from "../components/SmartSelect";
import PageHeader from "../components/PageHeader";
import Card from "../components/Card";
import Button from "../components/Button";
import { alertError, alertSuccess } from "../libs/alert";
import { extractApiError } from "../utils/format";
import { createInbound } from "../services/inboundApi";
import { getProducts, getSuppliers, getWarehouses } from "../services/masterApi";
import { ArrowLeft, Plus, Trash2 } from "lucide-react";

const emptyDetail = () => ({
  trxInDProductId: "",
  trxInDQtyDus: 0,
  trxInDQtyPcs: 0,
});

export default function InboundCreate() {
  const nav = useNavigate();
  const [suppliers, setSuppliers] = useState([]);
  const [products, setProducts] = useState([]);
  const [warehouses, setWarehouses] = useState([]);
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [form, setForm] = useState({
    trxInNo: "",
    trxInSupplId: "",
    whsId: "",
    trxInDate: "",
    trxInNotes: "",
  });
  const [details, setDetails] = useState([emptyDetail()]);

  useEffect(() => {
    getSuppliers().then(setSuppliers).catch(() => setSuppliers([]));
    getProducts().then(setProducts).catch(() => setProducts([]));
    getWarehouses().then(setWarehouses).catch(() => setWarehouses([]));
  }, []);

  const productsByID = useMemo(() => {
    const map = new Map();
    products.forEach((product) => map.set(product.productPK, product));
    return map;
  }, [products]);

  function updateForm(name, value) {
    setForm((current) => ({ ...current, [name]: value }));
  }

  function updateDetail(index, name, value) {
    setDetails((current) => current.map((row, rowIndex) => (
      rowIndex === index ? { ...row, [name]: value } : row
    )));
  }

  function addRow() {
    setDetails((current) => [...current, emptyDetail()]);
  }

  function removeRow(index) {
    setDetails((current) => current.length === 1 ? current : current.filter((_, rowIndex) => rowIndex !== index));
  }

  function rowTotalPCS(row) {
    const product = productsByID.get(row.trxInDProductId);
    const pcsPerDus = product?.pcsPerDus || 1;
    return Number(row.trxInDQtyDus || 0) * pcsPerDus + Number(row.trxInDQtyPcs || 0);
  }

  const transactionTotalPCS = details.reduce((total, row) => total + rowTotalPCS(row), 0);

  function validate() {
    const usedProducts = new Set();
    for (const row of details) {
      if (!row.trxInDProductId) return "Setiap baris item harus memilih produk.";
      if (usedProducts.has(row.trxInDProductId)) return "Produk duplikat tidak boleh ada dalam satu transaksi barang masuk. Duplicate products are not allowed.";
      usedProducts.add(row.trxInDProductId);
      if (rowTotalPCS(row) <= 0) return "Setiap baris item harus memiliki qty lebih dari nol. Quantity must be greater than zero.";
    }
    return "";
  }

  async function handleSubmit(event) {
    event.preventDefault();
    const validationError = validate();
    if (validationError) {
      setError(validationError);
      return;
    }

    const payload = {
      ...form,
      details: details.map((row) => ({
        trxInDProductId: row.trxInDProductId,
        trxInDQtyDus: Number(row.trxInDQtyDus || 0),
        trxInDQtyPcs: Number(row.trxInDQtyPcs || 0),
      })),
    };

    try {
      setError("");
      setSubmitting(true);
      await createInbound(payload);
      await alertSuccess("Transaksi barang masuk berhasil dibuat.");
      nav("/inbound");
    } catch (err) {
      const message = extractApiError(err);
      setError(message);
      await alertError(message);
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <form className="page-stack" onSubmit={handleSubmit}>
      <PageHeader
        title="Buat Barang Masuk"
        subtitle="Tambahkan satu atau lebih item produk ke transaksi penerimaan."
        actions={<Button type="button" variant="outline" icon={ArrowLeft} disabled={submitting} onClick={() => nav("/inbound")}>Kembali</Button>}
      />

      {error && <div className="bg-red-50 border border-red-200 text-red-700 rounded p-3 text-sm">{error}</div>}

      <Card>
        <div className="mb-4">
          <h2 className="font-semibold text-gray-900">Informasi Transaksi</h2>
          <p className="text-sm text-muted">Nomor, tanggal, pemasok, dan gudang tujuan.</p>
        </div>
        <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
        <FormInput label="No Barang Masuk" aria-label="Inbound No" required value={form.trxInNo} onChange={(event) => updateForm("trxInNo", event.target.value)} />
        <FormInput label="Tanggal" aria-label="Date" type="date" required value={form.trxInDate} onChange={(event) => updateForm("trxInDate", event.target.value)} />
        <SelectInput label="Pemasok" aria-label="Supplier" required value={form.trxInSupplId} onChange={(event) => updateForm("trxInSupplId", event.target.value)}>
          <option value="">Pilih pemasok</option>
          {suppliers.map((supplier) => <option key={supplier.supplierPK} value={supplier.supplierPK}>{supplier.supplierName}</option>)}
        </SelectInput>
        <SelectInput label="Gudang" aria-label="Warehouse" required value={form.whsId} onChange={(event) => updateForm("whsId", event.target.value)}>
          <option value="">Pilih gudang</option>
          {warehouses.map((warehouse) => <option key={warehouse.warehousePK} value={warehouse.warehousePK}>{warehouse.warehouseName}</option>)}
        </SelectInput>
        <label className="block md:col-span-2">
          <span className="label">Catatan</span>
          <textarea className="form-control min-h-24" value={form.trxInNotes} onChange={(event) => updateForm("trxInNotes", event.target.value)} />
        </label>
        </div>
      </Card>

      <Card padded={false}>
        <div className="flex items-center justify-between border-b px-4 py-3">
          <div>
            <h2 className="font-semibold">Product Details</h2>
            <p className="text-sm text-muted">Detail produk, dus, pcs, dan total pcs.</p>
          </div>
          <Button type="button" size="sm" icon={Plus} onClick={addRow}>Add Row</Button>
        </div>
        <div className="divide-y">
          {details.map((row, index) => {
            const product = productsByID.get(row.trxInDProductId);
            return (
              <div key={index} className="grid grid-cols-1 gap-3 p-4 items-end md:grid-cols-[48px_2fr_1fr_1fr_1fr_auto]">
                <div className="text-sm font-semibold text-muted">#{index + 1}</div>
                <div className="md:col-span-2">
                  <SmartSelect
                    label="Produk"
                    placeholderLabel="Product"
                    items={products}
                    labelKey="productName"
                    valueKey="productPK"
                    value={row.trxInDProductId}
                    onChange={(value) => updateDetail(index, "trxInDProductId", value)}
                  />
                </div>
                <FormInput label="Qty Dus" type="number" min="0" value={row.trxInDQtyDus} onChange={(event) => updateDetail(index, "trxInDQtyDus", Number(event.target.value))} />
                <FormInput label="Qty Pcs" type="number" min="0" value={row.trxInDQtyPcs} onChange={(event) => updateDetail(index, "trxInDQtyPcs", Number(event.target.value))} />
                <div className="text-sm">
                  <div className="text-gray-500">Pcs/Dus</div>
                  <div className="font-medium">{product?.pcsPerDus || "-"}</div>
                  <div className="text-gray-500 mt-2">Total PCS</div>
                  <div className="font-medium">{rowTotalPCS(row)}</div>
                </div>
                <Button type="button" variant="outline" size="sm" icon={Trash2} disabled={details.length === 1} onClick={() => removeRow(index)}>
                  Remove
                </Button>
              </div>
            );
          })}
        </div>
      </Card>

      <div className="sticky bottom-0 z-20 flex flex-col gap-3 rounded-lg border bg-white/95 p-4 shadow-md backdrop-blur sm:flex-row sm:items-center sm:justify-between">
        <div className="text-sm">
          <div className="font-semibold text-gray-900">Total transaksi: {transactionTotalPCS.toLocaleString("id-ID")} pcs</div>
          <div className="text-muted">{details.length} baris item</div>
        </div>
        <div className="flex justify-end gap-2">
          <Button type="button" variant="outline" disabled={submitting} onClick={() => nav("/inbound")}>Cancel</Button>
          <Button type="submit" loading={submitting}>
            Save Inbound
          </Button>
        </div>
      </div>
    </form>
  );
}
