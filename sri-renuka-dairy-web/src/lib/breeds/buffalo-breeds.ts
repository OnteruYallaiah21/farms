/** Buffalo breed picklist — same bilingual pattern as `picklists.ts` (API value stays English). */

import {
  picklistChoiceLabel,
  picklistItems,
  type PicklistItem,
} from "@/lib/picklists";

export type BuffaloBreedOption = PicklistItem;

export const buffaloBreeds: readonly PicklistItem[] = picklistItems("buffaloBreed");

const byValueLower = new Map(buffaloBreeds.map((entry) => [entry.value.toLowerCase(), entry]));

export function buffaloBreedChoiceLabel(entry: PicklistItem): string {
  return picklistChoiceLabel(entry);
}

export function buffaloBreedDisplayByValue(value: string): string | null {
  const match = byValueLower.get(value.trim().toLowerCase());
  if (!match) {
    return null;
  }
  return picklistChoiceLabel(match);
}

export function formatBreedLabel(breed: string | null | undefined): string {
  if (!breed?.trim()) {
    return "Not recorded";
  }
  const bilingual = buffaloBreedDisplayByValue(breed);
  if (bilingual) {
    return bilingual;
  }
  return breed.trim();
}

export function isKnownBuffaloBreed(breed: string): boolean {
  return byValueLower.has(breed.trim().toLowerCase());
}