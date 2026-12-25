import { useId } from "react";

// The label, hint and error around one control. `children` receives the
// attributes that connect the control to them.
export default function FormField({ label, error, helper, required, className = "", children }) {
  const id = useId();
  const messageId = `${id}-message`;

  return (
    <div className={className}>
      <label className="label" htmlFor={id}>
        {label}
        {required ? <span className="text-red-600" aria-hidden="true"> *</span> : null}
      </label>
      {children({
        id,
        required,
        "aria-invalid": !!error,
        "aria-describedby": error || helper ? messageId : undefined,
        className: `form-control ${error ? "error" : ""}`,
      })}
      {error || helper ? (
        <span id={messageId} className={error ? "field-error" : "helper"}>{error || helper}</span>
      ) : null}
    </div>
  );
}
