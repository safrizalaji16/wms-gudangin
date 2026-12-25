import { useMemo } from "react";
import { useSearchParams } from "react-router-dom";
import { Boxes } from "lucide-react";
import Card from "../components/Card";
import DataTable from "../components/DataTable";
import ErrorState from "../components/ErrorState";
import PageHeader from "../components/PageHeader";
import SmartSelect from "../components/SmartSelect";
import StatCard from "../components/StatCard";
import useResource from "../hooks/useResource";
import { productApi } from "../services/masterApi";
import { getProductStock } from "../services/stockApi";
import { formatDateTime, formatNumber } from "../utils/format";

const columns = [
  { key: "warehouseName", header: "Gudang" },
  { key: "qtyDus", header: "Dus", align: "right", render: (row) => formatNumber(row.qtyDus) },
  { key: "qtyPcs", header: "Pcs", align: "right", render: (row) => formatNumber(row.qtyPcs) },
  { key: "totalPcs", header: "Total Pcs", align: "right", render: (row) => formatNumber(row.totalPcs) },
  { key: "updatedAt", header: "Diperbarui", render: (row) => formatDateTime(row.updatedAt) },
];

export default function StockByProductPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const productId = searchParams.get("productId") || "";
  const products = useResource(productApi.all);
  const loadStock = useMemo(() => (productId ? () => getProductStock(productId) : null), [productId]);
  const stock = useResource(loadStock);

  const product = products.data?.find((candidate) => candidate.productPK === productId);
  const rows = stock.data || [];
  const total = rows.reduce((sum, row) => sum + row.totalPcs, 0);
  const error = products.error || stock.error;

  return (
    <div className="page-stack">
      <PageHeader title="Stok per Produk" subtitle="Pilih produk untuk melihat stoknya di setiap gudang." />

      <Card>
        <div className="max-w-xl">
          <SmartSelect
            label="Produk"
            placeholder="Cari nama atau SKU"
            items={products.data || []}
            labelKey="productName"
            codeKey="sku"
            valueKey="productPK"
            value={productId}
            onChange={(value) => setSearchParams(value ? { productId: value } : {}, { replace: true })}
          />
        </div>
      </Card>

      {product && stock.data ? (
        <StatCard
          label={`Total stok ${product.productName}`}
          value={`${formatNumber(total)} pcs`}
          helper={`SKU ${product.sku} · 1 dus = ${formatNumber(product.pcsPerDus)} pcs · stok minimum ${formatNumber(product.minStockPcs)} pcs`}
          icon={Boxes}
        />
      ) : null}

      {error ? (
        <ErrorState message={error} onRetry={products.error ? products.reload : stock.reload} />
      ) : (
        <Card>
          <DataTable
            columns={columns}
            rows={rows}
            rowKey="warehouseId"
            loading={stock.loading}
            emptyMessage={productId ? "Produk ini belum pernah masuk gudang." : "Belum ada produk yang dipilih."}
          />
        </Card>
      )}
    </div>
  );
}
