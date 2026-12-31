import { apiBaseUrl } from "@/lib/config";
import { ApiError, isApiErrorBody } from "@/lib/api/errors";
import type { ApiSuccess, TokenPair } from "@/lib/api/types";
import { getAccessToken, getRefreshToken } from "@/lib/auth/session";
import { clearSessionCookies, setSessionCookies } from "@/lib/auth/tokens";

type ApiResult<T> = {
  status: number;
  body: ApiSuccess<T> | null;
};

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

export async function apiRequest<T>(
  path: string,
  init: RequestInit = {},
  accessToken?: string,
): Promise<ApiResult<T>> {
  const headers = new Headers(init.headers);
  if (!headers.has("Content-Type") && init.body && !(init.body instanceof FormData)) {
    headers.set("Content-Type", "application/json");
  }
  if (accessToken) {
    headers.set("Authorization", `Bearer ${accessToken}`);
  }

  const response = await fetch(`${apiBaseUrl()}${path}`, {
    ...init,
    headers,
    cache: "no-store",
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

  return {
    status: response.status,
    body: payload as ApiSuccess<T>,
  };
}

async function refreshSession(): Promise<string | undefined> {
  const refreshToken = await getRefreshToken();
  if (!refreshToken) {
    await clearSessionCookies();
    return undefined;
  }

  try {
    const result = await apiRequest<TokenPair>("/api/v1/auth/refresh", {
      method: "POST",
      body: JSON.stringify({ refresh_token: refreshToken }),
    });
    if (!result.body?.data) {
      await clearSessionCookies();
      return undefined;
    }
    await setSessionCookies(result.body.data);
    return result.body.data.access_token;
  } catch {
    await clearSessionCookies();
    return undefined;
  }
}

export async function authorizedRequest<T>(
  path: string,
  init: RequestInit = {},
): Promise<ApiResult<T>> {
  const accessToken = await getAccessToken();
  try {
    return await apiRequest<T>(path, init, accessToken);
  } catch (error) {
    if (!(error instanceof ApiError) || error.status !== 401) {
      throw error;
    }
    const nextToken = await refreshSession();
    if (!nextToken) {
      throw error;
    }
    return apiRequest<T>(path, init, nextToken);
  }
}

export async function authorizedBinary(
  path: string,
): Promise<{ status: number; body: ArrayBuffer; contentType: string; contentDisposition: string | null }> {
  const request = async (accessToken?: string) => {
    const headers = new Headers();
    if (accessToken) {
      headers.set("Authorization", `Bearer ${accessToken}`);
    }
    const response = await fetch(`${apiBaseUrl()}${path}`, {
      method: "GET",
      headers,
      cache: "no-store",
    });
    if (!response.ok) {
      const payload = await parseJson(response);
      throw new ApiError(
        response.status,
        isApiErrorBody(payload) ? payload : null,
        "The request could not be completed",
      );
    }
    return {
      status: response.status,
      body: await response.arrayBuffer(),
      contentType: response.headers.get("Content-Type") || "application/octet-stream",
      contentDisposition: response.headers.get("Content-Disposition"),
    };
  };

  const accessToken = await getAccessToken();
  try {
    return await request(accessToken);
  } catch (error) {
    if (!(error instanceof ApiError) || error.status !== 401) {
      throw error;
    }
    const nextToken = await refreshSession();
    if (!nextToken) {
      throw error;
    }
    return request(nextToken);
  }
}
