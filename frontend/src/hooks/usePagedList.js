import { useCallback, useEffect, useMemo, useState } from "react";
import { useSearchParams } from "react-router-dom";
import { extractApiError } from "../utils/errors";

const DEFAULT_LIMIT = 10;
const NO_FILTERS = [];

function readQuery(searchParams, filterNames) {
  const read = (name) => searchParams.get(name) || "";
  return {
    page: Math.max(Number.parseInt(read("page"), 10) || 1, 1),
    limit: Math.max(Number.parseInt(read("limit"), 10) || DEFAULT_LIMIT, 1),
    sortBy: read("sortBy"),
    sortDir: read("sortDir") === "desc" ? "desc" : "asc",
    filters: Object.fromEntries(filterNames.map((name) => [name, read(name)])),
  };
}

function toRequest({ page, limit, sortBy, sortDir, filters }) {
  const params = { page, limit, ...filters };
  if (sortBy) Object.assign(params, { sortBy, sortDir });
  return Object.fromEntries(Object.entries(params).filter(([, value]) => value !== ""));
}

// Loads one page of a list. Page, sort order and filters live in the address
// bar, so they survive a visit to a detail page, a refresh, or a shared link.
// `list` and `filterNames` must be stable.
export default function usePagedList(list, filterNames = NO_FILTERS) {
  const [searchParams, setSearchParams] = useSearchParams();
  const search = searchParams.toString();
  const query = useMemo(() => readQuery(new URLSearchParams(search), filterNames), [search, filterNames]);

  const [state, setState] = useState({ items: [], total: 0, totalPages: 1, loading: true, error: "" });
  const [version, setVersion] = useState(0);

  const update = useCallback((changes) => {
    setSearchParams((current) => {
      const next = new URLSearchParams(current);
      Object.entries(changes).forEach(([name, value]) => (value ? next.set(name, String(value)) : next.delete(name)));
      return next;
    }, { replace: true });
  }, [setSearchParams]);

  useEffect(() => {
    let current = true;
    setState((previous) => ({ ...previous, loading: true, error: "" }));
    list(toRequest(query)).then(
      (result) => {
        if (!current) return;
        const totalPages = Math.max(result.totalPages || 0, 1);
        if (query.page > totalPages) {
          update({ page: totalPages });
          return;
        }
        setState({ items: result.items || [], total: result.total || 0, totalPages, loading: false, error: "" });
      },
      (error) => current && setState((previous) => ({ ...previous, loading: false, error: extractApiError(error) }))
    );
    return () => {
      current = false;
    };
  }, [list, query, version, update]);

  const reload = useCallback(() => setVersion((value) => value + 1), []);

  function toggleSort(key) {
    if (query.sortBy !== key) update({ sortBy: key, sortDir: "", page: "" });
    else if (query.sortDir === "asc") update({ sortDir: "desc", page: "" });
    else update({ sortBy: "", sortDir: "", page: "" });
  }

  return {
    ...state,
    ...query,
    hasFilters: Object.values(query.filters).some(Boolean),
    setFilter: (name, value) => update({ [name]: value, page: "" }),
    resetFilters: () => update({ ...Object.fromEntries(filterNames.map((name) => [name, ""])), page: "" }),
    setPage: (page) => update({ page: page > 1 ? page : "" }),
    setLimit: (limit) => update({ limit: limit === DEFAULT_LIMIT ? "" : limit, page: "" }),
    toggleSort,
    reload,
  };
}
