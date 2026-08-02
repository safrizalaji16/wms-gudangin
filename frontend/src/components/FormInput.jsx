export default function FormInput({ label, error, helper, required, id, ...props }) {
  const inputId = id || props.name || label?.toLowerCase().replace(/\s+/g, "-");
  const errorId = error ? `${inputId}-error` : undefined;

  return (
    <label className="block" htmlFor={inputId}>
      <span className="label">{label}{required ? <span className="text-red-600"> *</span> : null}</span>
      <input
        {...props}
        id={inputId}
        required={required}
        aria-invalid={!!error}
        aria-describedby={errorId}
        className={`form-control ${error ? "error" : ""}`}
      />
      {helper ? <span className="helper">{helper}</span> : null}
      {error && <span id={errorId} className="text-xs text-red-600 mt-1 block">{error}</span>}
    </label>
  );
}
