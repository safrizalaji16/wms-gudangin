import { useEffect, useRef, useState } from "react";
import { Search } from "lucide-react";
import FormField from "./FormField";

const TYPING_PAUSE_MS = 300;

// Calls onChange once the user pauses typing, so not every key is a request.
export default function SearchInput({ label = "Cari", value, onChange, placeholder }) {
  const [text, setText] = useState(value);
  const timer = useRef(0);

  useEffect(() => {
    setText(value);
    return () => clearTimeout(timer.current);
  }, [value]);

  function handleChange(event) {
    const next = event.target.value;
    setText(next);
    clearTimeout(timer.current);
    timer.current = setTimeout(() => onChange(next.trim()), TYPING_PAUSE_MS);
  }

  return (
    <FormField label={label}>
      {(field) => (
        <div className="relative">
          <Search size={16} className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-gray-400" aria-hidden="true" />
          <input {...field} type="search" className="form-control pl-9" value={text} onChange={handleChange} placeholder={placeholder} />
        </div>
      )}
    </FormField>
  );
}
