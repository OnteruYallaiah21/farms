import type { RoleName } from "@/lib/api/types";
import { isAdmin, isSupervisor } from "@/lib/auth/permissions";

/** Primary tabs shared by Admin and Supervisor (homepage role copy). */
export const roleWorkspaceTabHrefs = ["/dashboard", "/animals", "/milk-management"] as const;

const workspacePathPrefixes = ["/dashboard", "/animals", "/milk-management"] as const;

/** True on Home, Animals list, Animal 360, and Milk & feed — show workspace tabs only (no nested module grids). */
export function isWorkspacePath(pathname: string): boolean {
  return workspacePathPrefixes.some(
    (prefix) => pathname === prefix || pathname.startsWith(`${prefix}/`),
  );
}

const supervisorSidebarHrefs = new Set<string>(["/dashboard"]);

const alwaysAllowedPrefixes = ["/profile"];

export function homePathForRole(role: RoleName | string | undefined): string {
  if (isAdmin(role)) {
    return "/dashboard";
  }
  if (isSupervisor(role)) {
    return "/dashboard";
  }
  return "/login";
}

export function roleWorkSummary(role: RoleName | string | undefined): string {
  if (isAdmin(role)) {
    return "Register animals on Animal management, watch totals on Home, and approve expenses under Finance.";
  }
  if (isSupervisor(role)) {
    return "Home shows feed, milk collection, milk selling, incident reports, and purchase form. No Animal 360 or admin financial dashboards.";
  }
  return "Sign in to open the work for your role.";
}

export function usesRoleWorkspaceTabs(role: RoleName | string | undefined): boolean {
  return isAdmin(role) || isSupervisor(role);
}

export function canAccessAppPath(role: RoleName | string | undefined, pathname: string): boolean {
  if (!role) {
    return false;
  }
  if (alwaysAllowedPrefixes.some((prefix) => pathname === prefix || pathname.startsWith(`${prefix}/`))) {
    return true;
  }
  if (isSupervisor(role)) {
    if (pathname === "/dashboard" || pathname.startsWith("/dashboard/")) {
      return true;
    }
    if (pathname === "/activities" || pathname.startsWith("/activities/")) {
      return true;
    }
    if (pathname === "/supervisor/milk-sales" || pathname.startsWith("/supervisor/milk-sales/")) {
      return true;
    }
    if (pathname === "/supervisor/milk" || pathname.startsWith("/supervisor/milk/")) {
      return true;
    }
    if (pathname === "/supervisor/feed" || pathname.startsWith("/supervisor/feed/")) {
      return true;
    }
    if (pathname === "/supervisor/reports" || pathname.startsWith("/supervisor/reports/")) {
      return true;
    }
    if (pathname === "/inventory" || pathname.startsWith("/inventory/")) {
      return true;
    }
    return false;
  }
  if (isAdmin(role)) {
    const blocked = pathname === "/daily-reports" || pathname.startsWith("/daily-reports/");
    return !blocked;
  }
  return false;
}

export function isSupervisorSidebarHref(href: string): boolean {
  return supervisorSidebarHrefs.has(href);
}

/** @deprecated use isSupervisorSidebarHref */
export function isOperatorSidebarHref(href: string): boolean {
  return isSupervisorSidebarHref(href);
}