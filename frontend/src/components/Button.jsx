import { Link } from "react-router-dom";

// Renders a link that looks like a button when `to` is given.
export default function Button({
  children,
  variant = "primary",
  size = "md",
  type = "button",
  loading = false,
  icon: Icon,
  className = "",
  disabled,
  to,
  ...props
}) {
  const classes = [
    "btn",
    size === "sm" ? "btn-sm" : "",
    Icon && !children ? "btn-icon" : "",
    `btn-${variant}`,
    className,
  ].filter(Boolean).join(" ");

  const content = (
    <>
      {Icon ? <Icon size={16} aria-hidden="true" /> : null}
      {loading ? "Memproses..." : children}
    </>
  );

  if (to) {
    return <Link to={to} className={classes} {...props}>{content}</Link>;
  }
  return (
    <button type={type} className={classes} disabled={disabled || loading} {...props}>{content}</button>
  );
}
