"use client";

import { ExternalLink } from "lucide-react";

import { billAttachmentPath } from "@/lib/api/bill-attachments";
import type { BillAttachment } from "@/lib/api/types";

export function BillReceiptLinks({ billId, attachments }: { billId: string; attachments?: BillAttachment[] }) {
  const items = attachments ?? [];
  if (items.length === 0) {
    return <span className="text-[#63666A]">—</span>;
  }
  return (
    <span className="flex flex-col gap-1">
      {items.map((file) => (
        <a
          key={file.id}
          href={billAttachmentPath(billId, file.id)}
          target="_blank"
          rel="noopener noreferrer"
          className="link-contact inline-flex items-center gap-1 underline"
        >
          <ExternalLink size={14} aria-hidden="true" />
          {file.name}
        </a>
      ))}
    </span>
  );
}