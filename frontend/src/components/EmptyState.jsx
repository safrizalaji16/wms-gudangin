import { Inbox } from "lucide-react";

export default function EmptyState({ message = "Belum ada data.", description }) {
  return (
    <div className="px-4 py-10 text-center">
      <div className="mx-auto mb-3 flex h-10 w-10 items-center justify-center rounded-lg bg-gray-100 text-gray-500">
        <Inbox size={20} aria-hidden="true" />
      </div>
      <div className="text-sm font-semibold text-gray-900">{message}</div>
      {description ? <div className="mt-1 text-sm text-muted">{description}</div> : null}
    </div>
  );
}
