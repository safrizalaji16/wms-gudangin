import { useState } from "react";
import { extractApiError, fieldErrors } from "../utils/errors";
import Button from "./Button";
import ErrorState from "./ErrorState";
import FormInput from "./FormInput";
import SelectInput from "./SelectInput";

const initialValue = (field, record) => record?.[field.name] ?? field.initial ?? "";

function toPayload(fields, values) {
  return Object.fromEntries(fields.map(({ name, type }) => {
    if (type === "number") return [name, Number(values[name])];
    return [name, type === "password" ? values[name] : values[name].trim()];
  }));
}

function RecordField({ field: { options, initial: _initial, ...field }, ...props }) {
  if (!options) return <FormInput {...field} {...props} />;
  return (
    <SelectInput {...field} {...props}>
      {options.map(({ value, label }) => <option key={value} value={value}>{label}</option>)}
    </SelectInput>
  );
}

// A form for one record, described by `fields`. `onSubmit` receives the
// payload; when it rejects, the form stays open and shows the reason.
export default function RecordForm({ fields, record, submitLabel = "Simpan", onSubmit, onCancel }) {
  const [values, setValues] = useState(() => Object.fromEntries(fields.map((field) => [field.name, initialValue(field, record)])));
  const [error, setError] = useState(null);
  const [submitting, setSubmitting] = useState(false);
  const invalidFields = fieldErrors(error);

  async function handleSubmit(event) {
    event.preventDefault();
    setError(null);
    setSubmitting(true);
    try {
      await onSubmit(toPayload(fields, values));
    } catch (failure) {
      setError(failure);
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <form className="space-y-4" onSubmit={handleSubmit}>
      {fields.map((field) => (
        <RecordField
          key={field.name}
          field={field}
          error={invalidFields[field.name]}
          value={values[field.name]}
          onChange={(event) => setValues((current) => ({ ...current, [field.name]: event.target.value }))}
        />
      ))}
      {error ? <ErrorState title="Belum tersimpan" message={extractApiError(error)} /> : null}
      <div className="flex justify-end gap-2">
        {onCancel ? <Button variant="outline" disabled={submitting} onClick={onCancel}>Batal</Button> : null}
        <Button type="submit" loading={submitting}>{submitLabel}</Button>
      </div>
    </form>
  );
}
