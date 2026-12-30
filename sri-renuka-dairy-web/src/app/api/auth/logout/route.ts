import { NextResponse } from "next/server";

import { apiRequest } from "@/lib/api/server";
import { getRefreshToken } from "@/lib/auth/session";
import { clearSessionCookies } from "@/lib/auth/tokens";

export async function POST() {
  const refreshToken = await getRefreshToken();
  if (refreshToken) {
    try {
      await apiRequest("/api/v1/auth/logout", {
        method: "POST",
        body: JSON.stringify({ refresh_token: refreshToken }),
      });
    } catch {
      // Clear local session even if the API revoke call fails.
    }
  }
  await clearSessionCookies();
  return NextResponse.json({
    success: true,
    message: "Logout successful",
    data: { revoked: true },
    request_id: "",
  });
}
