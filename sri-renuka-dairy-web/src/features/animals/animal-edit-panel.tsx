"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Pencil, Save } from "lucide-react";
import { useRef, useState } from "react";

import { ActionButton } from "@/components/action-button";
import { BreedField } from "@/components/breed-field";
import { PicklistOptions } from "@/components/picklist-options";
import { WeightField } from "@/components/weight-field";
import { backendPath, clientRequest, nextIdempotencyKey, withIdempotencyKey } from "@/lib/api/client";
import { ApiError } from "@/lib/api/errors";
import type { Animal, Shed } from "@/lib/api/types";
import { barreFieldCaption } from "@/lib/breeds/breed-labels";

const inputClass = "form-control";
const colourValues = ["Black", "Grey", "Brown", "White", "Mixed"];
const markValues = ["None", "White forehead", "White legs", "White tail", "Horn marks", "Other"];

function normalizeKg(raw: string | null | undefined): string {
  const trimmed = (raw ?? "").trim();
  if (!trimmed) {
    return "";
  }
  const value = Number(trimmed);
  if (!Number.isFinite(value)) {
    return trimmed;
  }
  return String(value);
}

function isPositiveWeight(raw: string): boolean {
  const trimmed = raw.trim();
  if (!trimmed) {
    return true;
  }
  return /^(?:[1-9][0-9]*|0)(?:\.[0-9]{1,3})?$/.test(trimmed) && Number(trimmed) > 0;
}

export function AnimalEditPanel({
  animal,
  onCancel,
  onSaved,
}: {
  animal: Animal;
  onCancel: () => void;
  onSaved: () => void;
}) {
  const queryClient = useQueryClient();
  const sheds = useQuery({
    queryKey: ["sheds"],
    queryFn: () => clientRequest<Shed[]>(backendPath("sheds")),
  });
  const herd = useQuery({
    queryKey: ["animals"],
    queryFn: () => clientRequest<Animal[]>(backendPath("animals?page=1&page_size=100")),
  });
  const [earTag, setEarTag] = useState(animal.ear_tag ?? "");
  const [name, setName] = useState(animal.name ?? "");
  const [species, setSpecies] = useState(animal.species);
  const [sex, setSex] = useState(animal.sex);
  const [breed, setBreed] = useState(animal.breed ?? "");
  const [lifeStage, setLifeStage] = useState(animal.life_stage);
  const [dob, setDob] = useState(animal.dob ?? "");
  const [arrivalDate, setArrivalDate] = useState(animal.arrival_date);
  const [shedId, setShedId] = useState(animal.shed_id);
  const [colour, setColour] = useState(animal.colour || "Black");
  const [marks, setMarks] = useState(animal.marks || "None");
  const [weight, setWeight] = useState(normalizeKg(animal.initial_weight_kg));
  const [eligibility, setEligibility] = useState(animal.milk_eligibility);
  const [damId, setDamId] = useState(animal.dam_id ?? "");
  const [reason, setReason] = useState("Updated animal details");
  const [formError, setFormError] = useState<string | null>(null);
  const requestKey = useRef<string | null>(null);

  const save = useMutation({
    mutationFn: () => {
      if (!isPositiveWeight(weight)) {
        throw new ApiError(422, null, "Weight must be a positive number of kilograms.");
      }
      if (!requestKey.current) {
        requestKey.current = nextIdempotencyKey();
      }
      return clientRequest<Animal>(
        backendPath(`animals/${animal.id}`),
        withIdempotencyKey(requestKey.current, {
          method: "PATCH",
          body: JSON.stringify({
            ear_tag: earTag,
            name,
            species,
            sex,
            breed,
            life_stage: lifeStage,
            dob,
            arrival_date: arrivalDate,
            shed_id: shedId,
            colour,
            marks,
            initial_weight_kg: weight,
            milk_eligibility: eligibility,
            dam_id: damId || undefined,
            reason: reason.trim() || "Updated animal details",
            expected_version: animal.version,
            version: animal.version,
          }),
        }),
      );
    },
    onSuccess: async () => {
      requestKey.current = null;
      setFormError(null);
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ["animal-history", animal.id] }),
        queryClient.invalidateQueries({ queryKey: ["animal-history"] }),
        queryClient.invalidateQueries({ queryKey: ["animals"] }),
        queryClient.invalidateQueries({ queryKey: ["animal-purchase", animal.id] }),
      ]);
      onSaved();
    },
    onError: (error) => {
      setFormError(error instanceof ApiError ? error.message : "Animal details could not be saved");
    },
  });

  if (sheds.isLoading) {
    return <p className="text-sm text-[#63666A]">Loading sheds…</p>;
  }
  if (sheds.isError) {
    return <p className="text-sm text-[#9b3d2f]">{sheds.error?.message ?? "Could not load sheds"}</p>;
  }

  return (
    <form
      className="space-y-4"
      onSubmit={(event) => {
        event.preventDefault();
        save.mutate();
      }}
    >
      <p className="text-sm text-[#63666A]">
        Animal number <span className="font-medium text-[#00786C]">{animal.animal_no}</span> stays permanent. Change any
        other buffalo details and save.
      </p>
      <div className="grid gap-3 md:grid-cols-2">
        <label className="space-y-1 text-sm">
          <span className="font-medium text-[#00313C]">Animal number</span>
          <input className={inputClass} value={animal.animal_no} readOnly aria-label="Animal number" />
        </label>
        <label className="space-y-1 text-sm">
          <span className="font-medium text-[#00313C]">Ear tag</span>
          <input className={inputClass} value={earTag} onChange={(event) => setEarTag(event.target.value)} />
        </label>
        <label className="space-y-1 text-sm">
          <span className="font-medium text-[#00313C]">Name</span>
          <input className={inputClass} value={name} onChange={(event) => setName(event.target.value)} />
        </label>
        <label className="space-y-1 text-sm">
          <span className="font-medium text-[#00313C]">Species</span>
          <select className={inputClass} value={species} onChange={(event) => setSpecies(event.target.value)}>
            <PicklistOptions list="species" />
          </select>
        </label>
        <label className="space-y-1 text-sm">
          <span className="font-medium text-[#00313C]">Sex</span>
          <select className={inputClass} value={sex} onChange={(event) => setSex(event.target.value)}>
            <PicklistOptions list="sex" />
          </select>
        </label>
        <label className="space-y-1 text-sm">
          <span className="font-medium text-[#00313C]">{barreFieldCaption(species)}</span>
          <BreedField species={species} value={breed} onChange={setBreed} />
        </label>
        <label className="space-y-1 text-sm">
          <span className="font-medium text-[#00313C]">Life stage</span>
          <select className={inputClass} value={lifeStage} onChange={(event) => setLifeStage(event.target.value)}>
            <PicklistOptions list="lifeStage" />
          </select>
        </label>
        <label className="space-y-1 text-sm">
          <span className="font-medium text-[#00313C]">Date of birth</span>
          <input className={inputClass} type="date" value={dob} onChange={(event) => setDob(event.target.value)} />
        </label>
        <label className="space-y-1 text-sm">
          <span className="font-medium text-[#00313C]">Arrival date</span>
          <input
            className={inputClass}
            type="date"
            value={arrivalDate}
            onChange={(event) => setArrivalDate(event.target.value)}
            required
          />
        </label>
        {lifeStage === "CALF" || animal.origin === "BORN_HERE" ? (
          <label className="space-y-1 text-sm">
            <span className="font-medium text-[#00313C]">Mother buffalo</span>
            <select className={inputClass} value={damId} onChange={(event) => setDamId(event.target.value)}>
              <option value="">Not associated</option>
              {(herd.data?.data ?? [])
                .filter((item) => item.id !== animal.id && item.sex === "FEMALE" && item.life_stage !== "CALF")
                .map((item) => (
                  <option key={item.id} value={item.id}>
                    {item.animal_no}
                    {item.name ? ` · ${item.name}` : ""}
                  </option>
                ))}
            </select>
          </label>
        ) : null}
        <label className="space-y-1 text-sm">
          <span className="font-medium text-[#00313C]">Shed</span>
          <select className={inputClass} value={shedId} onChange={(event) => setShedId(event.target.value)} required>
            {(sheds.data?.data ?? []).map((shed) => (
              <option key={shed.id} value={shed.id}>
                {shed.name}
              </option>
            ))}
          </select>
        </label>
        <label className="space-y-1 text-sm">
          <span className="font-medium text-[#00313C]">Colour</span>
          <select className={inputClass} value={colour} onChange={(event) => setColour(event.target.value)}>
            <PicklistOptions list="animalColour" />
            {colour && !colourValues.includes(colour) ? <option value={colour}>{colour}</option> : null}
          </select>
        </label>
        <label className="space-y-1 text-sm">
          <span className="font-medium text-[#00313C]">Marks</span>
          <select className={inputClass} value={marks} onChange={(event) => setMarks(event.target.value)}>
            <PicklistOptions list="animalMarks" />
            {marks && !markValues.includes(marks) ? <option value={marks}>{marks}</option> : null}
          </select>
        </label>
        <label className="space-y-1 text-sm">
          <span className="font-medium text-[#00313C]">Weight (kg)</span>
          <WeightField
            list={lifeStage === "CALF" ? "calfWeightKg" : "adultWeightKg"}
            value={weight}
            onChange={setWeight}
            ariaLabel="Weight kg"
          />
        </label>
        <label className="space-y-1 text-sm">
          <span className="font-medium text-[#00313C]">Milk</span>
          <select className={inputClass} value={eligibility} onChange={(event) => setEligibility(event.target.value)}>
            <PicklistOptions list="milkEligibility" />
          </select>
        </label>
        <label className="space-y-1 text-sm md:col-span-2">
          <span className="font-medium text-[#00313C]">Reason</span>
          <input
            className={inputClass}
            value={reason}
            onChange={(event) => setReason(event.target.value)}
            minLength={3}
            required
          />
        </label>
      </div>
      <div className="flex flex-wrap gap-2">
        <ActionButton
          type="submit"
          icon={Save}
          loading={save.isPending}
          loadingLabel="Saving…"
          className="btn btn-primary"
        >
          Save changes
        </ActionButton>
        <ActionButton type="button" icon={Pencil} className="btn btn-secondary" onClick={onCancel}>
          Cancel
        </ActionButton>
      </div>
      {formError ? <p className="text-sm text-[#9b3d2f]">{formError}</p> : null}
    </form>
  );
}
