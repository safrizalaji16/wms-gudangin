import { getData, postData } from "./api";

const documentResource = (path) => ({
  list: (params) => getData(path, params),
  get: (id) => getData(`${path}/${id}`),
  create: (payload) => postData(path, payload),
});

const cancellableResource = (path) => ({
  ...documentResource(path),
  cancel: (id, reason) => postData(`${path}/${id}/cancel`, { reason }),
});

export const inboundApi = cancellableResource("/inbound");
export const outboundApi = cancellableResource("/outbound");

// Adjustments and opnames cannot be cancelled: a new one corrects the old one.
export const stockAdjustmentApi = documentResource("/stock-adjustments");
export const stockOpnameApi = documentResource("/stock-opnames");
