import FormField from "./FormField";

// Scrolling over a focused number input would silently change its value.
const keepValueOnScroll = (event) => event.currentTarget.blur();

export default function FormInput({ label, error, helper, required, className, ...props }) {
  return (
    <FormField label={label} error={error} helper={helper} required={required} className={className}>
      {(field) => <input onWheel={props.type === "number" ? keepValueOnScroll : undefined} {...props} {...field} />}
    </FormField>
  );
}
