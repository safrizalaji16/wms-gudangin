import { api } from "./api";

export const getInbound = () =>
    api.get("/inbound").then(res => res.data.data);

export const getInboundById = (id) =>
    api.get(`/inbound/${id}`);

export const createInbound = (payload) => {
    return api.post("/inbound", payload)
        .then(res => res.data);
}

export const addInboundDetail = (id, payload) =>
    api.post(`/inbound/${id}/details`, payload);
