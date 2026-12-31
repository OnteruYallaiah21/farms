"use client";

import type { LucideIcon } from "lucide-react";

import { ageAtDate, parseNonNegativeInt } from "@/lib/animals/age-dob";

type FieldTone = {
  text: string;
  badge: string;
};

function ColoredFieldHeading({
  label,
  icon: Icon,
  tone,
}: {
  label: string;
  icon: LucideIcon;
  tone: FieldTone;
}) {
  return (
    <span className={`inline-flex items-center gap-2 text-sm font-semibold ${tone.text}`}>
      <span className={`inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-lg ${tone.badge}`}>
        <Icon size={14} aria-hidden />
      </span>
      <span>{label}</span>
    </span>
  );
}

function ageSummary(dobYmd: string, asOfYmd: string): string {
  const { years, months } = ageAtDate(dobYmd, asOfYmd);
  const y = parseNonNegativeInt(years);
  const m = parseNonNegativeInt(months);
  if (y === 0 && m === 0) {
    return "Less than 1 month old";
  }
  const parts: string[] = [];
  if (y > 0) {
    parts.push(`${y} ${y === 1 ? "year" : "years"}`);
  }
  if (m > 0) {
    parts.push(`${m} ${m === 1 ? "month" : "months"}`);
  }
  return parts.join(", ");
}

export function InteractiveDateOfBirthField({
  label,
  icon,
  tone,
  value,
  onChange,
  asOfDate,
  max,
  required,
  inputClass,
}: {
  label: string;
  icon: LucideIcon;
  tone: FieldTone;
  value: string;
  onChange: (next: string) => void;
  asOfDate: string;
  max: string;
  required?: boolean;
  inputClass: string;
}) {
  const summary = value ? ageSummary(value, asOfDate) : "";

  return (
    <label className="form-label block space-y-1.5">
      <ColoredFieldHeading label={label} icon={icon} tone={tone} />
      <input
        className={`${inputClass} form-control-date`}
        type="date"
        value={value}
        max={max}
        required={required}
        onChange={(event) => onChange(event.target.value)}
        aria-label={label}
      />
      {summary ? (
        <p className="text-xs text-[#63666A]">
          Age as of arrival: <span className="font-medium text-[#007A5E]">{summary}</span>
        </p>
      ) : (
        <p className="text-xs text-[#63666A]">Defaults to the arrival date. Change it if the birth date is different.</p>
      )}
    </label>
  );
}