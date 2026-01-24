import { api } from "./api";

export function getProducts() {
    return api.get("/products").then(res => res.data.data);
}

export function getSuppliers() {
    return api.get("/suppliers").then(res => res.data.data);
}

export function getWarehouses() {
    return api.get("/warehouses").then(res => res.data.data);
}

export function getCustomers() {
    return api.get("/customers").then(res => res.data.data);
}

export function createProduct(name) {
    return api.post("/products", { ProductName: name })
        .then(res => ({
            productName: res.data.data.productName,
            productPK: res.data.data.productPK
        }))
}

export function createSupplier(name) {
    return api.post("/suppliers", { SupplierName: name })
        .then(res => ({
            supplierName: res.data.data.supplierName,
            supplierPK: res.data.data.supplierPK
        }))
}

export function createWarehouse(name) {
    return api.post("/warehouses", { WarehouseName: name })
        .then(res => ({
            warehouseName: res.data.data.warehouseName,
            warehousePK: res.data.data.warehousePK
        }))
}

export function createCustomer(name) {
    return api.post("/customers", { CustomerName: name })
        .then(res => ({
            customerName: res.data.data.customerName,
            customerPK: res.data.data.customerPK
        }))
}