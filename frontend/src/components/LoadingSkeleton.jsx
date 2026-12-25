export default function LoadingSkeleton({ rows = 5 }) {
  return (
    <div className="space-y-4 py-3" role="status" aria-label="Memuat data">
      {Array.from({ length: rows }, (_, index) => (
        <div key={index} className="h-4 animate-pulse rounded bg-gray-100" style={{ width: `${95 - index * 7}%` }} />
      ))}
    </div>
  );
}
