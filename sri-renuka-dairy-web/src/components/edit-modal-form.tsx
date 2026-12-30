"use client";

const compactInput = "form-control form-control-compact";

export const editModalFormClass = "grid grid-cols-1 gap-2 sm:grid-cols-2";
export const editModalFieldClass = "form-label-compact block";
export const editModalInputClass = compactInput;
export const editModalSpan2 = "sm:col-span-2";

export function EditModalMeta({ children }: { children: React.ReactNode }) {
  return <p className={`form-meta-note ${editModalSpan2}`}>{children}</p>;
}

/** Who / what row is being edited (read-only). */
export function EditModalRecordCard({
  rows,
}: {
  rows: { label: string; value: string }[];
}) {
  return (
    <dl className={`form-meta-record-card ${editModalSpan2} grid gap-1.5`}>
      {rows.map((row) => (
        <div key={row.label} className="grid grid-cols-[7.5rem_1fr] gap-2 sm:grid-cols-[8.5rem_1fr]">
          <dt className="text-xs font-semibold uppercase tracking-wide">{row.label}</dt>
          <dd>{row.value}</dd>
        </div>
      ))}
    </dl>
  );
}

export function EditModalField({
  label,
  hint,
  htmlFor,
  className,
  children,
}: {
  label: string;
  hint?: string;
  htmlFor?: string;
  className?: string;
  children: React.ReactNode;
}) {
  return (
    <label className={`${editModalFieldClass} ${className ?? ""}`} htmlFor={htmlFor}>
      <span className="text-[#00313C]">{label}</span>
      {hint ? <span className="form-meta-hint mt-0.5 block text-xs font-normal normal-case">{hint}</span> : null}
      <span className="mt-1 block">{children}</span>
    </label>
  );
}

export function EditModalFooter({ children }: { children: React.ReactNode }) {
  return (
    <div className={`${editModalSpan2} flex flex-wrap gap-2 border-t border-[rgb(136_139_141_/_0.2)] pt-3`}>{children}</div>
  );
}