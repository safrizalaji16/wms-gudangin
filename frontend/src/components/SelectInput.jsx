import FormField from "./FormField";

export default function SelectInput({ label, error, helper, required, className, children, ...props }) {
  return (
    <FormField label={label} error={error} helper={helper} required={required} className={className}>
      {(field) => <select {...props} {...field}>{children}</select>}
    </FormField>
  );
}
