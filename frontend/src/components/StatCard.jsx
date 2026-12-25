import { Link } from "react-router-dom";

export default function StatCard({ label, value, helper, icon: Icon, tone = "primary", to }) {
  const content = (
    <div className="flex items-start justify-between gap-3">
      <div className="min-w-0">
        <div className="text-sm font-medium text-muted">{label}</div>
        <div className="mt-2 text-xl font-semibold sm:text-2xl text-gray-900">{value}</div>
        {helper ? <div className="mt-1 text-xs text-muted">{helper}</div> : null}
      </div>
      {Icon ? <div className={`stat-icon stat-icon-${tone} hidden sm:block`}><Icon size={18} aria-hidden="true" /></div> : null}
    </div>
  );
  if (to) return <Link to={to} className="card card-pad card-link">{content}</Link>;
  return <div className="card card-pad">{content}</div>;
}
