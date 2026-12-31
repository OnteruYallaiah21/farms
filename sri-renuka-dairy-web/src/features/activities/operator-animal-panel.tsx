"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ClipboardList, PawPrint, Pencil, Search, Send } from "lucide-react";
import { useRef, useState } from "react";

import { ActionButton } from "@/components/action-button";
import { BreedField } from "@/components/breed-field";
import { PicklistOptions } from "@/components/picklist-options";
import { WeightField } from "@/components/weight-field";
import { barreFieldCaption } from "@/lib/breeds/breed-labels";
import { formatBreedLabel } from "@/lib/breeds/buffalo-breeds";
import { CollapsibleSection } from "@/components/collapsible-section";
import { EmptyPanel, ErrorPanel, LoadingPanel } from "@/components/status-panel";
import { backendPath, clientRequest, nextIdempotencyKey, withIdempotencyKey } from "@/lib/api/client";
import { ApiError } from "@/lib/api/errors";
import { ActorMeta, actorLabel, TimeMeta } from "@/components/record-meta";
import type { Animal, AnimalChangeRequest, Shed } from "@/lib/api/types";
import { displayLabel, farmDateTime } from "@/lib/labels";

const inputClass = "form-control";

export function OperatorAnimalPanel() {
  const animals = useQuery({
    queryKey: ["animals"],
    queryFn: () => clientRequest<Animal[]>(backendPath("animals?page=1&page_size=50")),
  });
  const sheds = useQuery({
    queryKey: ["sheds"],
    queryFn: () => clientRequest<Shed[]>(backendPath("sheds")),
  });
  const requests = useQuery({
    queryKey: ["animal-change-requests"],
    queryFn: () => clientRequest<AnimalChangeRequest[]>(backendPath("animal-change-requests?page=1&page_size=50")),
  });
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const selected = (animals.data?.data ?? []).find((animal) => animal.id === selectedId) ?? animals.data?.data?.[0] ?? null;

  if (animals.isLoading || sheds.isLoading || requests.isLoading) {
    return <LoadingPanel message="Loading animal details…" />;
  }
  if (animals.isError || sheds.isError || requests.isError) {
    return (
      <ErrorPanel
        title="Animal details unavailable"
        message={animals.error?.message ?? sheds.error?.message ?? requests.error?.message ?? "Could not load animals"}
      />
    );
  }

  const list = animals.data?.data ?? [];
  if (list.length === 0) {
    return <EmptyPanel title="No animals yet" message="Ask the admin to register an animal before requesting a correction." />;
  }

  return (
    <div className="space-y-4">
      <CollapsibleSection title="Find the animal" icon={Search}>
        <div className="table-scroll surface-card rounded-2xl">
          <table className="min-w-full text-left text-sm">
            <thead className="border-b border-[rgb(136_139_141_/_0.3)] bg-white text-[#63666A]">
              <tr>
                <th className="px-4 py-3 font-medium">Animal</th>
                <th className="px-4 py-3 font-medium">Species</th>
                <th className="px-4 py-3 font-medium">Shed</th>
              </tr>
            </thead>
            <tbody>
              {list.map((animal) => (
                <tr key={animal.id} className="border-t border-[rgb(136_139_141_/_0.3)]">
                  <td className="px-4 py-3">
                    <button type="button" className="link-contact underline" onClick={() => setSelectedId(animal.id)}>
                      {animal.animal_no}
                      {animal.name ? ` · ${animal.name}` : ""}
                    </button>
                  </td>
                  <td className="px-4 py-3">{displayLabel(animal.species)}</td>
                  <td className="px-4 py-3">{animal.shed_name}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </CollapsibleSection>
      {selected ? <CorrectionForm key={selected.id} animal={selected} sheds={sheds.data?.data ?? []} /> : null}
      <CollapsibleSection title="My correction requests" icon={ClipboardList}>
        {(requests.data?.data ?? []).length === 0 ? (
          <EmptyPanel title="No requests yet" message="Submitted corrections wait here until the admin decides." />
        ) : (
          <div className="table-scroll surface-card rounded-2xl">
            <table className="min-w-full text-left text-sm">
              <thead className="border-b border-[rgb(136_139_141_/_0.3)] bg-white text-[#63666A]">
                <tr>
                  <th className="px-4 py-3 font-medium">Animal</th>
                  <th className="px-4 py-3 font-medium">Reason</th>
                  <th className="px-4 py-3 font-medium">Requested by</th>
                  <th className="px-4 py-3 font-medium">Requested at</th>
                  <th className="px-4 py-3 font-medium">Decided by</th>
                  <th className="px-4 py-3 font-medium">Status</th>
                </tr>
              </thead>
              <tbody>
                {(requests.data?.data ?? []).map((item) => (
                  <tr key={item.id} className="border-t border-[rgb(136_139_141_/_0.3)]">
                    <td className="px-4 py-3">{item.animal_no}</td>
                    <td className="px-4 py-3">{item.reason}</td>
                    <td className="px-4 py-3">{actorLabel(item.requested_by)}</td>
                    <td className="px-4 py-3">{farmDateTime(item.created_at)}</td>
                    <td className="px-4 py-3">{item.decided_by ? actorLabel(item.decided_by) : "—"}</td>
                    <td className="px-4 py-3">{displayLabel(item.status)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </CollapsibleSection>
    </div>
  );
}

function CorrectionForm({ animal, sheds }: { animal: Animal; sheds: Shed[] }) {
  const queryClient = useQueryClient();
  const [earTag, setEarTag] = useState(animal.ear_tag ?? "");
  const [name, setName] = useState(animal.name ?? "");
  const [species, setSpecies] = useState(animal.species);
  const [sex, setSex] = useState(animal.sex);
  const [breed, setBreed] = useState(animal.breed ?? "");
  const [lifeStage, setLifeStage] = useState(animal.life_stage);
  const [dob, setDob] = useState(animal.dob ?? "");
  const [ageYears, setAgeYears] = useState(animal.age_years?.toString() ?? "");
  const [ageMonths, setAgeMonths] = useState(animal.age_months?.toString() ?? "");
  const [arrivalDate, setArrivalDate] = useState(animal.arrival_date);
  const [shedId, setShedId] = useState(animal.shed_id);
  const [colour, setColour] = useState(animal.colour ?? "");
  const [marks, setMarks] = useState(animal.marks ?? "");
  const [weight, setWeight] = useState(animal.initial_weight_kg ?? "");
  const [eligibility, setEligibility] = useState(animal.milk_eligibility);
  const [reason, setReason] = useState("");
  const [formError, setFormError] = useState<string | null>(null);
  const [savedMessage, setSavedMessage] = useState<string | null>(null);
  const requestKey = useRef<string | null>(null);

  const submit = useMutation({
    mutationFn: () => {
      if (!requestKey.current) {
        requestKey.current = nextIdempotencyKey();
      }
      return clientRequest<AnimalChangeRequest>(
        backendPath("animal-change-requests"),
        withIdempotencyKey(requestKey.current, {
          method: "POST",
          body: JSON.stringify({
            kind: "CORRECTION",
            animal_id: animal.id,
            reason,
            proposed_value: {
              animal_no: animal.animal_no,
              ear_tag: earTag,
              name,
              species,
              sex,
              breed,
              life_stage: lifeStage,
              dob,
              age_years: ageYears ? Number(ageYears) : null,
              age_months: ageMonths ? Number(ageMonths) : null,
              arrival_date: arrivalDate,
              shed_id: shedId,
              colour,
              marks,
              initial_weight_kg: weight,
              milk_eligibility: eligibility,
            },
          }),
        }),
      );
    },
    onSuccess: async () => {
      requestKey.current = null;
      setReason("");
      setFormError(null);
      setSavedMessage("Correction sent to the admin approval page.");
      await queryClient.invalidateQueries({ queryKey: ["animal-change-requests"] });
    },
    onError: (error) => {
      setSavedMessage(null);
      setFormError(error instanceof ApiError ? error.message : "Correction could not be submitted");
    },
  });

  return (
    <form
      className="space-y-4"
      onSubmit={(event) => {
        event.preventDefault();
        submit.mutate();
      }}
    >
      <CollapsibleSection title="Current animal details" icon={PawPrint}>
        <div className="grid gap-2 text-sm text-[#63666A] sm:grid-cols-2">
          <p>Animal number: {animal.animal_no}</p>
          <p>Ear tag: {animal.ear_tag || "Not recorded"}</p>
          <p>Name: {animal.name || "Not recorded"}</p>
          <p>Species: {displayLabel(animal.species)}</p>
          <p>Sex: {displayLabel(animal.sex)}</p>
          <p>
            {barreFieldCaption(animal.species)}: {formatBreedLabel(animal.breed)}
          </p>
          <p>Life stage: {displayLabel(animal.life_stage)}</p>
          <p>Origin: {displayLabel(animal.origin)}</p>
          <p>Arrival: {animal.arrival_date}</p>
          <p>Age: {animal.dob || `${animal.age_years ?? "-"} years`}</p>
          <p>Shed: {animal.shed_name}</p>
          <p>Weight: {animal.initial_weight_kg ? `${animal.initial_weight_kg} kg` : "Not recorded"}</p>
          <p>Milk: {displayLabel(animal.milk_eligibility)}</p>
          <p>Status: {displayLabel(animal.status)}</p>
          <p>Colour: {animal.colour || "Not recorded"}</p>
          <p>Marks: {animal.marks || "Not recorded"}</p>
          <ActorMeta label="Registered by" actor={animal.created_by} />
          <TimeMeta label="Registered at" value={animal.created_at} />
        </div>
      </CollapsibleSection>
      <CollapsibleSection title="Corrected details" icon={Pencil}>
        <div className="grid gap-3 md:grid-cols-2">
          <input className={inputClass} value={animal.animal_no} readOnly aria-label="Animal number" />
          <input className={inputClass} value={earTag} onChange={(event) => setEarTag(event.target.value)} placeholder="Ear tag" />
          <input className={inputClass} value={name} onChange={(event) => setName(event.target.value)} placeholder="Name" />
          <select className={inputClass} value={species} onChange={(event) => setSpecies(event.target.value)} aria-label="Species">
            <PicklistOptions list="species" />
          </select>
          <select className={inputClass} value={sex} onChange={(event) => setSex(event.target.value)} aria-label="Sex">
            <PicklistOptions list="sex" />
          </select>
          <BreedField species={species} value={breed} onChange={setBreed} />
          <select className={inputClass} value={lifeStage} onChange={(event) => setLifeStage(event.target.value)} aria-label="Life stage">
            <PicklistOptions list="lifeStage" />
          </select>
          <input className={inputClass} type="date" value={dob} onChange={(event) => setDob(event.target.value)} />
          <input className={inputClass} value={ageYears} onChange={(event) => setAgeYears(event.target.value)} placeholder="Age years" />
          <input className={inputClass} value={ageMonths} onChange={(event) => setAgeMonths(event.target.value)} placeholder="Age months" />
          <input className={inputClass} type="date" value={arrivalDate} onChange={(event) => setArrivalDate(event.target.value)} required />
          <select className={inputClass} value={shedId} onChange={(event) => setShedId(event.target.value)} required>
            {sheds.map((shed) => (
              <option key={shed.id} value={shed.id}>
                {shed.name}
              </option>
            ))}
          </select>
          <select className={inputClass} value={colour || "Black"} onChange={(event) => setColour(event.target.value)} aria-label="Colour">
            <PicklistOptions list="animalColour" />
            {colour && !["Black", "Grey", "Brown", "White", "Mixed"].includes(colour) ? (
              <option value={colour}>{colour}</option>
            ) : null}
          </select>
          <select className={inputClass} value={marks || "None"} onChange={(event) => setMarks(event.target.value)} aria-label="Marks">
            <PicklistOptions list="animalMarks" />
            {marks && !["None", "White forehead", "White legs", "White tail", "Horn marks", "Other"].includes(marks) ? (
              <option value={marks}>{marks}</option>
            ) : null}
          </select>
          <WeightField
            list={animal.life_stage === "CALF" ? "calfWeightKg" : "adultWeightKg"}
            value={weight}
            onChange={setWeight}
            ariaLabel="Weight kg"
          />
          <select className={inputClass} value={eligibility} onChange={(event) => setEligibility(event.target.value)} aria-label="Milk eligibility">
            <PicklistOptions list="milkEligibility" />
          </select>
          <textarea
            className={`${inputClass} min-h-24 md:col-span-2`}
            value={reason}
            onChange={(event) => setReason(event.target.value)}
            placeholder="What is wrong and what should change"
            required
            minLength={3}
          />
        </div>
      </CollapsibleSection>
      <ActionButton
        type="submit"
        icon={Send}
        loading={submit.isPending}
        loadingLabel="Sending…"
        className="btn btn-primary w-full sm:w-fit"
      >
        Send correction for admin approval
      </ActionButton>
      {formError ? <p className="text-sm text-[#9b3d2f]">{formError}</p> : null}
      {savedMessage ? <p className="text-sm text-[#00B388]">{savedMessage}</p> : null}
    </form>
  );
}
