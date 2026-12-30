import { describe, expect, it } from "vitest";

import { buffaloBreedChoiceLabel, buffaloBreeds, formatBreedLabel, isKnownBuffaloBreed } from "@/lib/breeds/buffalo-breeds";

describe("buffalo breeds", () => {
  it("lists four standard breeds with Telugu", () => {
    expect(buffaloBreeds).toHaveLength(4);
    expect(buffaloBreedChoiceLabel(buffaloBreeds[0])).toBe("Murrah (ముర్రా బర్రు)");
    expect(buffaloBreedChoiceLabel(buffaloBreeds[1])).toBe("Natu / Desi (నాటు గేదె · చిన్న దూడ)");
  });

  it("formats stored breed for display", () => {
    expect(formatBreedLabel("Murrah")).toBe("Murrah (ముర్రా బర్రు)");
    expect(formatBreedLabel("Custom")).toBe("Custom");
    expect(formatBreedLabel(null)).toBe("Not recorded");
  });

  it("matches breeds case-insensitively", () => {
    expect(isKnownBuffaloBreed("mehsana")).toBe(true);
  });
});