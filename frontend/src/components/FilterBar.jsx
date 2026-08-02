export default function FilterBar({ children }) {
  return (
    <div className="card card-pad">
      <div className="grid grid-cols-1 gap-3 md:grid-cols-[repeat(auto-fit,minmax(180px,1fr))]">
        {children}
      </div>
    </div>
  );
}
