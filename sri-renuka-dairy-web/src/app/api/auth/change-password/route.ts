import { NextResponse } from "next/server";
import { z } from "zod";

import { authorizedRequest } from "@/lib/api/server";
import { ApiError } from "@/lib/api/errors";
import type { User } from "@/lib/api/types";

const schema = z.object({
  current_password: z.string().min(8).max(72),
  new_password: z.string().min(8).max(72),
});

export async function POST(request: Request) {
  let payload: unknown;
  try {
    payload = await request.json();
  } catch {
    return NextResponse.json(
      {
        success: false,
        error: { code: "VALIDATION_FAILED", message: "Request body is invalid" },
        request_id: "",
      },
      { status: 422 },
    );
  }

  const parsed = schema.safeParse(payload);
  if (!parsed.success) {
    return NextResponse.json(
      {
        success: false,
        error: { code: "VALIDATION_FAILED", message: "Check your current and new passwords" },
        request_id: "",
      },
      { status: 422 },
    );
  }

  if (parsed.data.current_password === parsed.data.new_password) {
    return NextResponse.json(
      {
        success: false,
        error: { code: "VALIDATION_FAILED", message: "New password must be different" },
        request_id: "",
      },
      { status: 422 },
    );
  }

  try {
    const result = await authorizedRequest<User>("/api/v1/auth/change-password", {
      method: "POST",
      body: JSON.stringify(parsed.data),
    });
    return NextResponse.json({
      success: true,
      message: "Password updated",
      data: result.body?.data,
      request_id: result.body?.request_id ?? "",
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
        error: { code: "REQUEST_FAILED", message: "Password could not be updated" },
        request_id: "",
      },
      { status: 502 },
    );
  }
}