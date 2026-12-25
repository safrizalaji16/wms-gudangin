import useResource from "../hooks/useResource";
import { warehouseApi } from "../services/masterApi";
import SelectInput from "./SelectInput";

export default function WarehouseFilter({ value, onChange }) {
  const warehouses = useResource(warehouseApi.all);

  return (
    <SelectInput label="Gudang" value={value} error={warehouses.error} onChange={(event) => onChange(event.target.value)}>
      <option value="">Semua gudang</option>
      {(warehouses.data || []).map((warehouse) => (
        <option key={warehouse.warehousePK} value={warehouse.warehousePK}>{warehouse.warehouseName}</option>
      ))}
    </SelectInput>
  );
}
