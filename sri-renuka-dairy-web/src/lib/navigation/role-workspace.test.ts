import { describe, expect, it } from "vitest";

import { roleDisplayName, visibleSpecNavigation } from "@/lib/navigation/spec-navigation";
import {
  canAccessAppPath,
  homePathForRole,
  roleWorkSummary,
  usesRoleWorkspaceTabs,
} from "@/lib/navigation/role-workspace";

describe("PDF two-role model — Admin + Supervisor", () => {
  it("only Admin and Supervisor labels exist in UI", () => {
    expect(roleDisplayName("ADMIN")).toBe("Admin");
    expect(roleDisplayName("OPERATOR")).toBe("Supervisor");
    expect(roleDisplayName("WORKER")).toBe("Supervisor");
  });

  it("Admin home and full admin sidebar", () => {
    expect(homePathForRole("ADMIN")).toBe("/dashboard");
    const links = visibleSpecNavigation("ADMIN").map((item) => item.href);
    expect(links).toContain("/finance");
    expect(links).not.toContain("/daily-reports");
    expect(links).toContain("/dashboard");
    expect(links).toContain("/animals");
    expect(links).toContain("/milk-management");
    expect(links).toContain("/activities");
    expect(links).not.toContain("/milk-entry");
    expect(links).not.toContain("/daily-activity");
    expect(links).not.toContain("/reports");
  });

  it("Supervisor (OPERATOR) sees operational sidebar only", () => {
    expect(homePathForRole("OPERATOR")).toBe("/dashboard");
    const links = visibleSpecNavigation("OPERATOR").map((item) => item.href);
    expect(links).toEqual(["/dashboard"]);
    expect(canAccessAppPath("OPERATOR", "/dashboard")).toBe(true);
    expect(canAccessAppPath("OPERATOR", "/inventory")).toBe(true);
    expect(canAccessAppPath("OPERATOR", "/supervisor/reports")).toBe(true);
    expect(canAccessAppPath("OPERATOR", "/supervisor/milk-sales")).toBe(true);
    expect(canAccessAppPath("OPERATOR", "/activities")).toBe(true);
    expect(links).not.toContain("/animals");
    expect(canAccessAppPath("OPERATOR", "/milk-management")).toBe(false);
    expect(canAccessAppPath("OPERATOR", "/animals")).toBe(false);
    expect(canAccessAppPath("OPERATOR", "/animals/11111111-1111-1111-1111-111111111111")).toBe(false);
    expect(usesRoleWorkspaceTabs("OPERATOR")).toBe(true);
    expect(canAccessAppPath("OPERATOR", "/finance")).toBe(false);
  });

  it("legacy WORKER API code uses Supervisor workspace in UI", () => {
    expect(homePathForRole("WORKER")).toBe("/dashboard");
    const links = visibleSpecNavigation("WORKER").map((item) => item.href);
    expect(links).toEqual(["/dashboard"]);
    expect(roleWorkSummary("WORKER")).toMatch(/milk selling/);
  });

  it("homepage role copy", () => {
    expect(roleWorkSummary("ADMIN")).toMatch(/approve/i);
    expect(roleWorkSummary("OPERATOR")).toMatch(/milk selling/);
  });
});