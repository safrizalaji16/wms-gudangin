export default function StatCard({ label, value, helper, icon: Icon }) {
  return (
    <div className="card card-pad">
      <div className="flex items-start justify-between gap-3">
        <div>
          <div className="text-sm font-medium text-muted">{label}</div>
          <div className="mt-2 text-2xl font-semibold text-gray-900">{value}</div>
          {helper ? <div className="mt-1 text-xs text-muted">{helper}</div> : null}
        </div>
        {Icon ? (
          <div className="rounded-lg border border-blue-100 bg-blue-50 p-2 text-blue-700">
            <Icon size={18} aria-hidden="true" />
          </div>
        ) : null}
      </div>
    </div>
  );
}
