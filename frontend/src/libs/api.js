import axios from "axios";
import { clearAuth, getToken } from "./auth";

const LOGIN_PATH = "/auth/login";

// Without VITE_API_URL the API is expected on the same origin: nginx proxies
// /api in Docker and Vite does so in development.
const apiBaseURL = (import.meta.env.VITE_API_URL || "")
  .replace(/\/$/, "")
  .replace(/\/api$/, "");

export const apiURL = (path) => `${apiBaseURL}/api${path}`;

const api = axios.create({ baseURL: apiURL(""), timeout: 30000 });

api.interceptors.request.use((config) => {
  const token = getToken();
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

api.interceptors.response.use(
  (response) => response,
  (error) => {
    // A rejected login is an answer for the login form, not an expired session.
    if (error.response?.status === 401 && error.config?.url !== LOGIN_PATH) {
      clearAuth();
      window.location.assign("/login?expired=1");
    }
    return Promise.reject(error);
  }
);

export default api;
