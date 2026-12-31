"use client";

import { PicklistOptions } from "@/components/picklist-options";
import { barreFieldCaption, isBuffaloSpecies } from "@/lib/breeds/breed-labels";
import { isKnownBuffaloBreed } from "@/lib/breeds/buffalo-breeds";

const inputClass = "form-control";

type BreedFieldProps = {
  species: string;
  value: string;
  onChange: (next: string) => void;
  className?: string;
  required?: boolean;
  labelContent?: React.ReactNode;
};

export function BreedField({ species, value, onChange, className, required, labelContent }: BreedFieldProps) {
  const isBuffalo = isBuffaloSpecies(species);
  const known = isBuffalo && isKnownBuffaloBreed(value);
  const selectValue =
    isBuffalo && (known || value === "") ? (known ? value : "") : isBuffalo ? "__other__" : value;

  if (!isBuffalo) {
    return (
      <input
        className={className ?? inputClass}
        value={value}
        onChange={(event) => onChange(event.target.value)}
        placeholder={barreFieldCaption(species)}
        required={required}
        aria-label={barreFieldCaption(species)}
      />
    );
  }

  return (
    <div className={className ? `space-y-2 ${className}` : "space-y-2"}>
      <label className="block space-y-2">
        <span className="form-label text-sm font-medium text-[#00313C]">
          {labelContent ?? barreFieldCaption(species)}
        </span>
        <select
          className={inputClass}
          value={selectValue}
          onChange={(event) => {
            const next = event.target.value;
            if (next === "__other__") {
              onChange(known ? "" : value);
              return;
            }
            onChange(next);
          }}
          required={required && !value}
          aria-label={barreFieldCaption(species)}
        >
          <PicklistOptions list="buffaloBreed" placeholder="బర్రె ఎంచుకోండి · Choose barre" />
          <option value="__other__">ఇతర బర్రె · Other (type below)</option>
        </select>
        {selectValue === "__other__" || (value && !isKnownBuffaloBreed(value)) ? (
          <input
            className={inputClass}
            value={value}
            onChange={(event) => onChange(event.target.value)}
            placeholder="ఇతర బర్రె పేరు · Other barre name"
            required={required}
            aria-label="Other barre name"
          />
        ) : null}
      </label>
    </div>
  );
}