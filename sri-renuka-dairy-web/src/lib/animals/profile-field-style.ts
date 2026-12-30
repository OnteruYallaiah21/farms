export type ProfileFieldVisual = {
  labelColor: string;
  valueColor: string;
  surface?: string;
};

const defaults: ProfileFieldVisual = {
  labelColor: "#63666A",
  valueColor: "#00313C",
};

const byLabel: Record<string, Omit<ProfileFieldVisual, "valueColor"> & { valueColor?: string }> = {
  "Animal number": { labelColor: "#00786C", valueColor: "#00313C", surface: "rgb(0 120 108 / 0.1)" },
  Arrived: { labelColor: "#2D7FF9", valueColor: "#1D5BB8", surface: "rgb(45 127 249 / 0.1)" },
  Status: { labelColor: "#9B59B6", surface: "rgb(155 89 182 / 0.1)" },
  Milk: { labelColor: "#00B2A9", valueColor: "#00786C", surface: "rgb(0 178 169 / 0.1)" },
  Species: { labelColor: "#00786C", surface: "rgb(0 120 108 / 0.06)" },
  "Ear tag": { labelColor: "#63666A", surface: "#F4F7F8" },
  Shed: { labelColor: "#F5A623", valueColor: "#9A5F00", surface: "rgb(245 166 35 / 0.1)" },
  Origin: { labelColor: "#4A90D9", surface: "rgb(74 144 217 / 0.08)" },
  "Date of birth": { labelColor: "#00B388", surface: "rgb(0 179 136 / 0.08)" },
  Age: { labelColor: "#00B388" },
  Colour: { labelColor: "#63666A" },
};

function statusValueColor(displayStatus: string): string {
  const upper = displayStatus.toUpperCase();
  if (upper.includes("DEAD")) {
    return "#9B3D2F";
  }
  if (upper.includes("ACTIVE")) {
    return "#00B388";
  }
  if (upper.includes("DRAFT")) {
    return "#63666A";
  }
  return "#00313C";
}

export function profileFieldVisual(label: string, value: string): ProfileFieldVisual {
  const preset = byLabel[label];
  if (!preset) {
    return defaults;
  }
  const valueColor =
    label === "Status" ? statusValueColor(value) : (preset.valueColor ?? defaults.valueColor);
  return {
    labelColor: preset.labelColor,
    valueColor,
    surface: preset.surface,
  };
}