import { NextResponse } from "next/server";

import { ApiError } from "@/lib/api/errors";
import { authorizedBinary, authorizedRequest } from "@/lib/api/server";

const ALLOWED_PATHS = [
  /^auth\/me$/,
  /^auth\/change-password$/,
  /^farms$/,
  /^farms\/[0-9a-fA-F-]{36}$/,
  /^users$/,
  /^users\/[0-9a-fA-F-]{36}$/,
  /^roles$/,
  /^permissions$/,
  /^audit-logs$/,
  /^sheds$/,
  /^animals$/,
  /^animals\/[0-9a-fA-F-]{36}$/,
  /^animals\/[0-9a-fA-F-]{36}\/history$/,
  /^animals\/[0-9a-fA-F-]{36}\/purchase$/,
  /^animals\/[0-9a-fA-F-]{36}\/status$/,
  /^reports\/overview$/,
  /^reports\/analytics$/,
  /^reports\/milk-yield$/,
  /^reports\/feed-yield$/,
  /^reports\/chart-visuals$/,
  /^reports\/milk-yield-visual$/,
  /^financial-entries$/,
  /^bills$/,
  /^bills\/[0-9a-fA-F-]{36}$/,
  /^bills\/[0-9a-fA-F-]{36}\/decisions$/,
  /^bills\/[0-9a-fA-F-]{36}\/attachments$/,
  /^bills\/[0-9a-fA-F-]{36}\/submit$/,
  /^bills\/[0-9a-fA-F-]{36}\/attachments\/[0-9a-fA-F-]{36}$/,
  /^animal-change-requests$/,
  /^animal-change-requests\/[0-9a-fA-F-]{36}$/,
  /^animal-change-requests\/[0-9a-fA-F-]{36}\/decisions$/,
  /^daily-activities$/,
  /^milk-entries$/,
  /^milk-entries\/starts$/,
  /^feed-entries$/,
  /^milk-customers$/,
  /^milk-sales$/,
  /^milk-sales\/[0-9a-fA-F-]{36}$/,
  /^herd-reports$/,
  /^herd-reports\/[0-9a-fA-F-]{36}\/image$/,
];

function isAllowed(path: string): boolean {
  return ALLOWED_PATHS.some((pattern) => pattern.test(path));
}

function isBinaryPath(path: string): boolean {
  return (
    /^herd-reports\/[0-9a-fA-F-]{36}\/image$/.test(path) ||
    /^bills\/[0-9a-fA-F-]{36}\/attachments\/[0-9a-fA-F-]{36}$/.test(path)
  );
}

async function proxy(
  request: Request,
  context: { params: Promise<{ path: string[] }> },
  method: string,
) {
  const { path } = await context.params;
  const joined = path.join("/");
  if (!isAllowed(joined)) {
    return NextResponse.json(
      {
        success: false,
        error: { code: "NOT_FOUND", message: "Resource not found" },
        request_id: "",
      },
      { status: 404 },
    );
  }

  const url = new URL(request.url);
  const search = url.search;

  try {
    if (method === "GET" && isBinaryPath(joined)) {
      const result = await authorizedBinary(`/api/v1/${joined}${search}`);
      return new NextResponse(result.body, {
        status: result.status,
        headers: {
          "Content-Type": result.contentType,
          "Cache-Control": "private, max-age=60",
        },
      });
    }

    const contentType = request.headers.get("content-type") ?? "";
    const headers = new Headers();
    const idempotencyKey = request.headers.get("Idempotency-Key");
    if (idempotencyKey) {
      headers.set("Idempotency-Key", idempotencyKey);
    }

    let body: BodyInit | undefined;
    if (method !== "GET") {
      if (contentType.includes("multipart/form-data")) {
        body = await request.formData();
        // Let fetch set the multipart boundary.
      } else {
        const text = await request.text();
        body = text || undefined;
      }
    }

    const result = await authorizedRequest(`/api/v1/${joined}${search}`, {
      method,
      body,
      headers,
    });
    return NextResponse.json(result.body, { status: result.status });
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
        error: { code: "REQUEST_FAILED", message: "The request could not be completed" },
        request_id: "",
      },
      { status: 502 },
    );
  }
}

export async function GET(
  request: Request,
  context: { params: Promise<{ path: string[] }> },
) {
  return proxy(request, context, "GET");
}

export async function POST(
  request: Request,
  context: { params: Promise<{ path: string[] }> },
) {
  return proxy(request, context, "POST");
}

export async function PATCH(
  request: Request,
  context: { params: Promise<{ path: string[] }> },
) {
  return proxy(request, context, "PATCH");
}
