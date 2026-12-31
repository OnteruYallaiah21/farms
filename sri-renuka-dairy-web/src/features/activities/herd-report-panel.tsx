"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Camera, ClipboardPlus, Send } from "lucide-react";
import { useEffect, useMemo, useRef, useState } from "react";

import { ActionButton } from "@/components/action-button";
import { CollapsibleSection } from "@/components/collapsible-section";
import { PicklistOptions } from "@/components/picklist-options";
import { ActorMeta, TimeMeta } from "@/components/record-meta";
import { ReportPhoto } from "@/components/report-photo";
import { EmptyPanel, ErrorPanel, LoadingPanel } from "@/components/status-panel";
import { backendPath, clientRequest, nextIdempotencyKey, withIdempotencyKey } from "@/lib/api/client";
import { ApiError } from "@/lib/api/errors";
import type { Animal, HerdReport } from "@/lib/api/types";
import { displayLabel } from "@/lib/labels";

const inputClass = "form-control";

type HerdReportKind = "INCIDENT" | "BIRTH" | "DEATH";

const kindHints: Record<HerdReportKind, string> = {
  INCIDENT:
    "Health issue — injured or sick buffalo. Milk and feed stay closed until the animal is active again.",
  BIRTH: "Birth — choose the mother. She stays available for milk and feed.",
  DEATH: "Death — milk and feed cannot be entered for this animal after you submit.",
};

const notesPlaceholder: Record<HerdReportKind, string> = {
  INCIDENT: "Describe the injury, illness, or what you observed",
  BIRTH: "When and where the calf was born, condition, etc.",
  DEATH: "When and where you found the animal, circumstances if known",
};

function animalLabel(animal: Animal): string {
  return animal.name ? `${animal.animal_no} · ${animal.name}` : animal.animal_no;
}

export function HerdReportPanel({
  canSubmit = true,
  standalone = false,
}: {
  canSubmit?: boolean;
  standalone?: boolean;
}) {
  const animals = useQuery({
    queryKey: ["animals"],
    queryFn: () => clientRequest<Animal[]>(backendPath("animals?page=1&page_size=50")),
  });
  const reports = useQuery({
    queryKey: ["herd-reports"],
    queryFn: () => clientRequest<HerdReport[]>(backendPath("herd-reports?page=1&page_size=50")),
  });

  if (animals.isLoading || reports.isLoading) {
    return <LoadingPanel message="Loading reports…" />;
  }
  if (animals.isError || reports.isError) {
    return (
      <ErrorPanel
        title="Reports unavailable"
        message={animals.error?.message ?? reports.error?.message ?? "Could not load reports"}
      />
    );
  }

  const list = reports.data?.data ?? [];

  return (
    <div className="space-y-4">
      {canSubmit ? (
        <CollapsibleSection title="New report" icon={ClipboardPlus} defaultOpen>
          <UnifiedReportForm animals={animals.data?.data ?? []} />
        </CollapsibleSection>
      ) : (
        <p className="text-sm leading-7 text-[#63666A]">
          Health, birth, and death reports appear here with the person who submitted them. Reported and dead
          buffaloes are not active, so milk and feed cannot be entered for them.
        </p>
      )}
      <CollapsibleSection title="Submitted reports" icon={Camera} defaultOpen={standalone}>
        {list.length === 0 ? (
          <EmptyPanel
            title="No reports yet"
            message="Health issue, birth, and death reports will appear here with the attached photo."
          />
        ) : (
          <div className="space-y-4">
            {list.map((report) => (
              <CollapsibleSection
                key={report.id}
                title={`${displayLabel(report.kind)} · ${report.animal_no}${report.animal_name ? ` · ${report.animal_name}` : ""}`}
                icon={Camera}
                defaultOpen={false}
              >
                <article>
                  <p className="text-sm text-[#63666A]">{report.farm_date}</p>
                  <div className="mt-2 space-y-1">
                    <ActorMeta label="Reported by" actor={report.reported_by} />
                    <TimeMeta label="Reported at" value={report.reported_at} />
                    <p className="text-sm text-[#63666A]">
                      Photo: {report.image_content_type} · {(report.image_size_bytes / 1024).toFixed(1)} KB
                    </p>
                  </div>
                  {report.kind === "INCIDENT" && report.temperature_c ? (
                    <p className="mt-2 text-sm text-[#63666A]">Temperature: {report.temperature_c} °C</p>
                  ) : null}
                  {report.kind === "BIRTH" && report.calf_no ? (
                    <p className="mt-2 text-sm text-[#63666A]">
                      Calf: {report.calf_no}
                      {report.calf_name ? ` · ${report.calf_name}` : ""}
                    </p>
                  ) : null}
                  <p className="mt-2 text-sm leading-6 text-[#63666A]">{report.notes}</p>
                  <ReportPhoto
                    src={backendPath(`herd-reports/${report.id}/image`)}
                    alt={`${displayLabel(report.kind)} photo for ${report.animal_no}`}
                  />
                </article>
              </CollapsibleSection>
            ))}
          </div>
        )}
      </CollapsibleSection>
    </div>
  );
}

function UnifiedReportForm({ animals }: { animals: Animal[] }) {
  const queryClient = useQueryClient();
  const [kind, setKind] = useState<HerdReportKind>("INCIDENT");
  const eligible = useMemo(() => {
    return animals.filter((animal) => {
      if (animal.status === "DRAFT" || animal.status === "EXITED" || animal.status === "DEAD") {
        return false;
      }
      if (kind === "BIRTH") {
        return animal.sex === "FEMALE" && animal.life_stage !== "CALF";
      }
      return true;
    });
  }, [animals, kind]);

  const [animalId, setAnimalId] = useState("");
  const [calfId, setCalfId] = useState("");
  const [temperatureC, setTemperatureC] = useState("");
  const [notes, setNotes] = useState("");
  const [image, setImage] = useState<File | null>(null);
  const [formError, setFormError] = useState<string | null>(null);
  const [savedMessage, setSavedMessage] = useState<string | null>(null);
  const requestKey = useRef<string | null>(null);

  const selectedId = animalId && eligible.some((a) => a.id === animalId) ? animalId : eligible[0]?.id ?? "";
  const associatedCalves = useMemo(() => {
    if (kind !== "BIRTH" || !selectedId) {
      return [];
    }
    return animals.filter(
      (animal) =>
        animal.dam_id === selectedId &&
        animal.status !== "DRAFT" &&
        animal.status !== "EXITED" &&
        animal.status !== "DEAD",
    );
  }, [animals, kind, selectedId]);
  const selectedCalfId =
    calfId && associatedCalves.some((calf) => calf.id === calfId) ? calfId : associatedCalves[0]?.id ?? "";

  useEffect(() => {
    if (animalId && !eligible.some((a) => a.id === animalId)) {
      setAnimalId("");
    }
  }, [eligible, animalId]);

  const submit = useMutation({
    mutationFn: () => {
      if (!requestKey.current) {
        requestKey.current = nextIdempotencyKey();
      }
      const body = new FormData();
      body.set("kind", kind);
      body.set("animal_id", selectedId);
      if (kind === "BIRTH" && selectedCalfId) {
        body.set("calf_id", selectedCalfId);
      }
      body.set("notes", notes);
      if (kind === "INCIDENT") {
        body.set("temperature_c", temperatureC.trim());
      }
      if (image) {
        body.set("image", image);
      }
      return clientRequest<HerdReport>(
        backendPath("herd-reports"),
        withIdempotencyKey(requestKey.current, {
          method: "POST",
          body,
        }),
      );
    },
    onSuccess: async (result) => {
      requestKey.current = null;
      setNotes("");
      setTemperatureC("");
      setImage(null);
      setFormError(null);
      setSavedMessage(
        result.data.kind === "BIRTH"
          ? `Birth report saved for ${result.data.animal_no}${result.data.calf_no ? ` · calf ${result.data.calf_no}` : ""}.`
          : `${displayLabel(result.data.kind)} report saved for ${result.data.animal_no}.`,
      );
      await queryClient.invalidateQueries({ queryKey: ["herd-reports"] });
      await queryClient.invalidateQueries({ queryKey: ["animals"] });
      await queryClient.invalidateQueries({ queryKey: ["animal-history", result.data.animal_id] });
      if (result.data.calf_id) {
        await queryClient.invalidateQueries({ queryKey: ["animal-history", result.data.calf_id] });
      }
    },
    onError: (error) => {
      setSavedMessage(null);
      setFormError(error instanceof ApiError ? error.message : "Report could not be submitted");
    },
  });

  return (
    <form
      className="grid gap-3"
      onSubmit={(event) => {
        event.preventDefault();
        if (!selectedId) {
          setFormError(
            kind === "BIRTH"
              ? "Select a mother buffalo before submitting."
              : "Select an animal before submitting the report.",
          );
          return;
        }
        if (kind === "INCIDENT" && !temperatureC.trim()) {
          setFormError("Enter body temperature (°C) for a health issue report.");
          return;
        }
        if (!image) {
          setFormError("Attach a photo with this report.");
          return;
        }
        submit.mutate();
      }}
    >
      <label className="form-label">
        Report type
        <select
          className={`${inputClass} mt-1 w-full`}
          value={kind}
          onChange={(event) => {
            const next = event.target.value as HerdReportKind;
            setKind(next);
            if (next !== "INCIDENT") {
              setTemperatureC("");
            }
            setFormError(null);
            setSavedMessage(null);
          }}
          required
        >
          <PicklistOptions list="herdReportKind" />
        </select>
      </label>
      <p className="text-sm leading-7 text-[#63666A]" role="status">
        {kindHints[kind]}
      </p>
      <label className="form-label">
        {kind === "BIRTH" ? "Mother" : "Animal"}
        <select
          className={`${inputClass} mt-1 w-full`}
          value={selectedId}
          onChange={(event) => setAnimalId(event.target.value)}
          required
          disabled={eligible.length === 0}
        >
          {eligible.length === 0 ? (
            <option value="">
              {kind === "BIRTH" ? "No eligible mothers on file" : "No eligible animals on file"}
            </option>
          ) : (
            eligible.map((animal) => (
              <option key={animal.id} value={animal.id}>
                {animalLabel(animal)}
              </option>
            ))
          )}
        </select>
      </label>
      {kind === "BIRTH" ? (
        <label className="form-label">
          Associated calf
          <select
            className={`${inputClass} mt-1 w-full`}
            value={selectedCalfId}
            onChange={(event) => setCalfId(event.target.value)}
          >
            <option value="">No calf selected yet</option>
            {associatedCalves.map((calf) => (
              <option key={calf.id} value={calf.id}>
                {animalLabel(calf)}
              </option>
            ))}
          </select>
        </label>
      ) : null}
      {kind === "INCIDENT" ? (
        <label className="form-label">
          Temperature (°C)
          <input
            className={`${inputClass} mt-1 w-full`}
            type="text"
            inputMode="decimal"
            value={temperatureC}
            onChange={(event) => setTemperatureC(event.target.value)}
            placeholder="e.g. 39.5"
            required
          />
        </label>
      ) : null}
      <label className="form-label">
        {kind === "DEATH" ? "Circumstances" : kind === "BIRTH" ? "Birth details" : "What happened"}
        <textarea
          className={`${inputClass} mt-1 min-h-24 w-full`}
          value={notes}
          onChange={(event) => setNotes(event.target.value)}
          placeholder={notesPlaceholder[kind]}
          required
          minLength={3}
        />
      </label>
      <label className="form-label">
        Photo
        <input
          className={`${inputClass} mt-1 w-full`}
          type="file"
          accept="image/jpeg,image/png"
          onChange={(event) => setImage(event.target.files?.[0] ?? null)}
          required
        />
      </label>
      <ActionButton
        type="submit"
        icon={Send}
        loading={submit.isPending}
        loadingLabel="Submitting…"
        className="btn btn-primary w-full sm:w-fit"
        disabled={eligible.length === 0}
      >
        Submit report
      </ActionButton>
      {formError ? <p className="text-sm text-[#9b3d2f]">{formError}</p> : null}
      {savedMessage ? <p className="text-sm text-[#00B388]">{savedMessage}</p> : null}
    </form>
  );
}