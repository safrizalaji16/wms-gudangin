import { api } from "./api";

function listResource(path, params = {}) {
    return api.get(path, { params }).then(res => ({
        data: res.data.data || [],
        meta: res.data.meta || null,
    }));
}

function getResource(path, id) {
    return api.get(`${path}/${id}`).then(res => res.data.data);
}

function createResource(path, payload) {
    return api.post(path, payload).then(res => res.data.data);
}

function updateResource(path, id, payload) {
    return api.put(`${path}/${id}`, payload).then(res => res.data);
}

function deleteResource(path, id) {
    return api.delete(`${path}/${id}`).then(res => res.data);
}

export function listProducts(params = {}) {
    return listResource("/products", params);
}

export function listSuppliers(params = {}) {
    return listResource("/suppliers", params);
}

export function listWarehouses(params = {}) {
    return listResource("/warehouses", params);
}

export function listCustomers(params = {}) {
    return listResource("/customers", params);
}

export function getProducts(params = {}) {
    return listProducts(params).then(res => res.data);
}

export function getSuppliers(params = {}) {
    return listSuppliers(params).then(res => res.data);
}

export function getWarehouses(params = {}) {
    return listWarehouses(params).then(res => res.data);
}

export function getCustomers(params = {}) {
    return listCustomers(params).then(res => res.data);
}

export function getProduct(id) {
    return getResource("/products", id);
}

export function getSupplier(id) {
    return getResource("/suppliers", id);
}

export function getCustomer(id) {
    return getResource("/customers", id);
}

export function getWarehouse(id) {
    return getResource("/warehouses", id);
}

export function createProduct(name) {
    const payload = typeof name === "string" ? { productName: name } : name;
    return createResource("/products", payload);
}

export function createSupplier(name) {
    const payload = typeof name === "string" ? { supplierName: name } : name;
    return createResource("/suppliers", payload);
}

export function createWarehouse(name) {
    const payload = typeof name === "string" ? { warehouseName: name } : name;
    return createResource("/warehouses", payload);
}

export function createCustomer(name) {
    const payload = typeof name === "string" ? { customerName: name } : name;
    return createResource("/customers", payload);
}

export const updateProduct = (id, payload) => updateResource("/products", id, payload);
export const updateSupplier = (id, payload) => updateResource("/suppliers", id, payload);
export const updateCustomer = (id, payload) => updateResource("/customers", id, payload);
export const updateWarehouse = (id, payload) => updateResource("/warehouses", id, payload);

export const deleteProduct = (id) => deleteResource("/products", id);
export const deleteSupplier = (id) => deleteResource("/suppliers", id);
export const deleteCustomer = (id) => deleteResource("/customers", id);
export const deleteWarehouse = (id) => deleteResource("/warehouses", id);
