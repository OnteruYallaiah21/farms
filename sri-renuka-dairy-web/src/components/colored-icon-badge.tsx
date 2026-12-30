import type { LucideIcon } from "lucide-react";

import type { ColoredIconProps, IconColorPair } from "@/lib/navigation/nav-icon-colors";
import { navIconColorsForHref } from "@/lib/navigation/nav-icon-colors";

export function ColoredIconBadge({
  icon: Icon,
  colors,
  size = 18,
  className = "",
  rounded = "2xl",
}: ColoredIconProps) {
  const radius = rounded === "full" ? "rounded-full" : "rounded-2xl";
  return (
    <span
      className={`inline-flex shrink-0 items-center justify-center ${radius} ${className}`}
      style={{ backgroundColor: colors.bg, color: colors.fg }}
      aria-hidden="true"
    >
      <Icon size={size} strokeWidth={2.25} />
    </span>
  );
}

export function ColoredNavIcon({
  href,
  icon: Icon,
  size = 16,
  boxClassName = "h-9 w-9",
}: {
  href: string;
  icon: LucideIcon;
  size?: number;
  boxClassName?: string;
}) {
  const colors = navIconColorsForHref(href);
  return <ColoredIconBadge icon={Icon} colors={colors} size={size} className={boxClassName} />;
}

export function PageTitleWithIcon({
  title,
  description,
  icon: Icon,
  colors,
}: {
  title: string;
  description?: string;
  icon: LucideIcon;
  colors: IconColorPair;
}) {
  return (
    <div className="flex items-start gap-3">
      <ColoredIconBadge icon={Icon} colors={colors} size={22} className="h-12 w-12" />
      <div className="min-w-0">
        <h1 className="page-title">{title}</h1>
        {description ? <p className="mt-2 max-w-3xl text-sm leading-6 text-[#63666A]">{description}</p> : null}
      </div>
    </div>
  );
}