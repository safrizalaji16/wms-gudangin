import { getData, getPage } from "./api";

export const getWarehouseStock = (warehouseId) => getData("/stock", { warehouseId }).then((rows) => rows || []);

export const getProductStock = (productId) => getData(`/stock/product/${productId}`).then((rows) => rows || []);

export const listStock = (params) => getPage("/stock", params);

export const listStockMutations = (params) => getData("/stock/mutations", params);
