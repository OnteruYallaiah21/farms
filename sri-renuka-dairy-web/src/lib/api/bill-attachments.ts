import { backendPath } from "@/lib/api/client";

export function billAttachmentPath(billId: string, fileId: string): string {
  return backendPath(`bills/${billId}/attachments/${fileId}`);
}

export const billReceiptAccept = "image/jpeg,image/png,application/pdf,.jpg,.jpeg,.png,.pdf";