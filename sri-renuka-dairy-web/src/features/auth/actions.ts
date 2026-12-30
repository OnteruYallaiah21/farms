"use server";

import { redirect } from "next/navigation";
import { z } from "zod";

import { apiRequest } from "@/lib/api/server";
import { ApiError } from "@/lib/api/errors";
import type { TokenPair } from "@/lib/api/types";
import { setSessionCookies } from "@/lib/auth/tokens";
import { homePathForRole } from "@/lib/navigation/role-workspace";

const loginSchema = z.object({
  email: z.string().trim().email().max(254),
  password: z.string().min(8).max(72),
});

export async function loginAction(formData: FormData): Promise<{ error: string } | never> {
  const parsed = loginSchema.safeParse({
    email: formData.get("email"),
    password: formData.get("password"),
  });
  if (!parsed.success) {
    return { error: "Email or password is invalid" };
  }

  try {
    const result = await apiRequest<TokenPair>("/api/v1/auth/login", {
      method: "POST",
      body: JSON.stringify({ email: parsed.data.email, password: parsed.data.password }),
    });
    if (!result.body?.data) {
      return { error: "Sign-in could not be completed" };
    }
    await setSessionCookies(result.body.data);
    const user = result.body.data.user;
    if (user?.must_change_password) {
      redirect("/set-password");
    }
    redirect(homePathForRole(user?.role));
  } catch (error) {
    return {
      error: error instanceof ApiError ? error.message : "Sign-in could not be completed",
    };
  }
}
