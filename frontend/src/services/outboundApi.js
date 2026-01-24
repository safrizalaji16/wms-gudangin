import { api } from "./api";

export function getOutbound() {
    return api.get("/outbound").then(res => res.data.data);
}

export function createOutbound(payload) {
    return api.post("/outbound", payload);
}
