import { api } from "./api";

export function getOutbound() {
    return api.get("/outbound").then(res => res.data.data);
}

export function getOutboundPage(params = {}) {
    return api.get("/outbound", { params }).then(res => res.data.data);
}

export function getOutboundById(id) {
    return api.get(`/outbound/${id}`).then(res => res.data.data);
}

export function createOutbound(payload) {
    return api.post("/outbound", payload);
}

export function cancelOutbound(id, reason) {
    return api.post(`/outbound/${id}/cancel`, { reason }).then(res => res.data);
}
