import { describe, expect, it } from "vitest";

import { displayLabel } from "@/lib/labels";
import { picklistChoiceLabel, picklistDisplayByPicklist, picklistItems } from "@/lib/picklists";

describe("picklists", () => {
  it("renders English (Telugu) for dropdown options", () => {
    const murrah = picklistItems("species")[0];
    expect(picklistChoiceLabel(murrah)).toBe("Buffalo (బర్రె)");
  });

  it("displayLabel uses bilingual picklists", () => {
    expect(displayLabel("MORNING")).toBe("Morning (ఉదయం)");
    expect(displayLabel("FEED")).toBe("Feed (దాణా)");
    expect(displayLabel("CALF")).toBe("Calf (చిన్న దూడ)");
    expect(displayLabel("Murrah")).toBe("Murrah (ముర్రా బర్రె)");
  });

  it("milk customer customerKind has dedicated labels", () => {
    expect(picklistDisplayByPicklist("customerKind", "HOUSEHOLD")).toBe("Household (గృహ వినియోగం)");
    expect(picklistDisplayByPicklist("customerKind", "OTHER")).toBe("Other customer (ఇతర కొనుగోలుదారు)");
    expect(picklistDisplayByPicklist("feedType", "OTHER")).toBe("Other feed (ఇతర దాణా)");
  });

  it("animal colour and weight picklists include farm defaults", () => {
    expect(picklistItems("animalColour")[0]?.value).toBe("Black");
    const adultWeights = picklistItems("adultWeightKg");
    expect(adultWeights[0]?.value).toBe("100");
    expect(adultWeights[adultWeights.length - 1]?.value).toBe("700");
    expect(adultWeights).toHaveLength(601);
    expect(adultWeights.some((entry) => entry.value === "450")).toBe(true);
    expect(picklistItems("calfWeightKg").some((entry) => entry.value === "35")).toBe(true);
  });
});