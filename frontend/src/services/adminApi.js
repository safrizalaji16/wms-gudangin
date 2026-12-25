import { getData, postData, putData } from "./api";

export const listUsers = (params) => getData("/users", params);

export const createUser = (payload) => postData("/users", payload);

export const updateUser = (id, payload) => putData(`/users/${id}`, payload);

export const resetUserPassword = (id, password) => putData(`/users/${id}/password`, { password });

export const listAuditLogs = (params) => getData("/audit-logs", params);
