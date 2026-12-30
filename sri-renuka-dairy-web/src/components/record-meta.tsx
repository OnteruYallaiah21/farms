import { Clock3, UserRound } from "lucide-react";
import type { ReactNode } from "react";

import type { Actor } from "@/lib/api/types";
import { farmDateTime, visiblePersonName } from "@/lib/labels";

export function actorLabel(actor?: Actor | null): string {
  if (!actor) {
    return "Not recorded";
  }
  return visiblePersonName(actor.display_name, actor.username) || "Not recorded";
}

export function RecordMetaPanel({
  children,
  className = "",
}: {
  children: ReactNode;
  className?: string;
}) {
  return <div className={`form-record-meta space-y-1.5 ${className}`.trim()}>{children}</div>;
}

export function ActorMeta({
  label,
  actor,
}: {
  label: string;
  actor?: Actor | null;
}) {
  return (
    <span className="inline-flex max-w-full items-start gap-1.5 text-sm">
      <UserRound size={14} className="mt-0.5 shrink-0 text-[#00B2A9]" aria-hidden="true" />
      <span className="min-w-0 break-words">
        <span className="font-medium text-[#00313C]">{label}:</span>{" "}
        <span className="text-[#00786C]">
          {actorLabel(actor)}
          {actor?.username ? ` · ${actor.username}` : ""}
        </span>
      </span>
    </span>
  );
}

export function TimeMeta({
  label,
  value,
}: {
  label: string;
  value?: string | null;
}) {
  return (
    <span className="inline-flex max-w-full items-start gap-1.5 text-sm">
      <Clock3 size={14} className="mt-0.5 shrink-0 text-[#00B2A9]" aria-hidden="true" />
      <span className="min-w-0 break-words">
        <span className="font-medium text-[#00313C]">{label}:</span>{" "}
        <span className="text-[#00786C]">{farmDateTime(value)}</span>
      </span>
    </span>
  );
}
