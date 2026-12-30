"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Save, Stethoscope } from "lucide-react";
import { useState } from "react";

import { ActionButton } from "@/components/action-button";
import { PicklistOptions } from "@/components/picklist-options";
import { CollapsibleSection } from "@/components/collapsible-section";
import { EmptyPanel, LoadingPanel } from "@/components/status-panel";
import { backendPath, clientRequest, nextIdempotencyKey, withIdempotencyKey } from "@/lib/api/client";
import { ApiError } from "@/lib/api/errors";
import type { Animal, DailyActivityEntry } from "@/lib/api/types";
import { displayLabel, farmClock } from "@/lib/labels";

const inputClass = "form-control";

const intakeOptions = ["NORMAL", "LESS_THAN_USUAL", "NOT_EATING", "NOT_OBSERVED"] as const;
const waterOptions = ["NORMAL", "LESS_THAN_USUAL", "EXCESSIVE", "NOT_OBSERVED"] as const;
const behaviourOptions = ["NORMAL", "UNUSUAL", "WEAK", "RESTLESS", "OTHER"] as const;

function animalLabel(animal: Animal) {
  return animal.name ? `${animal.animal_no} · ${animal.name}` : animal.animal_no;
}

export function DailyCarePanel({ canSubmit = true }: { canSubmit?: boolean }) {
  const queryClient = useQueryClient();
  const animals = useQuery({
    queryKey: ["animals", "daily-active"],
    queryFn: () => clientRequest<Animal[]>(backendPath("animals?status=ACTIVE&page=1&page_size=100")),
  });
  const [animalId, setAnimalId] = useState("");
  const [session, setSession] = useState("MORNING");
  const [temperature, setTemperature] = useState("");
  const [weight, setWeight] = useState("");
  const [feedIntake, setFeedIntake] = useState<(typeof intakeOptions)[number]>("NOT_OBSERVED");
  const [waterIntake, setWaterIntake] = useState<(typeof waterOptions)[number]>("NOT_OBSERVED");
  const [behaviour, setBehaviour] = useState<(typeof behaviourOptions)[number]>("NORMAL");
  const [abnormal, setAbnormal] = useState(false);
  const [abnormalNotes, setAbnormalNotes] = useState("");
  const [remarks, setRemarks] = useState("");
  const [formError, setFormError] = useState<string | null>(null);
  const [savedMessage, setSavedMessage] = useState<string | null>(null);

  const entries = useQuery({
    queryKey: ["daily-activities"],
    queryFn: () => clientRequest<DailyActivityEntry[]>(backendPath("daily-activities?page=1&page_size=50")),
  });

  const submit = useMutation({
    mutationFn: (key: string) =>
      clientRequest<DailyActivityEntry>(
        backendPath("daily-activities"),
        withIdempotencyKey(key, {
          method: "POST",
          body: JSON.stringify({
            animal_id: animalId,
            session,
            temperature_c: temperature || undefined,
            weight_kg: weight || undefined,
            feed_intake: feedIntake,
            water_intake: waterIntake,
            behaviour,
            abnormal_observed: abnormal,
            abnormal_notes: abnormalNotes || undefined,
            remarks: remarks || undefined,
          }),
        }),
      ),
    onSuccess: async (result) => {
      setSavedMessage(
        `Saved ${result.data.session.toLowerCase()} care notes for ${result.data.animal_no} at ${farmClock(result.data.recorded_at)}.`,
      );
      setFormError(null);
      setTemperature("");
      setWeight("");
      setAbnormalNotes("");
      setRemarks("");
      setAbnormal(false);
      await queryClient.invalidateQueries({ queryKey: ["daily-activities"] });
    },
    onError: (error) => {
      setSavedMessage(null);
      setFormError(error instanceof ApiError ? error.message : "Could not save care notes");
    },
  });

  if (animals.isLoading) {
    return <LoadingPanel message="Loading animals…" />;
  }

  const activeAnimals = animals.data?.data ?? [];
  const rows = entries.data?.data ?? [];

  return (
    <div className="space-y-4">
      <CollapsibleSection title="Feed & water observation · ఆహార స్థితి" icon={Stethoscope} defaultOpen={!canSubmit}>
        <p className="mb-4 text-sm text-[#63666A]">
          Separate from milk litres and fodder kg. Record whether the animal ate and drank normally, plus temperature, weight, and behaviour.
          Use the Milk management tab for barre milk.
        </p>
        {canSubmit ? (
          <form
            className="space-y-4"
            onSubmit={(event) => {
              event.preventDefault();
              if (!animalId) {
                setFormError("Choose an animal.");
                return;
              }
              if (abnormal && !abnormalNotes.trim()) {
                setFormError("Describe the abnormal observation.");
                return;
              }
              submit.mutate(nextIdempotencyKey());
            }}
          >
            <div className="grid gap-3 md:grid-cols-2">
              <select className={inputClass} value={animalId} onChange={(e) => setAnimalId(e.target.value)} required>
                <option value="">Select animal · జంతువు ఎంచుకోండి</option>
                {activeAnimals.map((animal) => (
                  <option key={animal.id} value={animal.id}>
                    {animalLabel(animal)}
                  </option>
                ))}
              </select>
              <select
                className={inputClass}
                value={session}
                onChange={(e) => setSession(e.target.value)}
                aria-label="Session"
              >
                <PicklistOptions list="session" />
              </select>
              <input
                className={inputClass}
                value={temperature}
                onChange={(e) => setTemperature(e.target.value)}
                placeholder="Temperature (°C) · ఉష్ణోగ్రత"
              />
              <input
                className={inputClass}
                value={weight}
                onChange={(e) => setWeight(e.target.value)}
                placeholder="Weight (kg) if measured · బరువు"
              />
              <label className="form-label">
                Feed intake (ate well?) · తిన్నదా
                <select
                  className={`${inputClass} mt-1 w-full`}
                  value={feedIntake}
                  onChange={(e) => setFeedIntake(e.target.value as typeof feedIntake)}
                >
                  <PicklistOptions list="feedIntake" />
                </select>
              </label>
              <label className="form-label">
                Water intake · నీరు
                <select
                  className={`${inputClass} mt-1 w-full`}
                  value={waterIntake}
                  onChange={(e) => setWaterIntake(e.target.value as typeof waterIntake)}
                >
                  <PicklistOptions list="waterIntake" />
                </select>
              </label>
              <label className="form-label md:col-span-2">
                Behaviour · ప్రవర్తన
                <select
                  className={`${inputClass} mt-1 w-full`}
                  value={behaviour}
                  onChange={(e) => setBehaviour(e.target.value as typeof behaviour)}
                >
                  <PicklistOptions list="behaviour" />
                </select>
              </label>
              <label className="flex items-center gap-2 text-sm text-[#00313C]">
                <input type="checkbox" checked={abnormal} onChange={(e) => setAbnormal(e.target.checked)} />
                Abnormal observed · అసాధారణం
              </label>
              {abnormal ? (
                <input
                  className={`${inputClass} md:col-span-2`}
                  value={abnormalNotes}
                  onChange={(e) => setAbnormalNotes(e.target.value)}
                  placeholder="Abnormal observation (required)"
                  required
                />
              ) : null}
              <textarea
                className={`${inputClass} md:col-span-2`}
                value={remarks}
                onChange={(e) => setRemarks(e.target.value)}
                placeholder="Remarks · గమనిక"
                rows={2}
              />
            </div>
            {formError ? <p className="text-sm text-[#9b3d2f]">{formError}</p> : null}
            {savedMessage ? <p className="text-sm text-[#00B2A9]">{savedMessage}</p> : null}
            <ActionButton type="submit" icon={Save} loading={submit.isPending}>
              Save care notes
            </ActionButton>
          </form>
        ) : (
          <p className="text-sm leading-7 text-[#63666A]">
            Supervisors enter feed and water observations in this tab; fodder kg is recorded above on the same Feed management tab.
          </p>
        )}
      </CollapsibleSection>

      {entries.isLoading ? (
        <LoadingPanel message="Loading care records…" />
      ) : rows.length === 0 ? (
        <EmptyPanel title="No care notes yet" message="Submitted morning and evening observations will appear here." />
      ) : (
        <div className="surface-card overflow-hidden rounded-[1.6rem]">
          <div className="table-scroll">
            <table className="min-w-full text-left text-sm">
              <thead className="bg-[#F4F7F8] text-[#63666A]">
                <tr>
                  <th className="px-4 py-3 font-medium">Animal</th>
                  <th className="px-4 py-3 font-medium">Period</th>
                  <th className="px-4 py-3 font-medium">Temp / weight</th>
                  <th className="px-4 py-3 font-medium">Ate / water</th>
                  <th className="px-4 py-3 font-medium">Behaviour</th>
                  <th className="px-4 py-3 font-medium">Abnormal</th>
                </tr>
              </thead>
              <tbody>
                {rows.map((entry) => (
                  <tr key={entry.id} className="border-t border-[rgb(136_139_141_/_0.15)]">
                    <td className="px-4 py-3">
                      {entry.animal_name ? `${entry.animal_no} · ${entry.animal_name}` : entry.animal_no}
                    </td>
                    <td className="px-4 py-3">{displayLabel(entry.session)}</td>
                    <td className="px-4 py-3">
                      {entry.temperature_c ? `${entry.temperature_c} °C` : "—"}
                      {entry.weight_kg ? ` · ${entry.weight_kg} kg` : ""}
                    </td>
                    <td className="px-4 py-3">
                      {displayLabel(entry.feed_intake)} / {displayLabel(entry.water_intake)}
                    </td>
                    <td className="px-4 py-3">{displayLabel(entry.behaviour)}</td>
                    <td className="px-4 py-3">{entry.abnormal_observed ? "Yes" : "No"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}
    </div>
  );
}