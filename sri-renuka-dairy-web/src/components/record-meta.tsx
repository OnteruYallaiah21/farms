import { Clock3, UserRound } from "lucide-react";
import type { ReactNode } from "react";

import type { Actor } from "@/lib/api/types";
import { farmDateTime, visiblePersonName } from "@/lib/labels";

export function actorRoleLabel(role?: string | null): string {
  if (role === "ADMIN") {
    return "Admin";
  }
  if (role === "OPERATOR" || role === "WORKER") {
    return "Supervisor";
  }
  return "";
}

export function actorLabel(actor?: Actor | null): string {
  if (!actor) {
    return "Not recorded";
  }
  const name = visiblePersonName(actor.display_name, actor.username) || "Not recorded";
  const role = actorRoleLabel(actor.role);
  return role ? `${name} · ${role}` : name;
}

export type RecordMetaTone = "default" | "locked";

export function RecordMetaPanel({
  children,
  className = "",
  tone = "default",
}: {
  children: ReactNode;
  className?: string;
  tone?: RecordMetaTone;
}) {
  const toneClass = tone === "locked" ? "form-record-meta--locked" : "";
  return (
    <div className={`form-record-meta ${toneClass} space-y-1.5 ${className}`.trim()}>{children}</div>
  );
}

/** Teal/blue banner: which animal, session, or row the form applies to. */
export function FormContextBanner({
  title = "Recording for",
  children,
  className = "",
}: {
  title?: string;
  children: ReactNode;
  className?: string;
}) {
  return (
    <p className={`form-meta-context ${className}`.trim()} role="status">
      <span className="form-meta-context__label">{title}: </span>
      <span className="form-meta-context__value">{children}</span>
    </p>
  );
}

export function ActorMeta({
  label,
  actor,
}: {
  label: string;
  actor?: Actor | null;
}) {
  return (
    <span className="form-meta-actor inline-flex max-w-full items-start gap-1.5 text-sm">
      <UserRound size={14} className="form-meta-actor__icon mt-0.5 shrink-0" aria-hidden="true" />
      <span className="min-w-0 break-words">
        <span className="font-medium text-[#00313C]">{label}:</span>{" "}
        <span className="form-meta-actor__value font-medium">
          {actorLabel(actor)}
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
    <span className="form-meta-time inline-flex max-w-full items-start gap-1.5 text-sm">
      <Clock3 size={14} className="form-meta-time__icon mt-0.5 shrink-0" aria-hidden="true" />
      <span className="min-w-0 break-words">
        <span className="font-medium text-[#00313C]">{label}:</span>{" "}
        <span className="form-meta-time__value font-medium">{farmDateTime(value)}</span>
      </span>
    </span>
  );
}