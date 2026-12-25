import FormField from "./FormField";

export default function TextArea({ label, error, helper, required, className, ...props }) {
  return (
    <FormField label={label} error={error} helper={helper} required={required} className={className}>
      {(field) => <textarea rows={3} {...props} {...field} />}
    </FormField>
  );
}
