import { getData, postData, putData } from "./api";

export const login = (credentials) => postData("/auth/login", credentials);

export const getProfile = () => getData("/auth/me");

export const changePassword = (payload) => putData("/auth/password", payload);
