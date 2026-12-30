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
import { ModalDialog } from "@/components/modal-dialog";
import { backendPath, clientRequest, nextIdempotencyKey, withIdempotencyKey } from "@/lib/api/client";
import { ApiError } from "@/lib/api/errors";
import type { FeedEntry } from "@/lib/api/types";
import { displayLabel } from "@/lib/labels";

export function FeedEntryEditDialog({
  entry,
  onClose,
}: {
  entry: FeedEntry | null;
  onClose: () => void;
}) {
  const queryClient = useQueryClient();
  const requestKey = useRef<string | null>(null);
  const idBase = useId();
  const [quantity, setQuantity] = useState("");
  const [leftover, setLeftover] = useState("");
  const [notes, setNotes] = useState("");
  const [feedName, setFeedName] = useState("");
  const [formError, setFormError] = useState<string | null>(null);

  useEffect(() => {
    if (!entry) {
      return;
    }
    setQuantity(entry.quantity_kg ?? "");
    setLeftover(entry.leftover_kg ?? "");
    setNotes(entry.notes ?? "");
    setFeedName(entry.feed_type === "OTHER" ? entry.feed_name ?? "" : "");
    setFormError(null);
    requestKey.current = null;
  }, [entry]);

  const submitEntry = useMutation({
    mutationFn: (target: FeedEntry) => {
      if (!requestKey.current) {
        requestKey.current = nextIdempotencyKey();
      }
      return clientRequest<FeedEntry>(
        backendPath("feed-entries"),
        withIdempotencyKey(requestKey.current, {
          method: "POST",
          body: JSON.stringify({
            animal_id: target.animal_id,
            session: target.session,
            feed_type: target.feed_type,
            feed_name: target.feed_type === "OTHER" ? feedName : undefined,
            quantity_kg: quantity,
            leftover_kg: leftover || undefined,
            notes: notes || undefined,
          }),
        }),
      );
    },
    onSuccess: async () => {
      requestKey.current = null;
      await queryClient.invalidateQueries({ queryKey: ["feed-entries"] });
      onClose();
    },
    onError: (error) => {
      setFormError(error instanceof ApiError ? error.message : "Feed entry could not be saved");
    },
  });

  if (!entry) {
    return null;
  }

  const animalLabel = entry.animal_name ? `${entry.animal_no} · ${entry.animal_name}` : entry.animal_no;

  return (
    <ModalDialog open title="Edit feed" onClose={onClose}>
      <form
        className={editModalFormClass}
        onSubmit={(event) => {
          event.preventDefault();
          if (entry.feed_type === "OTHER" && feedName.trim().length < 2) {
            setFormError("Enter the other feed name.");
            return;
          }
          submitEntry.mutate(entry);
        }}
      >
        <EditModalRecordCard
          rows={[
            { label: "Buffalo", value: animalLabel },
            { label: "Session", value: displayLabel(entry.session) },
            { label: "Feed type", value: displayLabel(entry.feed_type) },
            { label: "Farm date", value: entry.farm_date },
          ]}
        />
        <EditModalMeta>Edit feed for this buffalo, session, and feed type only — not other table rows.</EditModalMeta>
        {entry.feed_type === "OTHER" ? (
          <EditModalField label="Feed name" className={editModalSpan2} htmlFor={`${idBase}-name`}>
            <input
              id={`${idBase}-name`}
              className={editModalInputClass}
              value={feedName}
              onChange={(e) => setFeedName(e.target.value)}
              required
            />
          </EditModalField>
        ) : null}
        <EditModalField label="Quantity (kg)" htmlFor={`${idBase}-qty`}>
          <input
            id={`${idBase}-qty`}
            className={editModalInputClass}
            value={quantity}
            onChange={(e) => setQuantity(e.target.value)}
            required
          />
        </EditModalField>
        <EditModalField label="Leftover (kg)" htmlFor={`${idBase}-left`}>
          <input
            id={`${idBase}-left`}
            className={editModalInputClass}
            value={leftover}
            onChange={(e) => setLeftover(e.target.value)}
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
          <ActionButton type="submit" icon={Send} loading={submitEntry.isPending} loadingLabel="Saving…" className="btn btn-primary">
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