import { api } from "./api";

export function getInbound() {
    return api.get("/inbound").then(res => res.data.data);
}


export function createInbound(payload) {
    return api.post("/inbound", payload);
}
