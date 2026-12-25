import { useEffect, useId, useRef } from "react";
import { X } from "lucide-react";
import Button from "./Button";

const FOCUSABLE = 'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled])';

function keepFocusInside(event, dialog) {
  const targets = [...dialog.querySelectorAll(FOCUSABLE)];
  const first = targets[0];
  const last = targets.at(-1);
  if (event.shiftKey && document.activeElement === first) {
    event.preventDefault();
    last.focus();
  } else if (!event.shiftKey && document.activeElement === last) {
    event.preventDefault();
    first.focus();
  }
}

function Dialog({ title, onClose, children }) {
  const titleId = useId();
  const dialog = useRef(null);
  const close = useRef(onClose);
  close.current = onClose;

  useEffect(() => {
    const opener = document.activeElement;
    const { overflow } = document.body.style;
    const body = dialog.current.querySelector("[data-dialog-body]");
    (body.querySelector(FOCUSABLE) || dialog.current).focus();
    document.body.style.overflow = "hidden";

    function handleKeyDown(event) {
      if (event.key === "Escape") close.current();
      if (event.key === "Tab") keepFocusInside(event, dialog.current);
    }
    document.addEventListener("keydown", handleKeyDown);
    return () => {
      document.removeEventListener("keydown", handleKeyDown);
      document.body.style.overflow = overflow;
      opener?.focus?.();
    };
  }, []);

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/40 p-4">
      <div ref={dialog} role="dialog" aria-modal="true" aria-labelledby={titleId} tabIndex={-1} className="max-h-[90vh] w-full max-w-lg overflow-auto rounded-lg bg-white shadow-lg">
        <div className="flex items-center justify-between border-b px-4 py-3">
          <h2 id={titleId} className="font-semibold">{title}</h2>
          <Button variant="ghost" size="sm" icon={X} aria-label="Tutup dialog" onClick={onClose} />
        </div>
        <div className="p-4" data-dialog-body>{children}</div>
      </div>
    </div>
  );
}

export default function Modal({ open, ...props }) {
  return open ? <Dialog {...props} /> : null;
}
