"use client";

import { useMemo, useState } from "react";

const OTHER_VALUE = "__OTHER__";

function normalizeValue(raw: string, decimals: number): string {
  const trimmed = raw.trim();
  if (!trimmed) {
    return "";
  }
  const num = Number.parseFloat(trimmed);
  if (!Number.isFinite(num)) {
    return trimmed;
  }
  const fixed = num.toFixed(decimals);
  return Number.parseFloat(fixed) === num ? fixed : trimmed;
}

function buildOptions(min: number, max: number, step: number, decimals: number): string[] {
  const scale = 10 ** decimals;
  const minInt = Math.round(min * scale);
  const maxInt = Math.round(max * scale);
  const stepInt = Math.round(step * scale);

  const values: string[] = [];
  for (let i = minInt; i <= maxInt; i += stepInt) {
    values.push((i / scale).toFixed(decimals));
  }
  return values;
}

export function DecimalSelect({
  id,
  value,
  onChange,
  min,
  max,
  step,
  decimals,
  placeholder,
  suffix,
  ariaLabel,
  className = "form-control",
  disabled = false,
  required = false,
  allowOther = false,
  otherLabel = "Other (enter manually)",
  otherPlaceholder = "Enter value",
}: {
  id?: string;
  value: string;
  onChange: (nextValue: string) => void;
  min: number;
  max: number;
  step: number;
  decimals: number;
  placeholder: string;
  suffix?: string;
  ariaLabel?: string;
  className?: string;
  disabled?: boolean;
  required?: boolean;
  allowOther?: boolean;
  otherLabel?: string;
  otherPlaceholder?: string;
}) {
  const [manualMode, setManualMode] = useState(false);
  const normalized = useMemo(() => normalizeValue(value, decimals), [value, decimals]);

  const presetOptions = useMemo(
    () => buildOptions(min, max, step, decimals),
    [min, max, step, decimals],
  );

  const isOutsidePreset = Boolean(normalized) && !presetOptions.includes(normalized);
  const showManual = allowOther && (manualMode || isOutsidePreset);

  const options = useMemo(() => {
    if (allowOther || !isOutsidePreset) {
      return presetOptions;
    }
    return [...presetOptions, normalized].sort((a, b) => Number.parseFloat(a) - Number.parseFloat(b));
  }, [allowOther, isOutsidePreset, normalized, presetOptions]);

  return (
    <div className="space-y-2">
      <select
        id={id}
        aria-label={ariaLabel}
        className={className}
        value={showManual ? OTHER_VALUE : normalized}
        disabled={disabled}
        required={required && !showManual}
        onChange={(event) => {
          const next = event.target.value;
          if (next === OTHER_VALUE) {
            setManualMode(true);
            onChange("");
            return;
          }
          setManualMode(false);
          onChange(next);
        }}
      >
        <option value="">{placeholder}</option>
        {options.map((option) => (
          <option key={option} value={option}>
            {option}
            {suffix ? ` ${suffix}` : ""}
          </option>
        ))}
        {allowOther ? <option value={OTHER_VALUE}>{otherLabel}</option> : null}
      </select>
      {showManual ? (
        <input
          type="text"
          inputMode="decimal"
          aria-label={ariaLabel ? `${ariaLabel} manual entry` : "Manual entry"}
          className={className}
          value={value}
          disabled={disabled}
          required={required}
          placeholder={otherPlaceholder}
          onChange={(event) => onChange(event.target.value)}
        />
      ) : null}
    </div>
  );
}

const DEFAULT_ML_OPTIONS = ["0", "100", "200", "300", "400", "500", "600", "700", "800", "900"];

function splitLitresAndMl(value: string): { litres: string; ml: string; valid: boolean } {
  const trimmed = value.trim();
  if (!trimmed) {
    return { litres: "", ml: "", valid: false };
  }
  const num = Number.parseFloat(trimmed);
  if (!Number.isFinite(num) || num < 0) {
    return { litres: "", ml: "", valid: false };
  }
  const totalMl = Math.round(num * 1000);
  const litres = String(Math.floor(totalMl / 1000));
  const ml = String(totalMl % 1000);
  return { litres, ml, valid: true };
}

function formatLitresValue(litres: string, ml: string): string {
  const l = Number.parseInt(litres, 10);
  const m = Number.parseInt(ml || "0", 10);
  if (!Number.isFinite(l) || !Number.isFinite(m)) {
    return "";
  }
  return ((l * 1000 + m) / 1000).toFixed(3);
}

export function LitresMlSelect({
  id,
  value,
  onChange,
  minLitres = 0,
  maxLitres = 25,
  className = "form-control",
  disabled = false,
  required = false,
  allowOther = true,
  otherLabel = "Other (enter manually)",
  otherPlaceholder = "e.g. 4.25",
}: {
  id?: string;
  value: string;
  onChange: (nextValue: string) => void;
  minLitres?: number;
  maxLitres?: number;
  className?: string;
  disabled?: boolean;
  required?: boolean;
  allowOther?: boolean;
  otherLabel?: string;
  otherPlaceholder?: string;
}) {
  const [manualMode, setManualMode] = useState(false);
  const { litres, ml, valid } = useMemo(() => splitLitresAndMl(value), [value]);

  const presetLitreOptions = useMemo(() => {
    const items: string[] = [];
    for (let i = minLitres; i <= maxLitres; i += 1) {
      items.push(String(i));
    }
    return items;
  }, [minLitres, maxLitres]);

  const isOutsidePreset =
    Boolean(value.trim()) &&
    (!valid || !presetLitreOptions.includes(litres) || !DEFAULT_ML_OPTIONS.includes(ml));

  const showManual = allowOther && (manualMode || isOutsidePreset);

  const litreOptions = useMemo(() => {
    if (allowOther || !litres || presetLitreOptions.includes(litres)) {
      return presetLitreOptions;
    }
    return [...presetLitreOptions, litres].sort((a, b) => Number(a) - Number(b));
  }, [allowOther, litres, presetLitreOptions]);

  const mlOptions = useMemo(() => {
    if (allowOther || !ml || DEFAULT_ML_OPTIONS.includes(ml)) {
      return DEFAULT_ML_OPTIONS;
    }
    return [...DEFAULT_ML_OPTIONS, ml].sort((a, b) => Number(a) - Number(b));
  }, [allowOther, ml]);

  return (
    <div className="space-y-2">
      <div className={showManual ? "grid grid-cols-1 gap-2" : "grid grid-cols-2 gap-2"}>
        <select
          id={id}
          aria-label="Milk litres"
          className={className}
          value={showManual ? OTHER_VALUE : litres}
          disabled={disabled}
          required={required && !showManual}
          onChange={(event) => {
            const nextLitres = event.target.value;
            if (nextLitres === OTHER_VALUE) {
              setManualMode(true);
              onChange("");
              return;
            }
            setManualMode(false);
            if (!nextLitres) {
              onChange("");
              return;
            }
            onChange(formatLitresValue(nextLitres, DEFAULT_ML_OPTIONS.includes(ml) ? ml : "0"));
          }}
        >
          <option value="">Litres</option>
          {litreOptions.map((option) => (
            <option key={option} value={option}>
              {option} L
            </option>
          ))}
          {allowOther ? <option value={OTHER_VALUE}>{otherLabel}</option> : null}
        </select>
        {showManual ? null : (
          <select
            aria-label="Milk millilitres"
            className={className}
            value={litres ? (DEFAULT_ML_OPTIONS.includes(ml) ? ml : "0") : ""}
            disabled={disabled}
            onChange={(event) => {
              const nextMl = event.target.value;
              if (!nextMl) {
                if (!litres) {
                  onChange("");
                  return;
                }
                onChange(formatLitresValue(litres, "0"));
                return;
              }
              onChange(formatLitresValue(litres || "0", nextMl));
            }}
          >
            <option value="">mL</option>
            {mlOptions.map((option) => (
              <option key={option} value={option}>
                {option} mL
              </option>
            ))}
          </select>
        )}
      </div>
      {showManual ? (
        <input
          type="text"
          inputMode="decimal"
          aria-label="Milk litres manual entry"
          className={className}
          value={value}
          disabled={disabled}
          required={required}
          placeholder={otherPlaceholder}
          onChange={(event) => onChange(event.target.value)}
        />
      ) : null}
    </div>
  );
}
