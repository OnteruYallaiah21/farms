import type { RoleName } from "@/lib/api/types";

export function isAdmin(role: RoleName | string | undefined): boolean {
  return role === "ADMIN";
}

/** API role code for the PDF “Supervisor” role. */
export function isOperator(role: RoleName | string | undefined): boolean {
  return role === "OPERATOR";
}

/** Legacy API role; UI treats this the same as Supervisor (`OPERATOR`). */
export function isWorker(role: RoleName | string | undefined): boolean {
  return role === "WORKER";
}

/** PDF spec: Admin + Supervisor only — both supervisor codes share the same workspace. */
export function isSupervisor(role: RoleName | string | undefined): boolean {
  return role === "OPERATOR" || role === "WORKER";
}
