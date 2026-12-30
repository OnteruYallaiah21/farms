"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

import { ColoredIconBadge } from "@/components/colored-icon-badge";
import type { RoleName } from "@/lib/api/types";
import { navIconColorsForHref } from "@/lib/navigation/nav-icon-colors";
import { isNavActive, visibleSpecNavigation } from "@/lib/navigation/spec-navigation";

type ModuleDiscoveryGridProps = {
  role: RoleName | string | undefined;
  /** Hide the current page tile (useful when embedded on a module page). */
  hideCurrent?: boolean;
  title?: string;
};

export function ModuleDiscoveryGrid({
  role,
  hideCurrent = false,
  title = "Farm modules",
}: ModuleDiscoveryGridProps) {
  const pathname = usePathname();
  const items = visibleSpecNavigation(role).filter((item) => {
    if (!hideCurrent) {
      return true;
    }
    return !isNavActive(pathname, item.href);
  });

  if (items.length === 0) {
    return null;
  }

  return (
    <section id="farm-modules" className="space-y-3 scroll-mt-6" aria-labelledby="farm-modules-heading">
      <h2 id="farm-modules-heading" className="font-serif text-2xl text-[#00313C]">
        {title}
      </h2>
      <p className="text-sm text-[#63666A]">Open any area of the farm from here — same as the side menu.</p>
      <ul className="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
        {items.map((item) => {
          const Icon = item.icon;
          const active = isNavActive(pathname, item.href);
          return (
            <li key={item.href}>
              <Link
                href={item.href}
                className={`surface-card flex h-full gap-3 rounded-[1.4rem] p-4 transition hover:border-[#00B2A9] ${
                  active ? "border-[#00B2A9] ring-1 ring-[#00B2A9]/30" : ""
                }`}
                aria-current={active ? "page" : undefined}
              >
                <ColoredIconBadge
                  icon={Icon}
                  colors={navIconColorsForHref(item.href)}
                  size={20}
                  className="h-11 w-11"
                />
                <span className="min-w-0">
                  <span className="block font-medium text-[#00313C]">{item.label}</span>
                  <span className="mt-1 block text-sm leading-snug text-[#63666A]">{item.hint}</span>
                </span>
              </Link>
            </li>
          );
        })}
      </ul>
    </section>
  );
}