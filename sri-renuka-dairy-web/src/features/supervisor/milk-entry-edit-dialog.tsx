"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Send } from "lucide-react";
import { useEffect, useId, useRef, useState } from "react";

import { ActionButton } from "@/components/action-button";
import { DecimalSelect, LitresMlSelect } from "@/components/decimal-select";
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
import type { MilkEntry } from "@/lib/api/types";
import { displayLabel, farmClock } from "@/lib/labels";

export function MilkEntryEditDialog({
  entry,
  onClose,
}: {
  entry: MilkEntry | null;
  onClose: () => void;
}) {
  const queryClient = useQueryClient();
  const requestKey = useRef<string | null>(null);
  const idBase = useId();
  const [quantity, setQuantity] = useState("");
  const [fat, setFat] = useState("");
  const [temperatureC, setTemperatureC] = useState("");
  const [formError, setFormError] = useState<string | null>(null);

  useEffect(() => {
    if (!entry) {
      return;
    }
    setQuantity(entry.quantity_litres ?? "");
    setFat(entry.fat_percent ?? "");
    setTemperatureC(entry.temperature_c ?? "");
    setFormError(null);
    requestKey.current = null;
  }, [entry]);

  const submitEntry = useMutation({
    mutationFn: (target: MilkEntry) => {
      if (!requestKey.current) {
        requestKey.current = nextIdempotencyKey();
      }
      return clientRequest<MilkEntry>(
        backendPath("milk-entries"),
        withIdempotencyKey(requestKey.current, {
          method: "POST",
          body: JSON.stringify({
            animal_id: target.animal_id,
            session: target.session,
            quantity_litres: quantity,
            fat_percent: fat,
            temperature_c: temperatureC.trim(),
          }),
        }),
      );
    },
    onSuccess: async () => {
      requestKey.current = null;
      await queryClient.invalidateQueries({ queryKey: ["milk-entries"] });
      await queryClient.invalidateQueries({ queryKey: ["reports"] });
      onClose();
    },
    onError: (error) => {
      setFormError(error instanceof ApiError ? error.message : "Milk entry could not be saved");
    },
  });

  if (!entry) {
    return null;
  }

  const buffaloLabel = entry.animal_name ? `${entry.animal_no} · ${entry.animal_name}` : entry.animal_no;
  const sessionLabel = displayLabel(entry.session);
  const canSave = entry.status === "SUBMITTED" || entry.status === "STARTED";

  const litresId = `${idBase}-litres`;
  const fatId = `${idBase}-fat`;
  const tempId = `${idBase}-temp`;

  return (
    <ModalDialog open title={entry.status === "STARTED" ? "Continue milk" : "Edit milk"} onClose={onClose}>
      <form
        className={editModalFormClass}
        onSubmit={(event) => {
          event.preventDefault();
          if (!canSave) {
            setFormError("This record cannot be changed.");
            return;
          }
          submitEntry.mutate(entry);
        }}
      >
        <EditModalRecordCard
          rows={[
            { label: "Buffalo", value: buffaloLabel },
            { label: "Session", value: sessionLabel },
            { label: "Farm date", value: entry.farm_date },
            ...(entry.status === "STARTED"
              ? [{ label: "Milking", value: `Started ${farmClock(entry.milking_started_at)}` }]
              : []),
          ]}
        />
        <EditModalMeta>Change only the numbers below for this buffalo and session. Other rows in the table are not affected.</EditModalMeta>
        <EditModalField label="Milk (litres)" hint="బర్రె పాలు — L & mL" htmlFor={litresId}>
          <LitresMlSelect
            key={`edit-qty-${entry.id}`}
            id={litresId}
            value={quantity}
            onChange={setQuantity}
            minLitres={0}
            maxLitres={25}
            className={editModalInputClass}
            required
            allowOther
            otherPlaceholder="Enter litres (e.g. 4.25)"
          />
        </EditModalField>
        <EditModalField label="Fat (%)" hint="కొవ్వు %" htmlFor={fatId}>
          <DecimalSelect
            key={`edit-fat-${entry.id}`}
            id={fatId}
            value={fat}
            onChange={setFat}
            min={4}
            max={11}
            step={0.1}
            decimals={1}
            placeholder="Select fat %"
            suffix="%"
            className={editModalInputClass}
            required
            allowOther
            otherPlaceholder="Enter fat % (e.g. 3.5 or 12.2)"
          />
        </EditModalField>
        <EditModalField label="Body temp (°C)" hint="ఉష్ణోగ్రత" htmlFor={tempId} className={editModalSpan2}>
          <DecimalSelect
            id={tempId}
            value={temperatureC}
            onChange={setTemperatureC}
            min={30}
            max={45}
            step={0.1}
            decimals={1}
            placeholder="Select temperature"
            suffix="°C"
            className={editModalInputClass}
            required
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