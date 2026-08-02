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
import { getCustomers, getProducts, getWarehouses } from "../services/masterApi";
import { createOutbound } from "../services/outboundApi";
import { getStock } from "../services/stockApi";
import { ArrowLeft, Plus, Trash2 } from "lucide-react";

const emptyDetail = () => ({
  trxOutDProductId: "",
  trxOutDQtyDus: 0,
  trxOutDQtyPcs: 0,
});

export default function OutboundCreate() {
  const nav = useNavigate();
  const [customers, setCustomers] = useState([]);
  const [products, setProducts] = useState([]);
  const [warehouses, setWarehouses] = useState([]);
  const [warehouseStock, setWarehouseStock] = useState([]);
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [form, setForm] = useState({
    trxOutNo: "",
    trxOutSupplId: "",
    whsId: "",
    trxOutDate: "",
    trxOutNotes: "",
  });
  const [details, setDetails] = useState([emptyDetail()]);

  useEffect(() => {
    getCustomers().then(setCustomers).catch(() => setCustomers([]));
    getProducts().then(setProducts).catch(() => setProducts([]));
    getWarehouses().then(setWarehouses).catch(() => setWarehouses([]));
  }, []);

  useEffect(() => {
    if (!form.whsId) {
      setWarehouseStock([]);
      return;
    }
    getStock(form.whsId).then(setWarehouseStock).catch(() => setWarehouseStock([]));
  }, [form.whsId]);

  const productsByID = useMemo(() => {
    const map = new Map();
    products.forEach((product) => map.set(product.productPK, product));
    return map;
  }, [products]);

  const stockByProductID = useMemo(() => {
    const map = new Map();
    warehouseStock.forEach((stock) => map.set(stock.productId, stock.totalPcs || 0));
    return map;
  }, [warehouseStock]);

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
    const product = productsByID.get(row.trxOutDProductId);
    const pcsPerDus = product?.pcsPerDus || 1;
    return Number(row.trxOutDQtyDus || 0) * pcsPerDus + Number(row.trxOutDQtyPcs || 0);
  }

  const transactionTotalPCS = details.reduce((total, row) => total + rowTotalPCS(row), 0);

  function validate() {
    if (!form.whsId) return "Gudang wajib dipilih sebelum mengecek stok.";
    const usedProducts = new Set();
    for (const row of details) {
      if (!row.trxOutDProductId) return "Setiap baris item harus memilih produk.";
      if (usedProducts.has(row.trxOutDProductId)) return "Produk duplikat tidak boleh ada dalam satu transaksi barang keluar. Duplicate products are not allowed.";
      usedProducts.add(row.trxOutDProductId);
      const requested = rowTotalPCS(row);
      if (requested <= 0) return "Setiap baris item harus memiliki qty lebih dari nol. Quantity must be greater than zero.";
      const available = stockByProductID.get(row.trxOutDProductId) || 0;
      if (requested > available) return `Qty melebihi stok tersedia untuk produk ${row.trxOutDProductId}. Requested quantity exceeds available stock.`;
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
        trxOutDProductId: row.trxOutDProductId,
        trxOutDQtyDus: Number(row.trxOutDQtyDus || 0),
        trxOutDQtyPcs: Number(row.trxOutDQtyPcs || 0),
      })),
    };

    try {
      setError("");
      setSubmitting(true);
      await createOutbound(payload);
      await alertSuccess("Transaksi barang keluar berhasil dibuat.");
      nav("/outbound");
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
        title="Buat Barang Keluar"
        subtitle="Tambahkan satu atau lebih item produk ke transaksi pengeluaran."
        actions={<Button type="button" variant="outline" icon={ArrowLeft} disabled={submitting} onClick={() => nav("/outbound")}>Kembali</Button>}
      />

      {error && <div className="bg-red-50 border border-red-200 text-red-700 rounded p-3 text-sm">{error}</div>}

      <Card>
        <div className="mb-4">
          <h2 className="font-semibold text-gray-900">Informasi Transaksi</h2>
          <p className="text-sm text-muted">Nomor, tanggal, pelanggan, dan gudang sumber.</p>
        </div>
        <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
        <FormInput label="No Barang Keluar" aria-label="Outbound No" required value={form.trxOutNo} onChange={(event) => updateForm("trxOutNo", event.target.value)} />
        <FormInput label="Tanggal" aria-label="Date" type="date" required value={form.trxOutDate} onChange={(event) => updateForm("trxOutDate", event.target.value)} />
        <SelectInput label="Pelanggan" aria-label="Customer" required value={form.trxOutSupplId} onChange={(event) => updateForm("trxOutSupplId", event.target.value)}>
          <option value="">Pilih pelanggan</option>
          {customers.map((customer) => <option key={customer.customerPK} value={customer.customerPK}>{customer.customerName}</option>)}
        </SelectInput>
        <SelectInput label="Gudang" aria-label="Warehouse" required value={form.whsId} onChange={(event) => updateForm("whsId", event.target.value)}>
          <option value="">Pilih gudang</option>
          {warehouses.map((warehouse) => <option key={warehouse.warehousePK} value={warehouse.warehousePK}>{warehouse.warehouseName}</option>)}
        </SelectInput>
        <label className="block md:col-span-2">
          <span className="label">Catatan</span>
          <textarea className="form-control min-h-24" value={form.trxOutNotes} onChange={(event) => updateForm("trxOutNotes", event.target.value)} />
        </label>
        </div>
      </Card>

      <Card padded={false}>
        <div className="flex items-center justify-between border-b px-4 py-3">
          <div>
            <h2 className="font-semibold">Product Details</h2>
            <p className="text-sm text-muted">Stok tersedia ditampilkan setelah gudang dan produk dipilih.</p>
          </div>
          <Button type="button" size="sm" icon={Plus} onClick={addRow}>Add Row</Button>
        </div>
        <div className="divide-y">
          {details.map((row, index) => {
            const product = productsByID.get(row.trxOutDProductId);
            const totalPCS = rowTotalPCS(row);
            const available = stockByProductID.get(row.trxOutDProductId) || 0;
            return (
              <div key={index} className="grid grid-cols-1 gap-3 p-4 items-end md:grid-cols-[48px_2fr_1fr_1fr_1fr_1fr_auto]">
                <div className="text-sm font-semibold text-muted">#{index + 1}</div>
                <div className="md:col-span-2">
                  <SmartSelect
                    label="Produk"
                    placeholderLabel="Product"
                    items={products}
                    labelKey="productName"
                    valueKey="productPK"
                    value={row.trxOutDProductId}
                    onChange={(value) => updateDetail(index, "trxOutDProductId", value)}
                  />
                </div>
                <FormInput label="Qty Dus" type="number" min="0" value={row.trxOutDQtyDus} onChange={(event) => updateDetail(index, "trxOutDQtyDus", Number(event.target.value))} />
                <FormInput label="Qty Pcs" type="number" min="0" value={row.trxOutDQtyPcs} onChange={(event) => updateDetail(index, "trxOutDQtyPcs", Number(event.target.value))} />
                <div className="text-sm">
                  <div className="text-gray-500">Total PCS</div>
                  <div className="font-medium">{totalPCS}</div>
                  <div className="text-gray-500 mt-2">Pcs/Dus</div>
                  <div className="font-medium">{product?.pcsPerDus || "-"}</div>
                </div>
                <div className={`rounded border p-2 text-sm ${totalPCS > available ? "border-red-200 bg-red-50 text-red-700" : "border-gray-100 bg-gray-50"}`}>
                  <div className="text-gray-500">Available PCS</div>
                  <div className="font-medium">{row.trxOutDProductId ? available : "-"}</div>
                  {row.trxOutDProductId && totalPCS > available ? <div className="mt-1 text-xs font-semibold">Stok tidak cukup</div> : null}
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
          <Button type="button" variant="outline" disabled={submitting} onClick={() => nav("/outbound")}>Cancel</Button>
          <Button type="submit" loading={submitting}>
            Save Outbound
          </Button>
        </div>
      </div>
    </form>
  );
}
