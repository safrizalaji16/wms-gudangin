export default function Button({
  children,
  variant = "primary",
  size = "md",
  loading = false,
  icon: Icon,
  className = "",
  disabled,
  ...props
}) {
  const classes = [
    "btn",
    size === "sm" ? "btn-sm" : "",
    Icon && !children ? "btn-icon" : "",
    `btn-${variant}`,
    className,
  ].filter(Boolean).join(" ");

  return (
    <button className={classes} disabled={disabled || loading} {...props}>
      {Icon ? <Icon size={16} aria-hidden="true" /> : null}
      {loading ? "Memproses..." : children}
    </button>
  );
}
