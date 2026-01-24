import { api } from "./api";

export const getSuppliers = () => api.get("/suppliers");
export const getProducts  = () => api.get("/products");
export const getWarehouses = () => api.get("/warehouses");
export const getCustomers = () => api.get("/customers");
