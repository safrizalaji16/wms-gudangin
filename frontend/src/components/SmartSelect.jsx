import { useState, useRef, useEffect } from "react";

export default function SmartSelect({
    label,
    items,
    labelKey,
    valueKey,
    value,
    onChange,
    onCreate,
    placeholderLabel
}) {
    const [search, setSearch] = useState("");
    const [open, setOpen] = useState(false);
    const wrap = useRef();

    useEffect(() => {
        function outside(e) {
            if (wrap.current && !wrap.current.contains(e.target)) {
                setOpen(false);
            }
        }
        document.addEventListener("mousedown", outside);
        return () => document.removeEventListener("mousedown", outside);
    }, []);

    const safeItems = Array.isArray(items) ? items : [];

    const filtered = safeItems.filter((i) => {
        if (!i || !i[labelKey]) return false;
        return i[labelKey].toLowerCase().includes(search.toLowerCase());
    });

    return (
        <div className="relative" ref={wrap}>
            {label && <label className="label">{label}</label>}

            <input
                type="text"
                className="form-control"
                placeholder={`Cari / tambah ${placeholderLabel || label}...`}
                value={search}
                onChange={(e) => {
                    setSearch(e.target.value);
                    setOpen(true);
                }}
                onFocus={() => search && setOpen(true)}
            />

            {open && (
                <div className="absolute bg-white border rounded-lg shadow w-full max-h-56 overflow-auto z-20">

                    {filtered.map((item) => (
                        <div
                            key={item[valueKey] || Math.random()}
                            className="px-3 py-2 hover:bg-gray-100 cursor-pointer text-sm"
                            onClick={() => {
                                onChange(item[valueKey]);
                                setSearch(item[labelKey]);
                                setOpen(false);
                            }}
                        >
                            {item[labelKey]}
                        </div>
                    ))}

                    {onCreate && filtered.length === 0 && search.trim() !== "" && (
                        <div
                            className="px-3 py-2 cursor-pointer bg-blue-50 text-blue-700 hover:bg-blue-100"
                            onClick={async () => {
                                const newItem = await onCreate(search.trim());
                                onChange(newItem[valueKey]);
                                setSearch(newItem[labelKey]);
                                setOpen(false);
                            }}
                        >
                            + Tambah {label}: <b>{search}</b>
                        </div>
                    )}
                </div>
            )}
        </div>
    );
}
