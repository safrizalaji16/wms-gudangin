import api from "../libs/api";

export { api };

export const getData = (path, params) => api.get(path, { params }).then((response) => response.data.data);

// Master data returns its rows in `data` with a sibling `meta`. Lists in the
// interface expect the page shape that every other endpoint already returns.
export const getPage = (path, params) =>
  api.get(path, { params }).then(({ data: { data, meta } }) => {
    const items = data || [];
    const { page = 1, limit = items.length, total = items.length } = meta || {};
    return { items, page, limit, total, totalPages: limit ? Math.ceil(total / limit) : 1 };
  });

export const postData = (path, payload) => api.post(path, payload).then((response) => response.data.data);

export const putData = (path, payload) => api.put(path, payload).then((response) => response.data.data);
