"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ImagePlus, Pencil, Receipt, Send, X } from "lucide-react";
import { useRef, useState } from "react";

import { ActionButton } from "@/components/action-button";
import { LabeledField } from "@/components/labeled-field";
import { PicklistOptions } from "@/components/picklist-options";
import { CollapsibleSection } from "@/components/collapsible-section";
import { actorLabel } from "@/components/record-meta";
import { EmptyPanel, ErrorPanel, LoadingPanel } from "@/components/status-panel";
import { BillReceiptLinks } from "@/features/activities/bill-receipt-links";
import { BillPurchaseEditDialog } from "@/features/supervisor/bill-purchase-edit-dialog";
import { billReceiptAccept } from "@/lib/api/bill-attachments";
import { backendPath, clientRequest, nextIdempotencyKey, withIdempotencyKey } from "@/lib/api/client";
import { ApiError } from "@/lib/api/errors";
import type { OperatingBill } from "@/lib/api/types";
import { displayLabel, farmDateTime } from "@/lib/labels";

const inputClass = "form-control";

export function billIsEditable(bill: OperatingBill): boolean {
  return bill.status === "SUBMITTED" || bill.status === "RETURNED" || bill.status === "DRAFT";
}

function todayLocal(): string {
  const now = new Date();
  const month = String(now.getMonth() + 1).padStart(2, "0");
  const day = String(now.getDate()).padStart(2, "0");
  return `${now.getFullYear()}-${month}-${day}`;
}

export function BillsPanel({
  canSubmit = true,
  purchaseFormMode = false,
}: {
  canSubmit?: boolean;
  /** Supervisor purchase form: list all bills; edit only non-approved. */
  purchaseFormMode?: boolean;
}) {
  const queryClient = useQueryClient();
  const [editingBillId, setEditingBillId] = useState<string | null>(null);
  const [editingVersion, setEditingVersion] = useState(1);
  const [billToEdit, setBillToEdit] = useState<OperatingBill | null>(null);
  const [vendorName, setVendorName] = useState("");
  const [vendorPhone, setVendorPhone] = useState("");
  const [billDate, setBillDate] = useState(todayLocal);
  const [invoiceNo, setInvoiceNo] = useState("");
  const [category, setCategory] = useState("FEED");
  const [description, setDescription] = useState("");
  const [total, setTotal] = useState("");
  const [paid, setPaid] = useState("");
  const [method, setMethod] = useState("CASH");
  const [receiptRef, setReceiptRef] = useState("");
  const [notes, setNotes] = useState("");
  const [receiptFile, setReceiptFile] = useState<File | null>(null);
  const [formError, setFormError] = useState<string | null>(null);
  const [savedMessage, setSavedMessage] = useState<string | null>(null);
  const billRequestKey = useRef<string | null>(null);
  const updateRequestKey = useRef<string | null>(null);

  function resetForm() {
    setEditingBillId(null);
    setEditingVersion(1);
    setVendorName("");
    setVendorPhone("");
    setBillDate(todayLocal());
    setInvoiceNo("");
    setCategory("FEED");
    setDescription("");
    setTotal("");
    setPaid("");
    setMethod("CASH");
    setReceiptRef("");
    setNotes("");
    setReceiptFile(null);
  }

  function loadBillForEdit(bill: OperatingBill) {
    if (purchaseFormMode) {
      setBillToEdit(bill);
      return;
    }
    setEditingBillId(bill.id);
    setEditingVersion(bill.version);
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
    setFormError(null);
    setSavedMessage(null);
  }

  const bills = useQuery({
    queryKey: ["bills"],
    queryFn: () => clientRequest<OperatingBill[]>(backendPath("bills?page=1&page_size=50")),
  });

  const createBill = useMutation({
    mutationFn: async () => {
      const hasPhoto = Boolean(receiptFile);
      const hasRef = receiptRef.trim().length > 0;
      if (!billRequestKey.current) {
        billRequestKey.current = nextIdempotencyKey();
      }
      const draft = await clientRequest<OperatingBill>(
        backendPath("bills"),
        withIdempotencyKey(billRequestKey.current, {
          method: "POST",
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
            submit: !hasPhoto,
          }),
        }),
      );
      if (hasPhoto && receiptFile) {
        const body = new FormData();
        body.append("file", receiptFile);
        await clientRequest(backendPath(`bills/${draft.data.id}/attachments`), {
          method: "POST",
          body,
        });
        const submitKey = nextIdempotencyKey();
        return clientRequest<OperatingBill>(
          backendPath(`bills/${draft.data.id}/submit`),
          withIdempotencyKey(submitKey, { method: "POST" }),
        );
      }
      return draft;
    },
    onSuccess: async (result) => {
      billRequestKey.current = null;
      resetForm();
      setFormError(null);
      setSavedMessage(`Submitted ${result.data.vendor_name} for admin approval.`);
      await queryClient.invalidateQueries({ queryKey: ["bills"] });
      await queryClient.invalidateQueries({ queryKey: ["pending-bills"] });
    },
    onError: (error) => {
      setSavedMessage(null);
      setFormError(error instanceof ApiError ? error.message : "Expense could not be submitted");
    },
  });

  const updateBill = useMutation({
    mutationFn: async () => {
      if (!editingBillId) {
        throw new Error("No bill selected");
      }
      if (!updateRequestKey.current) {
        updateRequestKey.current = nextIdempotencyKey();
      }
      return clientRequest<OperatingBill>(
        backendPath(`bills/${editingBillId}`),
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
            version: editingVersion,
          }),
        }),
      );
    },
    onSuccess: async (result) => {
      updateRequestKey.current = null;
      setEditingVersion(result.data.version);
      setFormError(null);
      setSavedMessage(`Updated ${result.data.vendor_name}. Status: ${displayLabel(result.data.status)}.`);
      await queryClient.invalidateQueries({ queryKey: ["bills"] });
      await queryClient.invalidateQueries({ queryKey: ["pending-bills"] });
    },
    onError: (error) => {
      setSavedMessage(null);
      setFormError(error instanceof ApiError ? error.message : "Purchase could not be updated");
    },
  });

  if (bills.isLoading) {
    return <LoadingPanel message={canSubmit ? "Loading expenses…" : "Loading operator bills…"} />;
  }
  if (bills.isError) {
    return <ErrorPanel title="Bills unavailable" message={bills.error.message} />;
  }

  const list = bills.data?.data ?? [];

  return (
    <div className="space-y-4">
      {canSubmit ? (
        <CollapsibleSection
          title={purchaseFormMode ? "New purchase" : editingBillId ? "Edit expense" : "Enter an expense"}
          icon={Receipt}
          defaultOpen
        >
          <form
            className="grid gap-3 md:grid-cols-2"
            onSubmit={(event) => {
              event.preventDefault();
              if (editingBillId) {
                if (!receiptRef.trim() && !receiptFile) {
                  const existing = list.find((b) => b.id === editingBillId);
                  const hasAttachment = (existing?.attachments?.length ?? 0) > 0;
                  if (!hasAttachment) {
                    setFormError("Keep a receipt reference or attach a bill photo.");
                    return;
                  }
                }
                updateBill.mutate();
                return;
              }
              if (!receiptFile && !receiptRef.trim()) {
                setFormError("Add a receipt photo or a reference.");
                return;
              }
              createBill.mutate();
            }}
          >
            <p className="text-sm text-[#63666A] md:col-span-2">
              {purchaseFormMode
                ? "Submit a new purchase below. Tap Edit on a row (not yet approved) — a popup opens to change details or replace the PDF or photo."
                : "Enter the expense, attach a photo of the bill (JPG, PNG, or PDF up to 10 MB), and submit. You can also type a receipt reference instead of a photo. Any farm admin can approve the bill."}
            </p>
            <LabeledField label="Vendor name">
              <input className={inputClass} value={vendorName} onChange={(event) => setVendorName(event.target.value)} required />
            </LabeledField>
            <LabeledField label="Vendor phone number" hint="Optional. Include this if the vendor has a phone number.">
              <input
                className={inputClass}
                type="tel"
                inputMode="tel"
                value={vendorPhone}
                onChange={(event) => setVendorPhone(event.target.value)}
                placeholder="10-digit mobile number"
              />
            </LabeledField>
            <LabeledField label="Bill date">
              <input className={inputClass} type="date" value={billDate} onChange={(event) => setBillDate(event.target.value)} required />
            </LabeledField>
            <LabeledField label="Invoice number">
              <input className={inputClass} value={invoiceNo} onChange={(event) => setInvoiceNo(event.target.value)} />
            </LabeledField>
            <LabeledField label="Category">
              <select className={inputClass} value={category} onChange={(event) => setCategory(event.target.value)}>
                <PicklistOptions list="expenseCategory" />
              </select>
            </LabeledField>
            <LabeledField label="Description" className="md:col-span-2">
              <input className={inputClass} value={description} onChange={(event) => setDescription(event.target.value)} required />
            </LabeledField>
            <LabeledField label="Total (₹)">
              <input className={inputClass} value={total} onChange={(event) => setTotal(event.target.value)} required />
            </LabeledField>
            <LabeledField label="Amount paid (₹)">
              <input className={inputClass} value={paid} onChange={(event) => setPaid(event.target.value)} />
            </LabeledField>
            <LabeledField label="Payment method">
              <select className={inputClass} value={method} onChange={(event) => setMethod(event.target.value)}>
                <PicklistOptions list="paymentMethod" />
              </select>
            </LabeledField>
            <LabeledField label="Receipt reference" hint="Optional if you attach a bill photo below">
              <input className={inputClass} value={receiptRef} onChange={(event) => setReceiptRef(event.target.value)} />
            </LabeledField>
            <LabeledField label="Bill photo (PDF, JPG, PNG)" className="md:col-span-2">
              <span className="inline-flex items-center gap-2 text-sm text-[#63666A]">
                <ImagePlus size={16} className="text-[#00B2A9]" aria-hidden="true" />
                Attach receipt
              </span>
              <input
                className={`${inputClass} mt-1`}
                type="file"
                accept={billReceiptAccept}
                onChange={(event) => setReceiptFile(event.target.files?.[0] ?? null)}
              />
              {receiptFile ? <span className="mt-1 block text-xs text-[#63666A]">{receiptFile.name}</span> : null}
            </LabeledField>
            <LabeledField label="Notes" className="md:col-span-2">
              <input className={inputClass} value={notes} onChange={(event) => setNotes(event.target.value)} />
            </LabeledField>
            <div className="flex flex-wrap gap-2 md:col-span-2">
              <ActionButton
                type="submit"
                icon={Send}
                loading={editingBillId ? updateBill.isPending : createBill.isPending}
                loadingLabel="Saving…"
                className="btn btn-primary w-full sm:w-fit"
              >
                {editingBillId ? "Save purchase changes" : purchaseFormMode ? "Submit purchase" : "Submit expense"}
              </ActionButton>
              {editingBillId ? (
                <ActionButton
                  type="button"
                  icon={X}
                  className="btn btn-secondary w-full sm:w-fit"
                  onClick={() => {
                    resetForm();
                    setFormError(null);
                    setSavedMessage(null);
                  }}
                >
                  Cancel edit
                </ActionButton>
              ) : null}
            </div>
            {formError ? <p className="text-sm text-[#9b3d2f] md:col-span-2">{formError}</p> : null}
            {savedMessage ? <p className="text-sm text-[#00B388] md:col-span-2">{savedMessage}</p> : null}
          </form>
        </CollapsibleSection>
      ) : (
        <p className="text-sm leading-7 text-[#63666A]">
          Supervisors enter and submit expenses. Any farm admin can approve a submitted bill from pending approvals.
        </p>
      )}
      {list.length === 0 ? (
        <EmptyPanel
          title={canSubmit ? "No expenses yet" : "No bills yet"}
          message={canSubmit ? "Submitted expenses will appear here until an admin decides them." : "Submitted operator expenses will appear in this list."}
        />
      ) : (
        <CollapsibleSection
          title={purchaseFormMode ? "All your purchase forms" : canSubmit ? "Your submitted expenses" : "Saved operator bills"}
          icon={Receipt}
          defaultOpen={purchaseFormMode}
        >
          <BillTable
            bills={list}
            compact={purchaseFormMode}
            editingBillId={purchaseFormMode ? billToEdit?.id : editingBillId}
            onEditBill={purchaseFormMode ? loadBillForEdit : undefined}
          />
        </CollapsibleSection>
      )}
      <BillPurchaseEditDialog bill={billToEdit} onClose={() => setBillToEdit(null)} />
    </div>
  );
}

export function BillTable({
  bills,
  compact = false,
  editingBillId,
  onEditBill,
}: {
  bills: OperatingBill[];
  compact?: boolean;
  editingBillId?: string | null;
  onEditBill?: (bill: OperatingBill) => void;
}) {
  if (compact) {
    return (
      <div className="table-scroll surface-card rounded-2xl">
        <table className="min-w-full text-left text-sm">
          <thead className="border-b border-[rgb(136_139_141_/_0.3)] bg-white text-[#63666A]">
            <tr>
              <th className="px-4 py-3 font-medium">Vendor</th>
              <th className="px-4 py-3 font-medium">Phone</th>
              <th className="px-4 py-3 font-medium">Date</th>
              <th className="px-4 py-3 font-medium">Description</th>
              <th className="px-4 py-3 font-medium">Total</th>
              <th className="px-4 py-3 font-medium">Receipt</th>
              <th className="px-4 py-3 font-medium">Status</th>
              <th className="px-4 py-3 font-medium">Action</th>
            </tr>
          </thead>
          <tbody>
            {bills.map((bill) => {
              const editable = billIsEditable(bill);
              const active = editingBillId === bill.id;
              return (
                <tr
                  key={bill.id}
                  className={`border-t border-[rgb(136_139_141_/_0.3)] ${active ? "bg-[#E8F8F6]" : ""}`}
                >
                  <td className="px-4 py-3">{bill.vendor_name}</td>
                  <td className="px-4 py-3">{bill.vendor_phone || "—"}</td>
                  <td className="px-4 py-3">{bill.bill_date}</td>
                  <td className="px-4 py-3">{bill.description}</td>
                  <td className="px-4 py-3">₹{bill.total_inr}</td>
                  <td className="px-4 py-3">
                    <BillReceiptLinks billId={bill.id} attachments={bill.attachments} />
                  </td>
                  <td className="px-4 py-3">{displayLabel(bill.status)}</td>
                  <td className="px-4 py-3">
                    {editable && onEditBill ? (
                      <button
                        type="button"
                        className="link-contact inline-flex items-center gap-1 text-sm font-medium"
                        title={`Edit purchase ${bill.vendor_name} · ${bill.bill_date}`}
                        onClick={() => onEditBill(bill)}
                      >
                        <Pencil size={14} aria-hidden />
                        Edit
                      </button>
                    ) : (
                      <span className="text-sm text-[#63666A]">View only</span>
                    )}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    );
  }

  return (
    <div className="table-scroll surface-card rounded-2xl">
      <table className="min-w-full text-left text-sm">
        <thead className="border-b border-[rgb(136_139_141_/_0.3)] bg-white text-[#63666A]">
          <tr>
            <th className="px-4 py-3 font-medium">Vendor</th>
            <th className="px-4 py-3 font-medium">Phone</th>
            <th className="px-4 py-3 font-medium">Date</th>
            <th className="px-4 py-3 font-medium">Invoice</th>
            <th className="px-4 py-3 font-medium">Category</th>
            <th className="px-4 py-3 font-medium">Description</th>
            <th className="px-4 py-3 font-medium">Total</th>
            <th className="px-4 py-3 font-medium">Paid</th>
            <th className="px-4 py-3 font-medium">Receipt ref</th>
            <th className="px-4 py-3 font-medium">Bill photo</th>
            <th className="px-4 py-3 font-medium">Notes</th>
            <th className="px-4 py-3 font-medium">Submitted by</th>
            <th className="px-4 py-3 font-medium">Submitted at</th>
            <th className="px-4 py-3 font-medium">Decided by</th>
            <th className="px-4 py-3 font-medium">Decision</th>
            <th className="px-4 py-3 font-medium">Status</th>
          </tr>
        </thead>
        <tbody>
          {bills.map((bill) => (
            <tr key={bill.id} className="border-t border-[rgb(136_139_141_/_0.3)]">
              <td className="px-4 py-3">{bill.vendor_name}</td>
              <td className="px-4 py-3">{bill.vendor_phone || "—"}</td>
              <td className="px-4 py-3">{bill.bill_date}</td>
              <td className="px-4 py-3">{bill.invoice_no || "—"}</td>
              <td className="px-4 py-3">{displayLabel(bill.category)}</td>
              <td className="px-4 py-3">{bill.description}</td>
              <td className="px-4 py-3">₹{bill.total_inr}</td>
              <td className="px-4 py-3">₹{bill.paid_inr}{bill.method ? ` · ${displayLabel(bill.method)}` : ""}</td>
              <td className="px-4 py-3">{bill.receipt_ref || "—"}</td>
              <td className="px-4 py-3">
                <BillReceiptLinks billId={bill.id} attachments={bill.attachments} />
              </td>
              <td className="px-4 py-3">{bill.notes || "—"}</td>
              <td className="px-4 py-3">{actorLabel(bill.submitted_by ?? bill.created_by)}</td>
              <td className="px-4 py-3">{farmDateTime(bill.submitted_at)}</td>
              <td className="px-4 py-3">{bill.decision?.decided_by ? actorLabel(bill.decision.decided_by) : "—"}</td>
              <td className="px-4 py-3">{bill.decision?.comment || "—"}</td>
              <td className="px-4 py-3">{displayLabel(bill.status)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
