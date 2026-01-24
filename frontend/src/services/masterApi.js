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
