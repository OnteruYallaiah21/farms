"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Send } from "lucide-react";
import { useEffect, useId, useRef, useState } from "react";

import { ActionButton } from "@/components/action-button";
import {
  EditModalField,
  EditModalFooter,
  EditModalMeta,
  EditModalRecordCard,
  editModalFormClass,
  editModalInputClass,
  editModalSpan2,
} from "@/components/edit-modal-form";
import { PicklistOptions } from "@/components/picklist-options";
import { ModalDialog } from "@/components/modal-dialog";
import { BillAttachmentPreview } from "@/features/activities/bill-attachment-preview";
import { billReceiptAccept } from "@/lib/api/bill-attachments";
import { backendPath, clientRequest, nextIdempotencyKey, withIdempotencyKey } from "@/lib/api/client";
import { ApiError } from "@/lib/api/errors";
import type { OperatingBill } from "@/lib/api/types";
import { displayLabel } from "@/lib/labels";

export function BillPurchaseEditDialog({
  bill,
  onClose,
}: {
  bill: OperatingBill | null;
  onClose: () => void;
}) {
  const queryClient = useQueryClient();
  const updateRequestKey = useRef<string | null>(null);
  const idBase = useId();
  const [vendorName, setVendorName] = useState("");
  const [vendorPhone, setVendorPhone] = useState("");
  const [billDate, setBillDate] = useState("");
  const [invoiceNo, setInvoiceNo] = useState("");
  const [category, setCategory] = useState("FEED");
  const [description, setDescription] = useState("");
  const [total, setTotal] = useState("");
  const [paid, setPaid] = useState("");
  const [method, setMethod] = useState("CASH");
  const [receiptRef, setReceiptRef] = useState("");
  const [notes, setNotes] = useState("");
  const [receiptFile, setReceiptFile] = useState<File | null>(null);
  const [editVersion, setEditVersion] = useState(1);
  const [formError, setFormError] = useState<string | null>(null);

  useEffect(() => {
    if (!bill) {
      return;
    }
    setVendorName(bill.vendor_name);
    setVendorPhone(bill.vendor_phone ?? "");
    setBillDate(bill.bill_date);
    setInvoiceNo(bill.invoice_no ?? "");
    setCategory(bill.category);
    setDescription(bill.description);
    setTotal(bill.total_inr);
    setPaid(bill.paid_inr);
    setMethod(bill.method ?? "CASH");
    setReceiptRef(bill.receipt_ref ?? "");
    setNotes(bill.notes ?? "");
    setReceiptFile(null);
    setEditVersion(bill.version);
    setFormError(null);
    updateRequestKey.current = null;
  }, [bill]);

  const saveBill = useMutation({
    mutationFn: async () => {
      if (!bill) {
        throw new Error("No bill selected");
      }
      const hasAttachment = (bill.attachments?.length ?? 0) > 0;
      if (!receiptRef.trim() && !receiptFile && !hasAttachment) {
        throw new Error("Keep a receipt reference or attach a bill photo.");
      }
      if (!updateRequestKey.current) {
        updateRequestKey.current = nextIdempotencyKey();
      }
      await clientRequest<OperatingBill>(
        backendPath(`bills/${bill.id}`),
        withIdempotencyKey(updateRequestKey.current, {
          method: "PATCH",
          body: JSON.stringify({
            vendor_name: vendorName,
            vendor_phone: vendorPhone,
            bill_date: billDate,
            invoice_no: invoiceNo,
            category,
            description,
            total_inr: total,
            paid_inr: paid,
            method,
            receipt_ref: receiptRef,
            notes,
            version: editVersion,
          }),
        }),
      );
      if (receiptFile) {
        const body = new FormData();
        body.append("file", receiptFile);
        await clientRequest(backendPath(`bills/${bill.id}/attachments`), {
          method: "POST",
          body,
        });
      }
    },
    onSuccess: async () => {
      updateRequestKey.current = null;
      await queryClient.invalidateQueries({ queryKey: ["bills"] });
      await queryClient.invalidateQueries({ queryKey: ["pending-bills"] });
      onClose();
    },
    onError: (error) => {
      setFormError(error instanceof ApiError ? error.message : error instanceof Error ? error.message : "Purchase could not be updated");
    },
  });

  if (!bill) {
    return null;
  }

  const receiptNames =
    bill.attachments?.map((file) => file.name).join(", ") || "—";

  return (
    <ModalDialog open size="wide" title="Edit purchase" onClose={onClose}>
      <form
        className={editModalFormClass}
        onSubmit={(event) => {
          event.preventDefault();
          saveBill.mutate();
        }}
      >
        <EditModalRecordCard
          rows={[
            { label: "Vendor", value: bill.vendor_name },
            { label: "Vendor phone", value: bill.vendor_phone || "—" },
            { label: "Bill date", value: bill.bill_date },
            { label: "Status", value: displayLabel(bill.status) },
            { label: "Receipt file", value: receiptNames },
          ]}
        />
        {(bill.attachments?.length ?? 0) > 0 ? (
          <div className={`${editModalSpan2} flex flex-wrap gap-2`}>
            {bill.attachments?.map((file) => (
              <BillAttachmentPreview key={file.id} billId={bill.id} file={file} variant="link" />
            ))}
          </div>
        ) : null}
        <EditModalMeta>You are editing this purchase row only. Change the fields below, then save.</EditModalMeta>
        <EditModalField label="Vendor name" htmlFor={`${idBase}-vendor`}>
          <input
            id={`${idBase}-vendor`}
            className={editModalInputClass}
            value={vendorName}
            onChange={(e) => setVendorName(e.target.value)}
            required
          />
        </EditModalField>
        <EditModalField label="Vendor phone number" htmlFor={`${idBase}-phone`}>
          <input
            id={`${idBase}-phone`}
            className={editModalInputClass}
            type="tel"
            inputMode="tel"
            value={vendorPhone}
            onChange={(e) => setVendorPhone(e.target.value)}
            placeholder="Optional"
          />
        </EditModalField>
        <EditModalField label="Bill date" htmlFor={`${idBase}-date`}>
          <input
            id={`${idBase}-date`}
            className={editModalInputClass}
            type="date"
            value={billDate}
            onChange={(e) => setBillDate(e.target.value)}
            required
          />
        </EditModalField>
        <EditModalField label="Category" htmlFor={`${idBase}-category`}>
          <select
            id={`${idBase}-category`}
            className={editModalInputClass}
            value={category}
            onChange={(e) => setCategory(e.target.value)}
          >
            <PicklistOptions list="expenseCategory" />
          </select>
        </EditModalField>
        <EditModalField label="Invoice number" htmlFor={`${idBase}-invoice`}>
          <input
            id={`${idBase}-invoice`}
            className={editModalInputClass}
            value={invoiceNo}
            onChange={(e) => setInvoiceNo(e.target.value)}
          />
        </EditModalField>
        <EditModalField label="Description" htmlFor={`${idBase}-desc`} className={editModalSpan2}>
          <input
            id={`${idBase}-desc`}
            className={editModalInputClass}
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            required
          />
        </EditModalField>
        <EditModalField label="Total (₹)" htmlFor={`${idBase}-total`}>
          <input
            id={`${idBase}-total`}
            className={editModalInputClass}
            value={total}
            onChange={(e) => setTotal(e.target.value)}
            required
          />
        </EditModalField>
        <EditModalField label="Paid (₹)" htmlFor={`${idBase}-paid`}>
          <input
            id={`${idBase}-paid`}
            className={editModalInputClass}
            value={paid}
            onChange={(e) => setPaid(e.target.value)}
          />
        </EditModalField>
        <EditModalField label="Payment method" htmlFor={`${idBase}-method`}>
          <select
            id={`${idBase}-method`}
            className={editModalInputClass}
            value={method}
            onChange={(e) => setMethod(e.target.value)}
          >
            <PicklistOptions list="paymentMethod" />
          </select>
        </EditModalField>
        <EditModalField label="Receipt reference" htmlFor={`${idBase}-ref`}>
          <input
            id={`${idBase}-ref`}
            className={editModalInputClass}
            value={receiptRef}
            onChange={(e) => setReceiptRef(e.target.value)}
          />
        </EditModalField>
        <EditModalField label="Replace receipt file" hint="Optional — PDF, JPG, or PNG" className={editModalSpan2} htmlFor={`${idBase}-file`}>
          <input
            id={`${idBase}-file`}
            className={editModalInputClass}
            type="file"
            accept={billReceiptAccept}
            onChange={(event) => setReceiptFile(event.target.files?.[0] ?? null)}
          />
        </EditModalField>
        <EditModalField label="Notes" htmlFor={`${idBase}-notes`} className={editModalSpan2}>
          <input
            id={`${idBase}-notes`}
            className={editModalInputClass}
            value={notes}
            onChange={(e) => setNotes(e.target.value)}
          />
        </EditModalField>
        {formError ? <p className={`${editModalSpan2} text-xs text-[#9b3d2f]`}>{formError}</p> : null}
        <EditModalFooter>
          <ActionButton type="submit" icon={Send} loading={saveBill.isPending} loadingLabel="Saving…" className="btn btn-primary">
            Save
          </ActionButton>
          <ActionButton type="button" className="btn btn-ghost" onClick={onClose}>
            Cancel
          </ActionButton>
        </EditModalFooter>
      </form>
    </ModalDialog>
  );
}