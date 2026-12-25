export default function Card({ children, title, subtitle, actions, className = "", padded = true }) {
  return (
    <section className={["card", className].filter(Boolean).join(" ")}>
      {title ? (
        <div className="flex flex-wrap items-center justify-between gap-3 border-b px-4 py-3">
          <div>
            <h2 className="font-semibold text-gray-900">{title}</h2>
            {subtitle ? <p className="text-sm text-muted">{subtitle}</p> : null}
          </div>
          {actions ? <div className="flex flex-wrap gap-2">{actions}</div> : null}
        </div>
      ) : null}
      <div className={padded ? "card-pad" : ""}>{children}</div>
    </section>
  );
}
