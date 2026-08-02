import { api } from "./api";

export function getStockAdjustments(params = {}) {
  return api.get("/stock-adjustments", { params }).then(res => res.data.data);
}

export function getStockAdjustment(id) {
  return api.get(`/stock-adjustments/${id}`).then(res => res.data.data);
}

export function getStockOpnames(params = {}) {
  return api.get("/stock-opnames", { params }).then(res => res.data.data);
}

export function getStockOpname(id) {
  return api.get(`/stock-opnames/${id}`).then(res => res.data.data);
}
