import type { LucideIcon } from "lucide-react";

import { chartColors } from "@/lib/reports/chart-colors";

export type IconColorPair = {
  bg: string;
  fg: string;
};

/** Sidebar and module tile icon colours — aligned with chart brand palette. */
export const moduleIconColors = {
  home: { bg: "#E6F4FF", fg: chartColors.sales },
  animals: { bg: "#E8F5F3", fg: chartColors.buffalo },
  milk: { bg: "#E6F9F7", fg: chartColors.milk },
  feed: { bg: "#FFF4E0", fg: chartColors.feed },
  health: { bg: "#F3E8FF", fg: chartColors.medical },
  inventory: { bg: "#EDE9FE", fg: chartColors.supply },
  finance: { bg: "#FFE8E5", fg: chartColors.expense },
  reports: { bg: "#E6F4FF", fg: chartColors.cattle },
  settings: { bg: "#F4F7F8", fg: chartColors.maintenance },
  cattle: { bg: "#E6F0FA", fg: chartColors.cattle },
  buffalo: { bg: "#E8F5F3", fg: chartColors.buffalo },
} as const satisfies Record<string, IconColorPair>;

const hrefColors: Record<string, IconColorPair> = {
  "/dashboard": moduleIconColors.home,
  "/animals": moduleIconColors.animals,
  "/milk-management": moduleIconColors.milk,
  "/health": moduleIconColors.health,
  "/inventory": moduleIconColors.inventory,
  "/finance": moduleIconColors.finance,
  "/daily-reports": moduleIconColors.reports,
  "/settings": moduleIconColors.settings,
};

export function navIconColorsForHref(href: string): IconColorPair {
  const base = href.split("?")[0];
  return hrefColors[base] ?? moduleIconColors.home;
}

export type ColoredIconProps = {
  icon: LucideIcon;
  colors: IconColorPair;
  size?: number;
  className?: string;
  rounded?: "full" | "2xl";
};
