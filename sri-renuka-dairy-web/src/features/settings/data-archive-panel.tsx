"use client";

import { Archive } from "lucide-react";
import { useState } from "react";

import { ApiError } from "@/lib/api/errors";

function filenameFromDisposition(header: string | null): string {
  if (!header) {
    return "sri-renuka-dairy_archive.tar.gz";
  }
  const match = header.match(/filename="([^"]+)"/i);
  return match?.[1] ?? "sri-renuka-dairy_archive.tar.gz";
}

export function DataArchivePanel() {
  const [loading, setLoading] = useState(false);
  const [message, setMessage] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  async function downloadArchive() {
    setLoading(true);
    setMessage(null);
    setError(null);
    try {
      const response = await fetch("/api/backend/admin/data-archive", {
        method: "GET",
        credentials: "include",
      });
      if (!response.ok) {
        let detail = "Could not create archive.";
        try {
          const payload = (await response.json()) as {
            error?: { message?: string };
          };
          if (payload.error?.message) {
            detail = payload.error.message;
          }
        } catch {
          /* binary or empty body */
        }
        throw new Error(detail);
      }
      const blob = await response.blob();
      const filename = filenameFromDisposition(response.headers.get("Content-Disposition"));
      const url = URL.createObjectURL(blob);
      const anchor = document.createElement("a");
      anchor.href = url;
      anchor.download = filename;
      anchor.click();
      URL.revokeObjectURL(url);
      setMessage(`Download started: ${filename}`);
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message);
      } else if (err instanceof Error) {
        setError(err.message);
      } else {
        setError("Could not download archive.");
      }
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="surface-card max-w-2xl rounded-[1.6rem] p-6 sm:p-8">
      <div className="flex items-start gap-4">
        <span className="inline-flex h-12 w-12 shrink-0 items-center justify-center rounded-full bg-[#F4F7F8] text-[#00B2A9]">
          <Archive size={22} aria-hidden="true" />
        </span>
        <div className="min-w-0 flex-1 space-y-4">
          <div>
            <h2 className="text-lg font-semibold text-[#00313C]">Data archive</h2>
            <p className="mt-2 text-sm leading-relaxed text-[#5c6b73]">
              Download a snapshot of your farm database (SQL dump, table counts, and manifest). Only
              admins can create archives. Receipt and image uploads are not included here — use{" "}
              <code className="rounded bg-[#F4F7F8] px-1.5 py-0.5 text-xs">make archive-snapshot</code>{" "}
              on the server for a full copy with uploads.
            </p>
          </div>
          <button
            type="button"
            className="btn-brand inline-flex items-center gap-2 rounded-full px-5 py-2.5 text-sm font-medium disabled:opacity-60"
            disabled={loading}
            onClick={() => void downloadArchive()}
          >
            <Archive size={16} aria-hidden="true" />
            {loading ? "Preparing archive…" : "Download archive"}
          </button>
          {message ? (
            <p className="text-sm text-[#007a70]" role="status">
              {message}
            </p>
          ) : null}
          {error ? (
            <p className="text-sm text-red-700" role="alert">
              {error}
            </p>
          ) : null}
        </div>
      </div>
    </div>
  );
}