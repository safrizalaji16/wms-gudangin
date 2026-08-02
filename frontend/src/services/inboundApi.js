import { api } from "./api";

export const getInbound = () =>
    api.get("/inbound").then(res => res.data.data);

export const getInboundPage = (params = {}) =>
    api.get("/inbound", { params }).then(res => res.data.data);

export const getInboundById = (id) =>
    api.get(`/inbound/${id}`).then(res => res.data.data);

export const createInbound = (payload) => {
    return api.post("/inbound", payload)
        .then(res => res.data);
}

export const cancelInbound = (id, reason) =>
    api.post(`/inbound/${id}/cancel`, { reason }).then(res => res.data);

export const addInboundDetail = (id, payload) =>
    api.post(`/inbound/${id}/details`, payload);
