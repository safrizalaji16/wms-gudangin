import axios from 'axios';
import { getToken, clearAuth } from './auth';

const apiBaseURL = (import.meta.env.VITE_API_URL || 'http://localhost:3000')
  .replace(/\/$/, '')
  .replace(/\/api$/, '');

const api = axios.create({
  baseURL: `${apiBaseURL}/api`,
});

api.interceptors.request.use((config) => {
  const token = getToken();
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

api.interceptors.response.use(
  (res) => res,
  (err) => {
    if (err.response?.status === 401) {
      clearAuth();
      window.location.href = '/login';
    }
    if (err.response?.status === 403) {
      alert("You don't have permission to perform this action.");
    }
    return Promise.reject(err);
  }
);

export default api;
