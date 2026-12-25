import { useEffect, useId, useMemo, useRef, useState } from "react";
import FormField from "./FormField";

const MAX_OPTIONS = 50;

const normalize = (value) => String(value || "").trim().toLowerCase();

// A searchable select. Items match on `labelKey` and on `codeKey` (a SKU, so a
// barcode scanner that types the code and presses Enter picks the product).
export default function SmartSelect({ label, items, labelKey, codeKey, valueKey, value, onChange, error, required, disabled, placeholder }) {
  const [text, setText] = useState("");
  const [open, setOpen] = useState(false);
  const [activeIndex, setActiveIndex] = useState(0);
  const listId = useId();
  const list = useRef(null);

  const selected = useMemo(() => items.find((item) => item[valueKey] === value), [items, value, valueKey]);
  const selectedLabel = selected?.[labelKey] || "";

  const matches = useMemo(() => {
    const term = open ? normalize(text) : "";
    if (!term || term === normalize(selectedLabel)) return items;
    const exactCode = items.filter((item) => normalize(item[codeKey]) === term);
    if (exactCode.length > 0) return exactCode;
    return items.filter((item) => normalize(item[labelKey]).includes(term) || normalize(item[codeKey]).includes(term));
  }, [items, text, open, selectedLabel, labelKey, codeKey]);
  const options = matches.slice(0, MAX_OPTIONS);

  useEffect(() => {
    list.current?.children[activeIndex]?.scrollIntoView?.({ block: "nearest" });
  }, [activeIndex, open]);

  function show() {
    if (open) return;
    setText(selectedLabel);
    setActiveIndex(0);
    setOpen(true);
  }

  function choose(item) {
    onChange(item[valueKey]);
    setOpen(false);
  }

  function handleType(event) {
    setText(event.target.value);
    setActiveIndex(0);
    setOpen(true);
    if (value) onChange("");
  }

  function handleKeyDown(event) {
    if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      event.preventDefault();
      if (!open) {
        show();
        return;
      }
      const step = event.key === "ArrowDown" ? 1 : -1;
      setActiveIndex((index) => Math.min(Math.max(index + step, 0), options.length - 1));
    } else if (event.key === "Enter" && open) {
      event.preventDefault();
      if (options[activeIndex]) choose(options[activeIndex]);
    } else if (event.key === "Escape" && open) {
      event.stopPropagation();
      setOpen(false);
    }
  }

  return (
    <FormField label={label} error={error} required={required}>
      {(field) => (
        <div className="relative">
          <input
            {...field}
            type="text"
            role="combobox"
            autoComplete="off"
            aria-autocomplete="list"
            aria-expanded={open}
            aria-controls={listId}
            aria-activedescendant={open && options[activeIndex] ? `${listId}-${activeIndex}` : undefined}
            disabled={disabled}
            placeholder={placeholder}
            value={open ? text : selectedLabel}
            onChange={handleType}
            onFocus={(event) => {
              show();
              event.target.select();
            }}
            onClick={show}
            onBlur={() => setOpen(false)}
            onKeyDown={handleKeyDown}
          />
          {open ? (
            // Keeping the focus in the input lets a click land before the blur closes the list.
            <div className="select-popup" onMouseDown={(event) => event.preventDefault()}>
              <ul ref={list} id={listId} role="listbox" aria-label={label}>
                {options.map((item, index) => (
                  <li
                    key={item[valueKey]}
                    id={`${listId}-${index}`}
                    role="option"
                    aria-selected={item[valueKey] === value}
                    className={`select-option ${index === activeIndex ? "active" : ""}`}
                    onMouseEnter={() => setActiveIndex(index)}
                    onClick={() => choose(item)}
                  >
                    <span className="min-w-0 truncate">{item[labelKey]}</span>
                    {item[codeKey] ? <span className="shrink-0 text-xs text-muted">{item[codeKey]}</span> : null}
                  </li>
                ))}
              </ul>
              {options.length === 0 ? <div className="px-3 py-2 text-sm text-muted">Tidak ada yang cocok.</div> : null}
              {matches.length > MAX_OPTIONS ? (
                <div className="border-t px-3 py-2 text-xs text-muted">Ketik untuk mempersempit {matches.length} pilihan.</div>
              ) : null}
            </div>
          ) : null}
        </div>
      )}
    </FormField>
  );
}
