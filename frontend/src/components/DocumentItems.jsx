import { Plus, Trash2 } from "lucide-react";
import { newItem, totalPcs } from "../utils/documentItems";
import { formatNumber, formatSignedNumber } from "../utils/format";
import Button from "./Button";
import Card from "./Card";
import FormInput from "./FormInput";
import SelectInput from "./SelectInput";
import SmartSelect from "./SmartSelect";

function ReadOnlyFigure({ label, value, hint, isProblem }) {
  return (
    <div className={`item-figure ${isProblem ? "problem" : ""}`}>
      <div className="label">{label}</div>
      <div className="font-semibold tabular-nums">{value}</div>
      {hint ? <div className="text-xs">{hint}</div> : null}
    </div>
  );
}

function ItemRow({ index, item, product, products, available, config, error, canRemove, onChange, onRemove }) {
  const total = totalPcs(item, product);
  const stock = config.describeStock && item.productId && available !== undefined
    ? config.describeStock(total, available, item)
    : null;

  return (
    <div role="group" aria-label={`Barang ${index + 1}`} className={`item-row ${config.hasDirection ? "with-direction" : ""}`}>
      <div className="item-number">{index + 1}</div>
      <div className="item-product">
        <SmartSelect
          label="Produk"
          placeholder="Cari nama atau SKU"
          items={products}
          labelKey="productName"
          codeKey="sku"
          valueKey="productPK"
          value={item.productId}
          onChange={(productId) => onChange({ productId })}
          error={error}
          required
        />
      </div>
      {config.hasDirection ? (
        <SelectInput label="Jenis" value={item.direction} onChange={(event) => onChange({ direction: event.target.value })}>
          <option value="in">Tambah</option>
          <option value="out">Kurangi</option>
        </SelectInput>
      ) : null}
      <FormInput label="Dus" type="number" min="0" step="1" placeholder="0" value={item.qtyDus} onChange={(event) => onChange({ qtyDus: event.target.value })} />
      <FormInput label="Pcs" type="number" min="0" step="1" placeholder="0" value={item.qtyPcs} onChange={(event) => onChange({ qtyPcs: event.target.value })} />
      <ReadOnlyFigure
        label="Total pcs"
        value={config.hasDirection ? formatSignedNumber(total) : formatNumber(total)}
        hint={product ? `1 dus = ${formatNumber(product.pcsPerDus)} pcs` : ""}
      />
      {config.usesStock ? <ReadOnlyFigure label="Stok" value="-" {...stock} /> : null}
      <Button variant="ghost" icon={Trash2} className="item-remove" aria-label={`Hapus barang ${index + 1}`} disabled={!canRemove} onClick={onRemove} />
    </div>
  );
}

export default function DocumentItems({ config, items, onChange, products, productsById, availableOf, errors, actions }) {
  function updateItem(rowId, changes) {
    onChange(items.map((item) => (item.rowId === rowId ? { ...item, ...changes } : item)));
  }

  return (
    <Card
      title="Daftar Barang"
      subtitle={config.usesStock ? "Stok tampil setelah gudang dan produk dipilih." : "Isi jumlah dalam dus, pcs, atau keduanya."}
      padded={false}
      actions={(
        <>
          {actions}
          <Button size="sm" icon={Plus} onClick={() => onChange([...items, newItem()])}>Tambah Baris</Button>
        </>
      )}
    >
      <div className="divide-y">
        {items.map((item, index) => (
          <ItemRow
            key={item.rowId}
            index={index}
            item={item}
            product={productsById.get(item.productId)}
            products={products}
            available={availableOf(item.productId)}
            config={config}
            error={errors[item.rowId]}
            canRemove={items.length > 1}
            onChange={(changes) => updateItem(item.rowId, changes)}
            onRemove={() => onChange(items.filter((other) => other.rowId !== item.rowId))}
          />
        ))}
      </div>
    </Card>
  );
}
