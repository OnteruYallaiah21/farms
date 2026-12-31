import { NextResponse } from "next/server";

import { isBackendProxyBinaryPath, isBackendProxyPathAllowed } from "@/lib/api/backend-allowlist";
import { ApiError } from "@/lib/api/errors";
import { authorizedBinary, authorizedRequest } from "@/lib/api/server";

async function proxy(
  request: Request,
  context: { params: Promise<{ path: string[] }> },
  method: string,
) {
  const { path } = await context.params;
  const joined = path.join("/");
  if (!isBackendProxyPathAllowed(joined)) {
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
    if (method === "GET" && isBackendProxyBinaryPath(joined)) {
      const result = await authorizedBinary(`/api/v1/${joined}${search}`);
      const headers: Record<string, string> = {
        "Content-Type": result.contentType,
        "Cache-Control": "private, no-store",
      };
      if (result.contentDisposition) {
        headers["Content-Disposition"] = result.contentDisposition;
      }
      return new NextResponse(result.body, {
        status: result.status,
        headers,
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
    const message =
      error instanceof Error && error.message.trim()
        ? error.message
        : "The request could not be completed";
    return NextResponse.json(
      {
        success: false,
        error: { code: "REQUEST_FAILED", message },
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
