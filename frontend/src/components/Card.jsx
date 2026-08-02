export default function Card({ children, className = "", padded = true }) {
  return (
    <section className={["card", padded ? "card-pad" : "", className].filter(Boolean).join(" ")}>
      {children}
    </section>
  );
}
