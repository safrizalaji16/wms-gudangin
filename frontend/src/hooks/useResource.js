import { useCallback, useEffect, useState } from "react";
import { extractApiError } from "../utils/errors";

// Loads one piece of data. `load` must be stable (a module function or a
// useCallback result); a new `load` starts over, so data of another record is
// never shown. A falsy `load` means there is nothing to load yet.
export default function useResource(load) {
  const [state, setState] = useState({ load: null, data: null, error: "", loading: false });
  const [version, setVersion] = useState(0);

  useEffect(() => {
    if (!load) return undefined;
    let current = true;
    setState((previous) => ({
      load,
      data: previous.load === load ? previous.data : null,
      error: "",
      loading: true,
    }));
    load().then(
      (data) => current && setState({ load, data, error: "", loading: false }),
      (error) => current && setState({ load, data: null, error: extractApiError(error), loading: false })
    );
    return () => {
      current = false;
    };
  }, [load, version]);

  const reload = useCallback(() => setVersion((value) => value + 1), []);
  const isCurrent = !!load && state.load === load;

  return {
    data: isCurrent ? state.data : null,
    error: isCurrent ? state.error : "",
    loading: !!load && (!isCurrent || state.loading),
    reload,
  };
}
