import type { LucideIcon } from "lucide-react";
import {
  Archive,
  CalendarCheck,
  ClipboardList,
  HeartPulse,
  LayoutDashboard,
  Milk,
  Package,
  PawPrint,
  Receipt,
  Settings,
  Users,
  Wallet,
} from "lucide-react";

import type { RoleName } from "@/lib/api/types";
import { isAdmin, isSupervisor } from "@/lib/auth/permissions";
import { isSupervisorSidebarHref } from "@/lib/navigation/role-workspace";

export type SpecNavItem = {
  href: string;
  label: string;
  icon: LucideIcon;
  hint: string;
  adminOnly?: boolean;
  supervisorOnly?: boolean;
  /** Shown to admin for read-only review (e.g. supervisor uploads). */
  adminReview?: boolean;
};

export const specNavigation: SpecNavItem[] = [
  {
    href: "/dashboard",
    label: "Home",
    icon: LayoutDashboard,
    hint: "Charts, animal counts, milk today, and totals",
  },
  {
    href: "/animals",
    label: "Animal management",
    icon: PawPrint,
    hint: "Animal list, full history, and registration",
  },
  {
    href: "/activities",
    label: "Daily work",
    icon: ClipboardList,
    hint: "Milk, feed, and incident reports — supervisors enter data; admin reviews photos read-only",
    supervisorOnly: true,
    adminReview: true,
  },
  {
    href: "/milk-management",
    label: "Milk & feed management",
    icon: Milk,
    hint: "Milk production and fodder or care observations",
  },
  {
    href: "/health",
    label: "Health management",
    icon: HeartPulse,
    hint: "Health holds, treatments, and incident queue",
    adminOnly: true,
  },
  {
    href: "/inventory",
    label: "Purchase reports",
    icon: Package,
    hint: "Submit operating bills with receipts (admin approves)",
  },
  {
    href: "/finance",
    label: "Expenses and finance",
    icon: Wallet,
    hint: "Payments, approvals, milk sales, and customers",
    adminOnly: true,
  },
  {
    href: "/daily-reports",
    label: "Daily reports",
    icon: CalendarCheck,
    hint: "End-of-day supervisor summary",
    supervisorOnly: true,
  },
  {
    href: "/settings",
    label: "Users and settings",
    icon: Settings,
    hint: "Accounts, roles, and audit history",
    adminOnly: true,
  },
];

/** Legacy deep links still used inside modules */
export const legacyActivityHref = "/activities";

export function visibleSpecNavigation(role: RoleName | string | undefined): SpecNavItem[] {
  if (!role) {
    return [];
  }
  if (isSupervisor(role)) {
    return specNavigation
      .filter((item) => isSupervisorSidebarHref(item.href) && !item.adminOnly)
      .map((item) =>
        item.href === "/dashboard"
          ? { ...item, hint: "Feed, milk, incident reports, and purchase form — four tiles" }
          : item,
      );
  }
  if (isAdmin(role)) {
    return specNavigation
      .filter((item) => !item.supervisorOnly || item.adminReview)
      .map((item) =>
        item.href === "/activities"
          ? {
              ...item,
              hint: "Review supervisor milk, feed, and incident photos (read-only). Open Incident reports tab for images.",
            }
          : item,
      );
  }
  return [];
}

export function isNavActive(pathname: string, href: string): boolean {
  if (href === "/dashboard" || href === "/activities") {
    return pathname === href;
  }
  return pathname === href || pathname.startsWith(`${href}/`);
}

export function roleDisplayName(role: RoleName | string | undefined): string {
  if (role === "ADMIN") {
    return "Admin";
  }
  if (role === "OPERATOR" || role === "WORKER") {
    return "Supervisor";
  }
  return role ?? "";
}

/** Admin-only workspace shortcuts inside settings */
export const settingsLinks = [
  { href: "/users", label: "Users", icon: Users },
  { href: "/roles", label: "Roles", icon: ClipboardList },
  { href: "/audit", label: "Audit history", icon: Receipt },
  { href: "/settings/data-archive", label: "Data archive", icon: Archive },
  { href: "/settings/test-data", label: "Test data and views", icon: ClipboardList },
] as const;