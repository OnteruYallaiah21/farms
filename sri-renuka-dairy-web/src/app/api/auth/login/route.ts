import { NextResponse } from "next/server";
import { z } from "zod";

import { apiRequest } from "@/lib/api/server";
import { ApiError } from "@/lib/api/errors";
import type { TokenPair } from "@/lib/api/types";
import { setSessionCookies } from "@/lib/auth/tokens";

const passwordField = z.string().trim().min(8).max(72);

const loginSchema = z.object({
  email: z.string().trim().email().max(254),
  password: passwordField,
});

const loginBodySchema = loginSchema.or(
  z.object({
    username: z.string().trim().min(3).max(254),
    password: passwordField,
  }),
);

export async function POST(request: Request) {
  const raw = await request.text();
  if (!raw.trim()) {
    return NextResponse.json(
      {
        success: false,
        error: { code: "VALIDATION_FAILED", message: "Email and password are required" },
        request_id: "",
      },
      { status: 422 },
    );
  }

  let payload: unknown;
  try {
    payload = JSON.parse(raw) as unknown;
  } catch {
    return NextResponse.json(
      {
        success: false,
        error: { code: "VALIDATION_FAILED", message: "Email and password must be sent as JSON" },
        request_id: "",
      },
      { status: 422 },
    );
  }

  const parsed = loginBodySchema.safeParse(payload);
  if (!parsed.success) {
    return NextResponse.json(
      {
        success: false,
        error: { code: "VALIDATION_FAILED", message: "Email or password is invalid" },
        request_id: "",
      },
      { status: 422 },
    );
  }

  try {
    const loginId =
      "email" in parsed.data ? parsed.data.email.trim() : parsed.data.username.trim();
    // API login accepts farm email via `username` (GetByLogin); avoids unknown-field errors on older binaries.
    const result = await apiRequest<TokenPair>("/api/v1/auth/login", {
      method: "POST",
      body: JSON.stringify({
        email: "email" in parsed.data ? loginId : undefined,
        username: "email" in parsed.data ? undefined : loginId,
        password: parsed.data.password,
      }),
    });
    if (!result.body?.data) {
      return NextResponse.json(
        {
          success: false,
          error: { code: "REQUEST_FAILED", message: "Login could not be completed" },
          request_id: "",
        },
        { status: 502 },
      );
    }
    await setSessionCookies(result.body.data);
    return NextResponse.json({
      success: true,
      message: "Login successful",
      data: result.body.data.user,
      request_id: result.body.request_id,
    });
  } catch (error) {
    if (error instanceof ApiError) {
      return NextResponse.json(
        {
          success: false,
          error: { code: error.code, message: error.message, details: error.details },
          request_id: "",
        },
        { status: error.status },
      );
    }
    return NextResponse.json(
      {
        success: false,
        error: { code: "REQUEST_FAILED", message: "Login could not be completed" },
        request_id: "",
      },
      { status: 502 },
    );
  }
}
