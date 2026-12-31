"use client";

import { PicklistOptions } from "@/components/picklist-options";
import { picklistItems, type PicklistId } from "@/lib/picklists";

const inputClass = "form-control";
const otherValue = "__other__";

function isListedWeight(list: PicklistId, value: string): boolean {
  return picklistItems(list).some((entry) => entry.value === value);
}

export function WeightField({
  list,
  value,
  onChange,
  ariaLabel,
}: {
  list: "adultWeightKg" | "calfWeightKg";
  value: string;
  onChange: (next: string) => void;
  ariaLabel: string;
}) {
  const listed = isListedWeight(list, value);
  const selectValue = listed ? value : otherValue;

  return (
    <div className="space-y-2">
      <select
        className={inputClass}
        value={selectValue}
        onChange={(event) => {
          const next = event.target.value;
          if (next === otherValue) {
            if (listed) {
              onChange("");
            }
            return;
          }
          onChange(next);
        }}
        aria-label={ariaLabel}
      >
        <PicklistOptions list={list} />
        <option value={otherValue}>Other · type kg (ఇతర బరువు)</option>
      </select>
      <input
        className={inputClass}
        value={value}
        onChange={(event) => onChange(event.target.value)}
        inputMode="decimal"
        placeholder="Or type weight in kg"
        aria-label={`${ariaLabel} kg`}
      />
    </div>
  );
}
