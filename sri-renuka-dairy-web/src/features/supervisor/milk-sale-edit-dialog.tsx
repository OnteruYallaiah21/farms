"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Send } from "lucide-react";
import { useEffect, useId, useMemo, useState } from "react";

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
import { ModalDialog } from "@/components/modal-dialog";
import { backendPath, clientRequest } from "@/lib/api/client";
import { ApiError } from "@/lib/api/errors";
import type { MilkSale } from "@/lib/api/types";
import { displayLabel } from "@/lib/labels";

const paymentMethods = ["CASH", "UPI", "BANK"] as const;

function parseTotal(litres: string, rate: string): string {
  const q = Number.parseFloat(litres);
  const r = Number.parseFloat(rate);
  if (!Number.isFinite(q) || !Number.isFinite(r) || q <= 0 || r <= 0) {
    return "";
  }
  return (q * r).toFixed(2);
}

function formatInr(value: string): string {
  const n = Number.parseFloat(value);
  if (!Number.isFinite(n)) {
    return value;
  }
  return new Intl.NumberFormat("en-IN", { style: "currency", currency: "INR" }).format(n);
}

export function MilkSaleEditDialog({
  sale,
  farmDate,
  onClose,
}: {
  sale: MilkSale | null;
  farmDate: string;
  onClose: () => void;
}) {
  const queryClient = useQueryClient();
  const idBase = useId();
  const [quantity, setQuantity] = useState("");
  const [rate, setRate] = useState("");
  const [paymentMethod, setPaymentMethod] = useState<(typeof paymentMethods)[number]>("CASH");
  const [notes, setNotes] = useState("");
  const [formError, setFormError] = useState<string | null>(null);
  const [editVersion, setEditVersion] = useState(1);

  useEffect(() => {
    if (!sale) {
      return;
    }
    setQuantity(sale.quantity_litres);
    setRate(sale.rate_per_litre_inr);
    setPaymentMethod(sale.payment_method as (typeof paymentMethods)[number]);
    setNotes(sale.notes ?? "");
    setEditVersion(sale.version);
    setFormError(null);
  }, [sale]);

  const total = useMemo(() => parseTotal(quantity, rate), [quantity, rate]);

  const updateSale = useMutation({
    mutationFn: (body: Record<string, string | number>) =>
      clientRequest<MilkSale>(backendPath(`milk-sales/${sale!.id}`), {
        method: "PATCH",
        body: JSON.stringify(body),
      }),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ["milk-sales", farmDate] });
      onClose();
    },
    onError: (error) => {
      setFormError(error instanceof ApiError ? error.message : "Could not update sale");
    },
  });

  if (!sale) {
    return null;
  }

  return (
    <ModalDialog open title="Edit sale" onClose={onClose}>
      <form
        className={editModalFormClass}
        onSubmit={(event) => {
          event.preventDefault();
          if (!quantity.trim() || !rate.trim()) {
            setFormError("Enter litres and rate.");
            return;
          }
          updateSale.mutate({
            quantity_litres: quantity.trim(),
            rate_per_litre_inr: rate.trim(),
            payment_method: paymentMethod,
            notes: notes.trim(),
            version: editVersion,
          });
        }}
      >
        <EditModalRecordCard
          rows={[
            { label: "Customer", value: sale.customer_name },
            { label: "Phone", value: sale.customer_phone || "—" },
            { label: "Farm date", value: farmDate },
          ]}
        />
        <EditModalMeta>Customer cannot be changed here. Update litres, rate, or payment for this sale row only.</EditModalMeta>
        <EditModalField label="Litres sold" htmlFor={`${idBase}-qty`}>
          <input
            id={`${idBase}-qty`}
            className={editModalInputClass}
            inputMode="decimal"
            value={quantity}
            onChange={(e) => setQuantity(e.target.value)}
          />
        </EditModalField>
        <EditModalField label="Rate (₹ / litre)" htmlFor={`${idBase}-rate`}>
          <input
            id={`${idBase}-rate`}
            className={editModalInputClass}
            inputMode="decimal"
            value={rate}
            onChange={(e) => setRate(e.target.value)}
          />
        </EditModalField>
        <EditModalField label="Payment" htmlFor={`${idBase}-pay`}>
          <select
            id={`${idBase}-pay`}
            className={editModalInputClass}
            value={paymentMethod}
            onChange={(e) => setPaymentMethod(e.target.value as (typeof paymentMethods)[number])}
          >
            {paymentMethods.map((m) => (
              <option key={m} value={m}>
                {displayLabel(m)}
              </option>
            ))}
          </select>
        </EditModalField>
        <EditModalField label="Total (auto)" htmlFor={`${idBase}-total`}>
          <input id={`${idBase}-total`} className={editModalInputClass} readOnly value={total ? formatInr(total) : "—"} />
        </EditModalField>
        <EditModalField label="Notes" htmlFor={`${idBase}-notes`} className={editModalSpan2}>
          <input id={`${idBase}-notes`} className={editModalInputClass} value={notes} onChange={(e) => setNotes(e.target.value)} />
        </EditModalField>
        {formError ? <p className={`${editModalSpan2} text-xs text-[#9b3d2f]`}>{formError}</p> : null}
        <EditModalFooter>
          <ActionButton type="submit" icon={Send} loading={updateSale.isPending} loadingLabel="Saving…" className="btn btn-primary">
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