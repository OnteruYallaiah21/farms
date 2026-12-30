import { AlertTriangle, Inbox } from "lucide-react";

import { Spinner } from "@/components/spinner";

type StatusPanelProps = {
  title: string;
  message: string;
};

export function LoadingPanel({ message = "Loading…" }: { message?: string }) {
  return (
    <div className="surface-card rounded-2xl p-4 sm:p-6" role="status" aria-live="polite">
      <div className="flex items-center gap-3 text-sm text-[#63666A]">
        <span className="inline-flex h-10 w-10 items-center justify-center rounded-full bg-[#F4F7F8] text-[#00B2A9]">
          <Spinner size={20} />
        </span>
        <div className="min-w-0 flex-1">
          <p>{message}</p>
          <div className="mt-3 h-1.5 overflow-hidden rounded-full bg-[#E2E7E9]">
            <div className="loading-bar h-full w-1/3 rounded-full bg-[#00B2A9]" />
          </div>
        </div>
      </div>
    </div>
  );
}

export function ErrorPanel({ title, message }: StatusPanelProps) {
  return (
    <div className="rounded-2xl border border-[#e2c4bc] bg-[#fff6f3] p-4 sm:p-6">
      <div className="flex items-start gap-3">
        <span className="inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-white text-[#9b3d2f]">
          <AlertTriangle size={18} aria-hidden="true" />
        </span>
        <div>
          <h2 className="font-serif text-xl text-[#9b3d2f]">{title}</h2>
          <p className="mt-2 text-sm text-[#6d433c]">{message}</p>
        </div>
      </div>
    </div>
  );
}

export function EmptyPanel({ title, message }: StatusPanelProps) {
  return (
    <div className="surface-card rounded-2xl p-4 sm:p-6">
      <div className="flex items-start gap-3">
        <span className="inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-[#F4F7F8] text-[#00B2A9]">
          <Inbox size={18} aria-hidden="true" />
        </span>
        <div>
          <h2 className="font-serif text-xl text-[#00313C]">{title}</h2>
          <p className="mt-2 text-sm text-[#63666A]">{message}</p>
        </div>
      </div>
    </div>
  );
}
