"use client";

import { ExternalLink } from "lucide-react";

import { ReportPhoto } from "@/components/report-photo";
import { billAttachmentPath } from "@/lib/api/bill-attachments";
import type { BillAttachment } from "@/lib/api/types";

export function BillAttachmentPreview({
  billId,
  file,
  variant = "full",
}: {
  billId: string;
  file: BillAttachment;
  /** link = filename only (for small edit popups) */
  variant?: "full" | "link";
}) {
  const href = billAttachmentPath(billId, file.id);
  const isImage = file.media_type.startsWith("image/");
  const isPdf = file.media_type === "application/pdf" || file.name.toLowerCase().endsWith(".pdf");

  if (variant === "link") {
    return (
      <a
        href={href}
        target="_blank"
        rel="noopener noreferrer"
        className="link-contact inline-flex max-w-full items-center gap-1 truncate text-xs underline"
        title={file.name}
      >
        <ExternalLink size={12} aria-hidden className="shrink-0" />
        <span className="truncate">{file.name}</span>
      </a>
    );
  }

  return (
    <div className="space-y-2">
      {isImage ? (
        <a href={href} target="_blank" rel="noopener noreferrer" className="block max-w-md">
          <ReportPhoto src={href} alt={`Bill receipt ${file.name}`} />
        </a>
      ) : null}
      {isPdf ? (
        <div className="max-w-2xl overflow-hidden rounded-2xl border border-[rgb(136_139_141_/_0.3)] bg-white">
          <iframe
            title={`PDF receipt ${file.name}`}
            src={href}
            className="h-[min(70vh,28rem)] w-full"
          />
        </div>
      ) : null}
      <a
        href={href}
        target="_blank"
        rel="noopener noreferrer"
        className="link-contact inline-flex items-center gap-1 text-sm underline"
      >
        <ExternalLink size={14} aria-hidden="true" />
        {isPdf ? "Open PDF in new tab" : isImage ? "Open full image" : file.name}
      </a>
    </div>
  );
}