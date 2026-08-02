// Re-export the authenticated api client so all service modules get
// the Authorization header and 401/403 interceptors automatically.
import apiClient from '../libs/api';

export const api = apiClient;
