import { ApiError, isApiErrorBody } from "@/lib/api/errors";
import type { ApiSuccess } from "@/lib/api/types";

async function parseJson(response: Response): Promise<unknown> {
  const text = await response.text();
  if (!text) {
    return null;
  }
  try {
    return JSON.parse(text) as unknown;
  } catch {
    return null;
  }
}

export async function clientRequest<T>(
  path: string,
  init: RequestInit = {},
): Promise<ApiSuccess<T>> {
  const headers = new Headers(init.headers);
  if (!headers.has("Content-Type") && init.body && !(init.body instanceof FormData)) {
    headers.set("Content-Type", "application/json");
  }

  const response = await fetch(path, {
    ...init,
    headers,
    credentials: "same-origin",
  });
  const payload = await parseJson(response);

  if (!response.ok) {
    const fallback =
      response.status === 404
        ? "That resource was not found on the server (HTTP 404)."
        : `Request failed (HTTP ${response.status}).`;
    throw new ApiError(
      response.status,
      isApiErrorBody(payload) ? payload : null,
      fallback,
    );
  }

  return payload as ApiSuccess<T>;
}

export function backendPath(path: string): string {
  return `/api/backend/${path.replace(/^\//, "")}`;
}

export function withIdempotencyKey(key: string, init: RequestInit = {}): RequestInit {
  const headers = new Headers(init.headers);
  headers.set("Idempotency-Key", key);
  return { ...init, headers };
}

export function nextIdempotencyKey(): string {
  return crypto.randomUUID();
}
