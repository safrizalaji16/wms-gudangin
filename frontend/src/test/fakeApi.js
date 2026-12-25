import { vi } from "vitest";
import api from "../libs/api";

// Test files mock ../libs/api with vi.fn() methods; this answers their calls
// from a map of path to response data.
export function respond(responses) {
  const answer = (path) => {
    if (!(path in responses)) return Promise.reject(new Error(`Unexpected request to ${path}`));
    const response = responses[path];
    return response instanceof Error ? Promise.reject(response) : Promise.resolve({ data: { data: response }, headers: {} });
  };
  [api.get, api.post, api.put, api.delete].forEach((method) => vi.mocked(method).mockImplementation(answer));
}

export function apiError(status, message, errors) {
  return Object.assign(new Error(message), { response: { status, data: { message, errors } } });
}

export const page = (items) => ({ items, total: items.length, page: 1, limit: 10, totalPages: 1 });
