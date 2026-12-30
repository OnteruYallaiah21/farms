"use client";

/** Visible label + control for full-page forms (not edit popups). */
export function LabeledField({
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
    <label className={`form-label block ${className ?? ""}`} htmlFor={htmlFor}>
      <span className="text-[#00313C]">{label}</span>
      {hint ? <span className="form-meta-hint mt-0.5 block text-sm font-normal">{hint}</span> : null}
      <span className="mt-1 block">{children}</span>
    </label>
  );
}