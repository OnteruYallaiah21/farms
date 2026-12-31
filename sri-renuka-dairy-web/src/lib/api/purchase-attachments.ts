import { backendPath } from "@/lib/api/client";

export const purchaseBillAccept =
  "image/jpeg,image/png,application/pdf,text/plain,application/vnd.openxmlformats-officedocument.wordprocessingml.document,.jpg,.jpeg,.png,.pdf,.txt,.docx";

export function purchaseAttachmentPath(animalId: string, fileId: string): string {
  return backendPath(`animals/${animalId}/purchase/attachments/${fileId}`);
}