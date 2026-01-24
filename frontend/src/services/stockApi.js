import { api } from "./api";

export function getStock() {
    return api.get("/stock");
}
