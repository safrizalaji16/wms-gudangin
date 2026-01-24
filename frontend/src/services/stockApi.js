import { api } from "./api";

export function getStock(warehouseId = "") {
    if (warehouseId) {
        return api.get(`/stock?warehouseId=${warehouseId}`)
            .then(res => res.data.data || []);
    }
    return api.get("/stock")
        .then(res => res.data.data || []);
}
