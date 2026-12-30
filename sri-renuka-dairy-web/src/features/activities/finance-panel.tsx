"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Save, Wallet } from "lucide-react";
import { useRef, useState } from "react";

import { ActionButton } from "@/components/action-button";
import { PicklistOptions } from "@/components/picklist-options";
import { CollapsibleSection } from "@/components/collapsible-section";
import { actorLabel } from "@/components/record-meta";
import { EmptyPanel, ErrorPanel, LoadingPanel } from "@/components/status-panel";
import { backendPath, clientRequest, nextIdempotencyKey, withIdempotencyKey } from "@/lib/api/client";
import { ApiError } from "@/lib/api/errors";
import type { FinancialEntry } from "@/lib/api/types";
import { displayLabel, farmDateTime } from "@/lib/labels";

const inputClass = "form-control";

function todayLocal(): string {
  const now = new Date();
  const month = String(now.getMonth() + 1).padStart(2, "0");
  const day = String(now.getDate()).padStart(2, "0");
  return `${now.getFullYear()}-${month}-${day}`;
}

export function FinancePanel() {
  const queryClient = useQueryClient();
  const [entryDate, setEntryDate] = useState(todayLocal);
  const [category, setCategory] = useState("FEED");
  const [description, setDescription] = useState("");
  const [amount, setAmount] = useState("");
  const [method, setMethod] = useState("CASH");
  const [payee, setPayee] = useState("");
  const [reference, setReference] = useState("");
  const [notes, setNotes] = useState("");
  const [formError, setFormError] = useState<string | null>(null);
  const entryRequestKey = useRef<string | null>(null);

  const entries = useQuery({
    queryKey: ["financial-entries"],
    queryFn: () => clientRequest<FinancialEntry[]>(backendPath("financial-entries?page=1&page_size=50")),
  });

  const createEntry = useMutation({
    mutationFn: () => {
      if (!entryRequestKey.current) {
        entryRequestKey.current = nextIdempotencyKey();
      }
      return clientRequest<FinancialEntry>(
        backendPath("financial-entries"),
        withIdempotencyKey(entryRequestKey.current, {
          method: "POST",
          body: JSON.stringify({
            entry_date: entryDate,
            category,
            description,
            amount_inr: amount,
            method,
            payee,
            reference,
            notes,
          }),
        }),
      );
    },
    onSuccess: async () => {
      entryRequestKey.current = null;
      setDescription("");
      setAmount("");
      setPayee("");
      setReference("");
      setNotes("");
      setFormError(null);
      await queryClient.invalidateQueries({ queryKey: ["financial-entries"] });
    },
    onError: (error) => {
      setFormError(error instanceof ApiError ? error.message : "Financial entry could not be saved");
    },
  });

  if (entries.isLoading) {
    return <LoadingPanel message="Loading financial entries…" />;
  }
  if (entries.isError) {
    return <ErrorPanel title="Financial entries unavailable" message={entries.error.message} />;
  }

  const list = entries.data?.data ?? [];

  return (
    <div className="space-y-4">
      <CollapsibleSection title="Enter a financial record" icon={Wallet}>
        <form
          className="grid gap-3 md:grid-cols-2"
          onSubmit={(event) => {
            event.preventDefault();
            createEntry.mutate();
          }}
        >
          <label className="form-label">
            Date
            <input className={`${inputClass} mt-1 w-full`} type="date" value={entryDate} onChange={(event) => setEntryDate(event.target.value)} required />
          </label>
            <select className={inputClass} value={category} onChange={(event) => setCategory(event.target.value)} aria-label="Category">
              <PicklistOptions list="financeCategory" />
            </select>
          <input className={`${inputClass} md:col-span-2`} value={description} onChange={(event) => setDescription(event.target.value)} placeholder="Description" required />
          <input className={inputClass} value={amount} onChange={(event) => setAmount(event.target.value)} placeholder="Amount INR" required />
            <select className={inputClass} value={method} onChange={(event) => setMethod(event.target.value)} aria-label="Payment method">
              <PicklistOptions list="paymentMethod" />
            </select>
          <input className={inputClass} value={payee} onChange={(event) => setPayee(event.target.value)} placeholder="Payee" />
          <input className={inputClass} value={reference} onChange={(event) => setReference(event.target.value)} placeholder="Reference" />
          <input className={`${inputClass} md:col-span-2`} value={notes} onChange={(event) => setNotes(event.target.value)} placeholder="Notes" />
          <ActionButton
            type="submit"
            icon={Save}
            loading={createEntry.isPending}
            loadingLabel="Saving…"
            className="btn btn-primary w-full sm:w-fit"
          >
            Save financial entry
          </ActionButton>
          {formError ? <p className="text-sm text-[#9b3d2f] md:col-span-2">{formError}</p> : null}
        </form>
      </CollapsibleSection>
      {list.length === 0 ? (
        <EmptyPanel title="No financial entries" message="Saved admin financial records will appear here." />
      ) : (
        <CollapsibleSection title="Saved financial entries" icon={Wallet}>
          <div className="table-scroll surface-card rounded-2xl">
            <table className="min-w-full text-left text-sm">
              <thead className="border-b border-[rgb(136_139_141_/_0.3)] bg-white text-[#63666A]">
                <tr>
                  <th className="px-4 py-3 font-medium">Date</th>
                  <th className="px-4 py-3 font-medium">Category</th>
                  <th className="px-4 py-3 font-medium">Description</th>
                  <th className="px-4 py-3 font-medium">Amount</th>
                  <th className="px-4 py-3 font-medium">Method</th>
                  <th className="px-4 py-3 font-medium">Payee</th>
                  <th className="px-4 py-3 font-medium">Reference</th>
                  <th className="px-4 py-3 font-medium">Notes</th>
                  <th className="px-4 py-3 font-medium">Entered by</th>
                  <th className="px-4 py-3 font-medium">Saved at</th>
                </tr>
              </thead>
              <tbody>
                {list.map((entry) => (
                  <tr key={entry.id} className="border-t border-[rgb(136_139_141_/_0.3)]">
                    <td className="px-4 py-3">{entry.entry_date}</td>
                    <td className="px-4 py-3">{displayLabel(entry.category)}</td>
                    <td className="px-4 py-3">{entry.description}</td>
                    <td className="px-4 py-3">₹{entry.amount_inr}</td>
                    <td className="px-4 py-3">{displayLabel(entry.method)}</td>
                    <td className="px-4 py-3">{entry.payee || "—"}</td>
                    <td className="px-4 py-3">{entry.reference || "—"}</td>
                    <td className="px-4 py-3">{entry.notes || "—"}</td>
                    <td className="px-4 py-3">{actorLabel(entry.created_by)}</td>
                    <td className="px-4 py-3">{farmDateTime(entry.created_at)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </CollapsibleSection>
      )}
    </div>
  );
}
