import { authorizedRequest } from "@/lib/api/server";
import type { User } from "@/lib/api/types";

export async function fetchCurrentUser(): Promise<User | null> {
  try {
    const result = await authorizedRequest<User>("/api/v1/auth/me", { method: "GET" });
    return result.body?.data ?? null;
  } catch {
    return null;
  }
}