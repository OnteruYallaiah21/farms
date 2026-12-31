import type { AnimalHistoryEvent } from "@/lib/api/types";

export type HistoryEventVisual = {
  id: string;
  label: string;
  border: string;
  iconBg: string;
  iconColor: string;
  chipBg: string;
  chipText: string;
};

function herdSubtype(event: AnimalHistoryEvent): "birth" | "death" | "incident" | "herd" {
  if (event.kind === "OFFSPRING") {
    return "birth";
  }
  if (event.kind !== "HERD") {
    return "herd";
  }
  const title = event.title.toLowerCase();
  if (title.includes("birth")) {
    return "birth";
  }
  if (title.includes("death")) {
    return "death";
  }
  if (title.includes("incident")) {
    return "incident";
  }
  return "herd";
}

export function historyEventVisual(event: AnimalHistoryEvent): HistoryEventVisual {
  const kind = event.kind;
  if (kind === "MILK") {
    return {
      id: "milk",
      label: "Milk",
      border: "#00B2A9",
      iconBg: "#E6F9F7",
      iconColor: "#00B2A9",
      chipBg: "rgb(0 178 169 / 0.12)",
      chipText: "#00786C",
    };
  }
  if (kind === "FEED") {
    return {
      id: "feed",
      label: "Feed",
      border: "#F5A623",
      iconBg: "#FFF4E5",
      iconColor: "#C77800",
      chipBg: "rgb(245 166 35 / 0.15)",
      chipText: "#9A5F00",
    };
  }
  if (kind === "REGISTERED") {
    return {
      id: "registered",
      label: "Registration",
      border: "#00786C",
      iconBg: "#E8F5F0",
      iconColor: "#00786C",
      chipBg: "rgb(0 120 108 / 0.12)",
      chipText: "#00786C",
    };
  }
  if (kind === "CORRECTION") {
    return {
      id: "correction",
      label: "Correction",
      border: "#2D7FF9",
      iconBg: "#E8F1FF",
      iconColor: "#2D7FF9",
      chipBg: "rgb(45 127 249 / 0.12)",
      chipText: "#1D5BB8",
    };
  }
  if (kind === "STATUS") {
    return {
      id: "status",
      label: "Status",
      border: "#63666A",
      iconBg: "#F4F7F8",
      iconColor: "#63666A",
      chipBg: "rgb(99 102 106 / 0.12)",
      chipText: "#63666A",
    };
  }
  const herd = herdSubtype(event);
  if (herd === "birth") {
    return {
      id: "birth",
      label: "Birth",
      border: "#00B388",
      iconBg: "#E6F9F0",
      iconColor: "#00B388",
      chipBg: "rgb(0 179 136 / 0.12)",
      chipText: "#008566",
    };
  }
  if (herd === "death") {
    return {
      id: "death",
      label: "Death",
      border: "#9B3D2F",
      iconBg: "#FFF0EE",
      iconColor: "#9B3D2F",
      chipBg: "rgb(155 61 47 / 0.12)",
      chipText: "#9B3D2F",
    };
  }
  if (herd === "incident") {
    return {
      id: "incident",
      label: "Incident",
      border: "#9B59B6",
      iconBg: "#F6EEFB",
      iconColor: "#9B59B6",
      chipBg: "rgb(155 89 182 / 0.12)",
      chipText: "#7D4496",
    };
  }
  return {
    id: "herd",
    label: "Herd",
    border: "#4A90D9",
    iconBg: "#EBF3FC",
    iconColor: "#4A90D9",
    chipBg: "rgb(74 144 217 / 0.12)",
    chipText: "#2F6BB0",
  };
}

export function formatHistoryDayLabel(ymd: string): string {
  const [y, m, d] = ymd.split("-").map((part) => Number.parseInt(part, 10));
  const date = new Date(y, m - 1, d);
  return date.toLocaleDateString("en-IN", { weekday: "short", day: "numeric", month: "short", year: "numeric" });
}

export function countHistoryMetrics(events: AnimalHistoryEvent[]): {
  milk: number;
  feed: number;
  herd: number;
  other: number;
} {
  let milk = 0;
  let feed = 0;
  let herd = 0;
  let other = 0;
  for (const event of events) {
    if (event.kind === "MILK") {
      milk += 1;
    } else if (event.kind === "FEED") {
      feed += 1;
    } else if (event.kind === "HERD" || event.kind === "OFFSPRING") {
      herd += 1;
    } else {
      other += 1;
    }
  }
  return { milk, feed, herd, other };
}