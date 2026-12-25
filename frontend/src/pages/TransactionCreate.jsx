import { useCallback, useMemo, useState } from "react";
import { useBeforeUnload, useNavigate } from "react-router-dom";
import { ArrowLeft, ListPlus } from "lucide-react";
import Button from "../components/Button";
import Card from "../components/Card";
import DocumentItems from "../components/DocumentItems";
import ErrorState from "../components/ErrorState";
import FormInput from "../components/FormInput";
import PageHeader from "../components/PageHeader";
import SelectInput from "../components/SelectInput";
import TextArea from "../components/TextArea";
import useResource from "../hooks/useResource";
import { confirmAction, notifySuccess } from "../libs/alert";
import { productApi, warehouseApi } from "../services/masterApi";
import { getWarehouseStock } from "../services/stockApi";
import { newItem, totalPcs, validateItems } from "../utils/documentItems";
import { extractApiError } from "../utils/errors";
import { formatNumber, suggestDocumentNo, todayISO } from "../utils/format";

const MAX_ITEMS = 200;
const NO_ERRORS = { summary: "", items: {} };

function validateDocument(items, rules) {
  if (items.length > MAX_ITEMS) {
    return { summary: `Maksimal ${MAX_ITEMS} barang dalam satu dokumen.`, items: {} };
  }
  const itemErrors = validateItems(items, rules);
  const count = Object.keys(itemErrors).length;
  return { summary: count > 0 ? `Periksa ${count} baris barang yang belum benar.` : "", items: itemErrors };
}

export default function TransactionCreate({ config }) {
  const { api, create, name, path } = config;
  const navigate = useNavigate();
  const [form, setForm] = useState(() => ({
    number: suggestDocumentNo(create.numberPrefix),
    date: todayISO(),
    partnerId: "",
    warehouseId: "",
    note: "",
  }));
  const [items, setItems] = useState(() => [newItem()]);
  const [errors, setErrors] = useState(NO_ERRORS);
  const [submitting, setSubmitting] = useState(false);

  const products = useResource(productApi.all);
  const warehouses = useResource(warehouseApi.all);
  const partners = useResource(create.partner?.load);
  const { warehouseId } = form;
  const loadStock = useMemo(
    () => (create.usesStock && warehouseId ? () => getWarehouseStock(warehouseId) : null),
    [create.usesStock, warehouseId]
  );
  const stock = useResource(loadStock);

  const productsById = useMemo(() => new Map((products.data || []).map((product) => [product.productPK, product])), [products.data]);
  const stockByProduct = useMemo(
    () => (stock.data ? new Map(stock.data.map((row) => [row.productId, row.totalPcs])) : null),
    [stock.data]
  );
  // Undefined means the stock is unknown; the API then decides on its own.
  const availableOf = (productId) => (stockByProduct ? stockByProduct.get(productId) || 0 : undefined);

  const loadError = products.error || warehouses.error || partners.error || stock.error;
  const isDirty = items.some((item) => item.productId);
  const totalOfItems = items.reduce((total, item) => total + totalPcs(item, productsById.get(item.productId)), 0);

  useBeforeUnload(useCallback((event) => {
    if (isDirty) event.preventDefault();
  }, [isDirty]));

  const setField = (field) => (event) => setForm((current) => ({ ...current, [field]: event.target.value }));

  function changeItems(next) {
    setItems(next);
    setErrors(NO_ERRORS);
  }

  function reloadFailed() {
    [products, warehouses, partners, stock].filter((resource) => resource.error).forEach((resource) => resource.reload());
  }

  function fillFromStock() {
    const listed = new Set(items.map((item) => item.productId));
    const missing = stock.data.filter((row) => !listed.has(row.productId)).map((row) => newItem({ productId: row.productId }));
    changeItems([...items.filter((item) => item.productId), ...missing]);
  }

  async function leave() {
    const mayLeave = !isDirty || await confirmAction({
      title: "Tinggalkan halaman ini?",
      text: "Isian yang belum disimpan akan hilang.",
      confirmText: "Tinggalkan",
    });
    if (mayLeave) navigate(path);
  }

  async function handleSubmit(event) {
    event.preventDefault();
    const validation = validateDocument(items, { productsById, availableOf, validateQuantity: create.validateQuantity });
    setErrors(validation);
    if (validation.summary) return;

    const payload = create.toPayload({
      ...form,
      number: form.number.trim(),
      note: form.note.trim(),
      items: items.map((item) => ({ ...item, totalPcs: totalPcs(item, productsById.get(item.productId)) })),
    });
    setSubmitting(true);
    try {
      await api.create(payload);
      notifySuccess(`${name} ${form.number.trim()} tersimpan.`);
      navigate(path);
    } catch (error) {
      setErrors({ summary: extractApiError(error), items: {} });
      setSubmitting(false);
      stock.reload();
    }
  }

  return (
    <form className="page-stack" onSubmit={handleSubmit}>
      <PageHeader
        title={`Buat ${name}`}
        subtitle={create.subtitle}
        actions={<Button variant="outline" icon={ArrowLeft} disabled={submitting} onClick={leave}>Kembali</Button>}
      />

      {loadError ? <ErrorState title="Data pendukung gagal dimuat" message={loadError} onRetry={reloadFailed} /> : null}

      <Card title="Informasi Dokumen">
        <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
          <FormInput label="Nomor" required maxLength={create.numberMaxLength || 100} value={form.number} onChange={setField("number")} helper="Terisi otomatis dan boleh diganti." />
          {create.dated ? <FormInput label="Tanggal" type="date" required value={form.date} onChange={setField("date")} /> : null}
          {create.partner ? (
            <SelectInput label={create.partner.label} required value={form.partnerId} onChange={setField("partnerId")}>
              <option value="">Pilih {create.partner.label.toLowerCase()}</option>
              {(partners.data || []).map((partner) => (
                <option key={partner[create.partner.idKey]} value={partner[create.partner.idKey]}>{partner[create.partner.nameKey]}</option>
              ))}
            </SelectInput>
          ) : null}
          <SelectInput label={create.warehouseLabel} required value={warehouseId} onChange={setField("warehouseId")}>
            <option value="">Pilih gudang</option>
            {(warehouses.data || []).map((warehouse) => (
              <option key={warehouse.warehousePK} value={warehouse.warehousePK}>{warehouse.warehouseName}</option>
            ))}
          </SelectInput>
          <TextArea label={create.noteLabel || "Catatan"} className="md:col-span-2" maxLength={create.noteMaxLength || 500} value={form.note} onChange={setField("note")} />
        </div>
      </Card>

      <DocumentItems
        config={create}
        items={items}
        onChange={changeItems}
        products={products.data || []}
        productsById={productsById}
        availableOf={availableOf}
        errors={errors.items}
        actions={create.canFillFromStock ? (
          <Button variant="outline" size="sm" icon={ListPlus} disabled={!stock.data?.length} onClick={fillFromStock}>Isi dari Stok Gudang</Button>
        ) : null}
      />

      {errors.summary ? <ErrorState title={`${name} belum tersimpan`} message={errors.summary} /> : null}

      <div className="form-footer">
        <div className="text-sm">
          <div className="font-semibold text-gray-900">Total {formatNumber(totalOfItems)} pcs</div>
          <div className="text-muted">{items.length} baris barang</div>
        </div>
        <div className="flex justify-end gap-2">
          <Button variant="outline" disabled={submitting} onClick={leave}>Batal</Button>
          <Button type="submit" loading={submitting}>Simpan</Button>
        </div>
      </div>
    </form>
  );
}
