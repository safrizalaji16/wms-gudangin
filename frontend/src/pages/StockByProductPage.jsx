import { useEffect, useMemo, useState } from "react";
import DataTable from "../components/DataTable";
import ErrorState from "../components/ErrorState";
import SmartSelect from "../components/SmartSelect";
import PageHeader from "../components/PageHeader";
import Card from "../components/Card";
import StatCard from "../components/StatCard";
import { getProducts } from "../services/masterApi";
import { getStockByProduct } from "../services/stockApi";
import { extractApiError, formatDate } from "../utils/format";
import { Boxes } from "lucide-react";

export default function StockByProductPage() {
  const [products, setProducts] = useState([]);
  const [productId, setProductId] = useState("");
  const [rows, setRows] = useState([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    getProducts().then(setProducts).catch(() => setProducts([]));
  }, []);

  useEffect(() => {
    if (!productId) {
      setRows([]);
      return;
    }
    setLoading(true);
    setError("");
    getStockByProduct(productId)
      .then(setRows)
      .catch((err) => setError(extractApiError(err)))
      .finally(() => setLoading(false));
  }, [productId]);

  const selectedProduct = products.find((product) => product.productPK === productId);
  const totalStock = useMemo(() => rows.reduce((total, row) => total + (row.totalPcs || 0), 0), [rows]);

  const columns = [
    { key: "warehouseName", header: "Gudang", render: (row) => row.warehouseName || row.warehouseId },
    { key: "productSku", header: "SKU" },
    { key: "productName", header: "Nama Produk" },
    { key: "qtyDus", header: "Qty Dus", align: "right" },
    { key: "qtyPcs", header: "Qty Pcs", align: "right" },
    { key: "totalPcs", header: "Total PCS", align: "right" },
    { key: "updatedAt", header: "Diperbarui", render: (row) => formatDate(row.updatedAt) },
  ];

  return (
    <div className="page-stack">
      <PageHeader title="Stok per Produk" subtitle="Pilih produk untuk melihat stok di setiap gudang." />

      <Card>
        <SmartSelect
          label="Produk"
          items={products}
          labelKey="productName"
          valueKey="productPK"
          value={productId}
          onChange={setProductId}
        />
      </Card>

      {selectedProduct && (
        <StatCard
          label="Total Stok"
          value={`${totalStock.toLocaleString("id-ID")} pcs`}
          helper={`${selectedProduct.sku ? `${selectedProduct.sku} - ` : ""}${selectedProduct.productName}`}
          icon={Boxes}
        />
      )}

      <Card padded={false}>
        <div className="p-4">
          {error ? (
            <ErrorState message={error} />
          ) : (
            <DataTable columns={columns} rows={rows} rowKey="warehouseId" loading={loading} emptyMessage={productId ? "Belum ada data stok untuk produk ini." : "Pilih produk untuk melihat stok."} />
          )}
        </div>
      </Card>
    </div>
  );
}
