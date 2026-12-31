"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Check, ClipboardCheck, Eye, MessageSquare, Receipt, X } from "lucide-react";
import { useRef, useState } from "react";

import { ActionButton } from "@/components/action-button";
import { LabeledField } from "@/components/labeled-field";
import { CollapsibleSection } from "@/components/collapsible-section";
import { ModalDialog } from "@/components/modal-dialog";
import { ActorMeta, actorLabel, TimeMeta } from "@/components/record-meta";
import { EmptyPanel, ErrorPanel, LoadingPanel } from "@/components/status-panel";
import { BillAttachmentPreview } from "@/features/activities/bill-attachment-preview";
import { backendPath, clientRequest, nextIdempotencyKey, withIdempotencyKey } from "@/lib/api/client";
import type { AnimalChangeRequest, OperatingBill } from "@/lib/api/types";
import { barreFieldCaption } from "@/lib/breeds/breed-labels";
import { formatBreedLabel } from "@/lib/breeds/buffalo-breeds";
import { displayLabel } from "@/lib/labels";

const inputClass = "form-control";

type BillDecision = "approve" | "return" | "reject";

export function ApprovalsPanel() {
  const queryClient = useQueryClient();
  const [viewBillId, setViewBillId] = useState<string | null>(null);
  const [selectedChangeId, setSelectedChangeId] = useState<string | null>(null);
  const [billNotes, setBillNotes] = useState<Record<string, string>>({});
  const [changeComment, setChangeComment] = useState("");
  const [billError, setBillError] = useState<string | null>(null);
  const [changeError, setChangeError] = useState<string | null>(null);
  const [decidingBillId, setDecidingBillId] = useState<string | null>(null);
  const decisionRequestKey = useRef<string | null>(null);
  const changeDecisionKey = useRef<string | null>(null);

  const pending = useQuery({
    queryKey: ["pending-bills"],
    queryFn: () => clientRequest<OperatingBill[]>(backendPath("bills?status=SUBMITTED&page=1&page_size=100")),
  });
  const pendingChanges = useQuery({
    queryKey: ["pending-animal-changes"],
    queryFn: () => clientRequest<AnimalChangeRequest[]>(backendPath("animal-change-requests?status=PENDING&page=1&page_size=50")),
  });

  const list = pending.data?.data ?? [];
  const viewBill = list.find((bill) => bill.id === viewBillId) ?? null;
  const selectedChange = (pendingChanges.data?.data ?? []).find((item) => item.id === selectedChangeId) ?? null;

  const decide = useMutation({
    mutationFn: ({ bill, decision }: { bill: OperatingBill; decision: BillDecision }) => {
      const notes = (billNotes[bill.id] ?? "").trim();
      if (decision !== "approve" && notes.length < 3) {
        throw new Error("Add notes of at least 3 characters for Need more info or Reject");
      }
      if (!decisionRequestKey.current) {
        decisionRequestKey.current = nextIdempotencyKey();
      }
      return clientRequest<OperatingBill>(
        backendPath(`bills/${bill.id}/decisions`),
        withIdempotencyKey(decisionRequestKey.current, {
          method: "POST",
          body: JSON.stringify({
            decision,
            comment: notes.length >= 3 ? notes : "Approved",
            expected_version: bill.version,
          }),
        }),
      );
    },
    onMutate: ({ bill }) => {
      setDecidingBillId(bill.id);
      setBillError(null);
    },
    onSuccess: async (_result, { bill }) => {
      decisionRequestKey.current = null;
      setBillNotes((current) => {
        const next = { ...current };
        delete next[bill.id];
        return next;
      });
      if (viewBillId === bill.id) {
        setViewBillId(null);
      }
      setDecidingBillId(null);
      await queryClient.invalidateQueries({ queryKey: ["pending-bills"] });
      await queryClient.invalidateQueries({ queryKey: ["bills"] });
    },
    onError: (error) => {
      setDecidingBillId(null);
      setBillError(error instanceof Error ? error.message : "Decision could not be saved");
    },
  });

  const decideChange = useMutation({
    mutationFn: (decision: "approve" | "reject") => {
      if (!selectedChange) {
        throw new Error("Select a correction first");
      }
      if (changeComment.trim().length < 3) {
        throw new Error("Add a decision comment of at least 3 characters");
      }
      if (!changeDecisionKey.current) {
        changeDecisionKey.current = nextIdempotencyKey();
      }
      return clientRequest<AnimalChangeRequest>(
        backendPath(`animal-change-requests/${selectedChange.id}/decisions`),
        withIdempotencyKey(changeDecisionKey.current, {
          method: "POST",
          body: JSON.stringify({
            decision,
            comment: changeComment,
            expected_version: selectedChange.version,
          }),
        }),
      );
    },
    onSuccess: async () => {
      changeDecisionKey.current = null;
      setChangeComment("");
      setSelectedChangeId(null);
      setChangeError(null);
      await queryClient.invalidateQueries({ queryKey: ["pending-animal-changes"] });
      await queryClient.invalidateQueries({ queryKey: ["animals"] });
      await queryClient.invalidateQueries({ queryKey: ["reports"] });
    },
    onError: (error) => {
      setChangeError(error instanceof Error ? error.message : "Correction decision could not be saved");
    },
  });

  if (pending.isLoading || pendingChanges.isLoading) {
    return <LoadingPanel message="Loading pending approvals…" />;
  }
  if (pending.isError || pendingChanges.isError) {
    return <ErrorPanel title="Approvals unavailable" message={pending.error?.message ?? pendingChanges.error?.message ?? "Could not load approvals"} />;
  }

  const changeList = pendingChanges.data?.data ?? [];

  return (
    <div className="space-y-4">
      {changeList.length === 0 ? (
        <EmptyPanel title="No animal corrections" message="Supervisor buffalo detail corrections will wait here for an admin decision." />
      ) : (
        <CollapsibleSection title="Animal detail corrections" icon={ClipboardCheck}>
          <div className="table-scroll surface-card rounded-2xl">
            <table className="min-w-full text-left text-sm">
              <thead className="border-b border-[rgb(136_139_141_/_0.3)] bg-white text-[#63666A]">
                <tr>
                  <th className="px-4 py-3 font-medium">Animal</th>
                  <th className="px-4 py-3 font-medium">Reason</th>
                  <th className="px-4 py-3 font-medium">Proposed name</th>
                  <th className="px-4 py-3 font-medium">Requested by</th>
                </tr>
              </thead>
              <tbody>
                {changeList.map((item) => (
                  <tr key={item.id} className="border-t border-[rgb(136_139_141_/_0.3)]">
                    <td className="px-4 py-3">
                      <button type="button" className="link-contact underline" onClick={() => setSelectedChangeId(item.id)}>
                        {item.animal_no}
                      </button>
                    </td>
                    <td className="px-4 py-3">{item.reason}</td>
                    <td className="px-4 py-3">{item.proposed_value.name || "Not recorded"}</td>
                    <td className="px-4 py-3">{actorLabel(item.requested_by)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </CollapsibleSection>
      )}

      {selectedChange ? (
        <CollapsibleSection title={`Review ${selectedChange.animal_no}`} icon={ClipboardCheck}>
          <div className="space-y-3">
            <p className="text-sm text-[#63666A]">{selectedChange.reason}</p>
            <ActorMeta label="Requested by" actor={selectedChange.requested_by} />
            <TimeMeta label="Requested at" value={selectedChange.created_at} />
            <div className="grid gap-2 text-sm text-[#63666A] sm:grid-cols-2">
              <p>Current name: {selectedChange.current_snapshot.name || "Not recorded"}</p>
              <p>Proposed name: {selectedChange.proposed_value.name || "Not recorded"}</p>
              <p>Current ear tag: {selectedChange.current_snapshot.ear_tag || "Not recorded"}</p>
              <p>Proposed ear tag: {selectedChange.proposed_value.ear_tag || "Not recorded"}</p>
              <p>
                Current {barreFieldCaption(selectedChange.current_snapshot.species)}:{" "}
                {formatBreedLabel(selectedChange.current_snapshot.breed)}
              </p>
              <p>
                Proposed {barreFieldCaption(selectedChange.current_snapshot.species)}:{" "}
                {formatBreedLabel(selectedChange.proposed_value.breed)}
              </p>
            </div>
            <LabeledField label="Decision comment" hint={`Required for animal ${selectedChange.animal_no}`}>
              <textarea
                className={`${inputClass} min-h-24 w-full`}
                value={changeComment}
                onChange={(event) => setChangeComment(event.target.value)}
                required
                minLength={3}
              />
            </LabeledField>
            <div className="flex flex-wrap gap-2">
              <ActionButton type="button" icon={Check} loading={decideChange.isPending} loadingLabel="Saving…" className="btn btn-primary" onClick={() => decideChange.mutate("approve")}>
                Approve correction
              </ActionButton>
              <ActionButton type="button" icon={X} loading={decideChange.isPending} loadingLabel="Saving…" className="btn btn-ghost" onClick={() => decideChange.mutate("reject")}>
                Reject correction
              </ActionButton>
            </div>
            {changeError ? <p className="text-sm text-[#9b3d2f]">{changeError}</p> : null}
          </div>
        </CollapsibleSection>
      ) : null}

      {list.length === 0 ? (
        <EmptyPanel title="No pending bills" message="Submitted supervisor bills stay together here until an admin decides them." />
      ) : (
        <CollapsibleSection title="Bills waiting for a decision" icon={Receipt} defaultOpen>
          <p className="mb-3 text-sm text-[#63666A]">
            Every bill submitted by the supervisor stays in this list. Approve closes the bill. Need more info sends it back with your notes. Open View to see the full bill and receipt.
          </p>
          <div className="space-y-3">
            {list.map((bill) => {
              const busy = decide.isPending && decidingBillId === bill.id;
              return (
                <article key={bill.id} className="surface-card space-y-3 rounded-2xl p-4">
                  <div className="flex flex-wrap items-start justify-between gap-3">
                    <div>
                      <h3 className="font-medium text-[#00313C]">
                        {bill.vendor_name} · ₹{bill.total_inr}
                      </h3>
                      <p className="mt-1 text-sm text-[#63666A]">{bill.description}</p>
                      <p className="mt-1 text-sm text-[#63666A]">Submitted by {actorLabel(bill.submitted_by)}</p>
                    </div>
                    <ActionButton type="button" icon={Eye} className="btn btn-secondary" onClick={() => setViewBillId(bill.id)}>
                      View
                    </ActionButton>
                  </div>
                  <LabeledField label="Notes" hint="Optional for Approve. Required for Need more info or Reject.">
                    <textarea
                      className={`${inputClass} min-h-20 w-full`}
                      value={billNotes[bill.id] ?? ""}
                      onChange={(event) =>
                        setBillNotes((current) => ({
                          ...current,
                          [bill.id]: event.target.value,
                        }))
                      }
                    />
                  </LabeledField>
                  <div className="flex flex-wrap gap-2">
                    <ActionButton
                      type="button"
                      icon={Check}
                      loading={busy}
                      loadingLabel="Saving…"
                      className="btn btn-primary"
                      disabled={decide.isPending}
                      onClick={() => decide.mutate({ bill, decision: "approve" })}
                    >
                      Approve
                    </ActionButton>
                    <ActionButton
                      type="button"
                      icon={MessageSquare}
                      loading={busy}
                      loadingLabel="Saving…"
                      className="btn btn-secondary"
                      disabled={decide.isPending}
                      onClick={() => decide.mutate({ bill, decision: "return" })}
                    >
                      Need more info
                    </ActionButton>
                    <ActionButton
                      type="button"
                      icon={X}
                      loading={busy}
                      loadingLabel="Saving…"
                      className="btn btn-ghost"
                      disabled={decide.isPending}
                      onClick={() => decide.mutate({ bill, decision: "reject" })}
                    >
                      Reject
                    </ActionButton>
                  </div>
                </article>
              );
            })}
          </div>
          {billError ? <p className="mt-3 text-sm text-[#9b3d2f]">{billError}</p> : null}
        </CollapsibleSection>
      )}

      <ModalDialog open={Boolean(viewBill)} title={viewBill ? `${viewBill.vendor_name} bill` : "Bill details"} onClose={() => setViewBillId(null)} size="wide">
        {viewBill ? <BillDecisionDetails bill={viewBill} /> : null}
      </ModalDialog>
    </div>
  );
}

function BillDecisionDetails({ bill }: { bill: OperatingBill }) {
  return (
    <div className="space-y-3">
      <p className="text-sm text-[#63666A]">
        {bill.description} · ₹{bill.total_inr}
      </p>
      <ActorMeta label="Submitted by" actor={bill.submitted_by} />
      <TimeMeta label="Submitted at" value={bill.submitted_at} />
      <div className="grid gap-2 text-sm text-[#63666A] sm:grid-cols-2">
        <p>Phone: {bill.vendor_phone || "Not recorded"}</p>
        <p>Invoice: {bill.invoice_no || "Not recorded"}</p>
        <p>Bill date: {bill.bill_date}</p>
        <p>Category: {displayLabel(bill.category)}</p>
        <p>Paid: ₹{bill.paid_inr}{bill.method ? ` · ${displayLabel(bill.method)}` : ""}</p>
        <p>Receipt: {bill.receipt_ref || "Not recorded"}</p>
      </div>
      {bill.notes ? <p className="text-sm text-[#63666A]">Supervisor notes: {bill.notes}</p> : null}
      {bill.attachments?.length ? (
        bill.attachments.map((file) => <BillAttachmentPreview key={file.id} billId={bill.id} file={file} />)
      ) : (
        <p className="text-sm text-[#63666A]">No receipt file attached. Use Need more info if a PDF or photo is required.</p>
      )}
    </div>
  );
}
