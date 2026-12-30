export const ACCESS_COOKIE = "srd_access";
export const REFRESH_COOKIE = "srd_refresh";

export function sessionCookieOptions(maxAge: number) {
  return {
    httpOnly: true,
    sameSite: "lax" as const,
    secure: process.env.NODE_ENV === "production",
    path: "/",
    maxAge,
  };
}

export const REFRESH_MAX_AGE = 7 * 24 * 60 * 60;
