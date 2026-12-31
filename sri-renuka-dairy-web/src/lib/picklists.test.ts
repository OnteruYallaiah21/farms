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
});