import { buffaloBreedDisplayByValue } from "@/lib/breeds/buffalo-breeds";
import { picklistDisplayByValue } from "@/lib/picklists";

const labels: Record<string, string> = {
  OPENING_HERD: "Already on farm (ఇప్పటికే ఫారంలో)",
  DISABLED: "Disabled",
  INACTIVE: "Inactive",
  IN_MILK: "In milk",
  DRY: "Dry",
  NOT_YET_MILKING: "Not yet milking",
  UNKNOWN: "Unknown",
  PREGNANT: "Pregnant",
  NOT_PREGNANT: "Not pregnant",
  NOT_APPLICABLE: "Not applicable",
};

export function visiblePersonName(displayName?: string | null, username?: string | null): string {
  const name = displayName?.trim() ?? "";
  if (!name || /^farm worker$/i.test(name)) {
    return username?.trim() || "";
  }
  return name;
}

export function displayLabel(value: string | null | undefined): string {
  if (!value) {
    return "";
  }
  const bilingual = picklistDisplayByValue(value);
  if (bilingual) {
    return bilingual;
  }
  const breed = buffaloBreedDisplayByValue(value);
  if (breed) {
    return breed;
  }
  return labels[value] ?? value;
}

const farmTimeZone = "Asia/Kolkata";

export function farmDateTime(value?: string | null): string {
  if (!value) {
    return "—";
  }
  return new Intl.DateTimeFormat("en-IN", {
    timeZone: farmTimeZone,
    dateStyle: "medium",
    timeStyle: "short",
  }).format(new Date(value));
}

export function farmClock(value?: string | null): string {
  if (!value) {
    return "—";
  }
  return new Intl.DateTimeFormat("en-IN", {
    timeZone: farmTimeZone,
    hour: "numeric",
    minute: "2-digit",
    hour12: true,
  }).format(new Date(value));
}
