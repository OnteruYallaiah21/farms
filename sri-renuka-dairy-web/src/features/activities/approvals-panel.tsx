"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Check, ClipboardCheck, Receipt, RotateCcw, X } from "lucide-react";
import { useRef, useState } from "react";

import { ActionButton } from "@/components/action-button";
import { CollapsibleSection } from "@/components/collapsible-section";
import { ActorMeta, actorLabel, TimeMeta } from "@/components/record-meta";
import { EmptyPanel, ErrorPanel, LoadingPanel } from "@/components/status-panel";
import { BillReceiptLinks } from "@/features/activities/bill-receipt-links";
import { billAttachmentPath } from "@/lib/api/bill-attachments";
import { backendPath, clientRequest, nextIdempotencyKey, withIdempotencyKey } from "@/lib/api/client";
import type { AnimalChangeRequest, OperatingBill } from "@/lib/api/types";
import { barreFieldCaption } from "@/lib/breeds/breed-labels";
import { formatBreedLabel } from "@/lib/breeds/buffalo-breeds";
import { displayLabel } from "@/lib/labels";

const inputClass = "form-control";

export function ApprovalsPanel() {
  const queryClient = useQueryClient();
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [selectedChangeId, setSelectedChangeId] = useState<string | null>(null);
  const [comment, setComment] = useState("");
  const [changeComment, setChangeComment] = useState("");
  const [formError, setFormError] = useState<string | null>(null);
  const [changeError, setChangeError] = useState<string | null>(null);
  const decisionRequestKey = useRef<string | null>(null);
  const changeDecisionKey = useRef<string | null>(null);

  const pending = useQuery({
    queryKey: ["pending-bills"],
    queryFn: () => clientRequest<OperatingBill[]>(backendPath("bills?status=SUBMITTED&page=1&page_size=50")),
  });
  const pendingChanges = useQuery({
    queryKey: ["pending-animal-changes"],
    queryFn: () => clientRequest<AnimalChangeRequest[]>(backendPath("animal-change-requests?status=PENDING&page=1&page_size=50")),
  });

  const selected = (pending.data?.data ?? []).find((bill) => bill.id === selectedId) ?? null;
  const selectedChange = (pendingChanges.data?.data ?? []).find((item) => item.id === selectedChangeId) ?? null;

  const decide = useMutation({
    mutationFn: (decision: "approve" | "return" | "reject") => {
      if (!selected) {
        throw new Error("Select a bill first");
      }
      if (comment.trim().length < 3) {
        throw new Error("Add a decision comment of at least 3 characters");
      }
      if (!decisionRequestKey.current) {
        decisionRequestKey.current = nextIdempotencyKey();
      }
      return clientRequest<OperatingBill>(
        backendPath(`bills/${selected.id}/decisions`),
        withIdempotencyKey(decisionRequestKey.current, {
          method: "POST",
          body: JSON.stringify({
            decision,
            comment,
            expected_version: selected.version,
          }),
        }),
      );
    },
    onSuccess: async () => {
      decisionRequestKey.current = null;
      setComment("");
      setSelectedId(null);
      setFormError(null);
      await queryClient.invalidateQueries({ queryKey: ["pending-bills"] });
      await queryClient.invalidateQueries({ queryKey: ["bills"] });
    },
    onError: (error) => {
      setFormError(error instanceof Error ? error.message : "Decision could not be saved");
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

  const list = pending.data?.data ?? [];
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
            <textarea
              className={`${inputClass} min-h-24 w-full`}
              value={changeComment}
              onChange={(event) => setChangeComment(event.target.value)}
              placeholder="Required decision comment"
              required
              minLength={3}
            />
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
        <EmptyPanel title="No pending bills" message="Submitted operator expenses will wait here. Any farm admin can approve them." />
      ) : (
        <CollapsibleSection title="Bills waiting for a decision" icon={Receipt}>
          <div className="table-scroll surface-card rounded-2xl">
            <table className="min-w-full text-left text-sm">
              <thead className="border-b border-[rgb(136_139_141_/_0.3)] bg-white text-[#63666A]">
                <tr>
                  <th className="px-4 py-3 font-medium">Vendor</th>
                  <th className="px-4 py-3 font-medium">Description</th>
                  <th className="px-4 py-3 font-medium">Total</th>
                  <th className="px-4 py-3 font-medium">Receipt</th>
                  <th className="px-4 py-3 font-medium">Submitted by</th>
                </tr>
              </thead>
              <tbody>
                {list.map((bill) => (
                  <tr key={bill.id} className="border-t border-[rgb(136_139_141_/_0.3)]">
                    <td className="px-4 py-3">
                      <button type="button" className="link-contact underline" onClick={() => setSelectedId(bill.id)}>
                        {bill.vendor_name}
                      </button>
                    </td>
                    <td className="px-4 py-3">{bill.description}</td>
                    <td className="px-4 py-3">₹{bill.total_inr}</td>
                    <td className="px-4 py-3">
                      <span className="block">{bill.receipt_ref || "—"}</span>
                      <BillReceiptLinks billId={bill.id} attachments={bill.attachments} />
                    </td>
                    <td className="px-4 py-3">{actorLabel(bill.submitted_by)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </CollapsibleSection>
      )}

      {selected ? (
        <CollapsibleSection title={selected.vendor_name} icon={Receipt}>
          <form className="space-y-3" onSubmit={(event) => event.preventDefault()}>
            <p className="text-sm text-[#63666A]">
              {selected.description} · ₹{selected.total_inr} · receipt {selected.receipt_ref || "—"}. Any farm admin can approve this bill.
            </p>
            {selected.attachments
              ?.filter((file) => file.media_type.startsWith("image/"))
              .map((file) => (
                <a
                  key={file.id}
                  href={billAttachmentPath(selected.id, file.id)}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="block max-w-md"
                >
                  {/* eslint-disable-next-line @next/next/no-img-element */}
                  <img
                    src={billAttachmentPath(selected.id, file.id)}
                    alt={`Bill receipt ${file.name}`}
                    className="max-h-64 w-full rounded-2xl border border-[rgb(136_139_141_/_0.3)] object-contain"
                  />
                </a>
              ))}
            <BillReceiptLinks billId={selected.id} attachments={selected.attachments} />
            <ActorMeta label="Submitted by" actor={selected.submitted_by} />
            <TimeMeta label="Submitted at" value={selected.submitted_at} />
            <p className="text-sm text-[#63666A]">
              Invoice {selected.invoice_no || "not recorded"} · paid ₹{selected.paid_inr}
              {selected.method ? ` · ${displayLabel(selected.method)}` : ""}
              {selected.notes ? ` · ${selected.notes}` : ""}
              {selected.bill_date ? ` · bill date ${selected.bill_date}` : ""}
              {` · ${displayLabel(selected.category)}`}
            </p>
            <textarea
              className={`${inputClass} min-h-24 w-full`}
              value={comment}
              onChange={(event) => setComment(event.target.value)}
              placeholder="Required decision comment"
              required
              minLength={3}
            />
            <div className="flex flex-wrap gap-2">
              <ActionButton type="button" icon={Check} loading={decide.isPending} loadingLabel="Saving…" className="btn btn-primary" onClick={() => decide.mutate("approve")}>
                Approve
              </ActionButton>
              <ActionButton type="button" icon={RotateCcw} loading={decide.isPending} loadingLabel="Saving…" className="btn btn-secondary" onClick={() => decide.mutate("return")}>
                Return
              </ActionButton>
              <ActionButton type="button" icon={X} loading={decide.isPending} loadingLabel="Saving…" className="btn btn-ghost" onClick={() => decide.mutate("reject")}>
                Reject
              </ActionButton>
            </div>
            {formError ? <p className="text-sm text-[#9b3d2f]">{formError}</p> : null}
          </form>
        </CollapsibleSection>
      ) : null}
    </div>
  );
}
