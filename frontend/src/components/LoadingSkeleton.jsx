export default function LoadingSkeleton({ rows = 5 }) {
  return (
    <div className="card card-pad space-y-3" aria-label="Memuat data">
      {Array.from({ length: rows }).map((_, index) => (
        <div key={index} className="h-4 rounded bg-gray-100" style={{ width: `${92 - index * 7}%` }} />
      ))}
    </div>
  );
}
