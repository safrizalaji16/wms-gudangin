import { api, getData, getPage, postData, putData } from "./api";

const masterResource = (path) => ({
  all: () => getData(path).then((rows) => rows || []),
  list: (params) => getPage(path, params),
  create: (payload) => postData(path, payload),
  update: (id, payload) => putData(`${path}/${id}`, payload),
  remove: (id) => api.delete(`${path}/${id}`),
});

export const productApi = masterResource("/products");
export const supplierApi = masterResource("/suppliers");
export const customerApi = masterResource("/customers");
export const warehouseApi = masterResource("/warehouses");
