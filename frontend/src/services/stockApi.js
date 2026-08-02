import { api } from "./api";

export function getStock(warehouseId = "") {
    if (warehouseId) {
        return api.get("/stock", { params: { warehouseId } })
            .then(res => res.data.data || []);
    }
    return api.get("/stock")
        .then(res => res.data.data || []);
}

export function getStockMutations(params = {}) {
    return api.get("/stock/mutations", { params })
        .then(res => res.data.data || { items: [], total: 0, page: 1, limit: 10, totalPages: 0 });
}

export function getStockByProduct(productId) {
    return api.get(`/stock/product/${productId}`)
        .then(res => res.data.data || []);
}
