"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { HeartPulse, Pill, ShieldAlert } from "lucide-react";
import { useState } from "react";

import { PageTitleWithIcon } from "@/components/colored-icon-badge";
import { ActionButton } from "@/components/action-button";
import { moduleIconColors } from "@/lib/navigation/nav-icon-colors";
import { PicklistOptions } from "@/components/picklist-options";
import { CollapsibleSection } from "@/components/collapsible-section";
import { HerdReportPanel } from "@/features/activities/herd-report-panel";
import { EmptyPanel, LoadingPanel } from "@/components/status-panel";
import { backendPath, clientRequest, nextIdempotencyKey, withIdempotencyKey } from "@/lib/api/client";
import { ApiError } from "@/lib/api/errors";
import type { Animal, HealthHold, HerdReport, Treatment, User } from "@/lib/api/types";
import { isAdmin, isSupervisor } from "@/lib/auth/permissions";
import { displayLabel, farmDateTime } from "@/lib/labels";

const inputClass = "form-control";

function animalLabel(animal: Animal) {
  return animal.name ? `${animal.animal_no} · ${animal.name}` : animal.animal_no;
}

export function HealthView() {
  const queryClient = useQueryClient();
  const me = useQuery({
    queryKey: ["me"],
    queryFn: () => clientRequest<User>(backendPath("auth/me")),
  });
  const role = me.data?.data.role;
  const canManage = isSupervisor(role);
  const isReadOnlyAdmin = isAdmin(role);

  const animals = useQuery({
    queryKey: ["animals", "health"],
    queryFn: () => clientRequest<Animal[]>(backendPath("animals?page=1&page_size=100")),
  });
  const activeHolds = useQuery({
    queryKey: ["health-holds", "ACTIVE"],
    queryFn: () => clientRequest<HealthHold[]>(backendPath("health-holds?status=ACTIVE&page=1&page_size=50")),
  });
  const treatments = useQuery({
    queryKey: ["treatments"],
    queryFn: () => clientRequest<Treatment[]>(backendPath("treatments?page=1&page_size=50")),
  });
  const reports = useQuery({
    queryKey: ["herd-reports"],
    queryFn: () => clientRequest<HerdReport[]>(backendPath("herd-reports?page=1&page_size=50")),
  });

  const [holdAnimalId, setHoldAnimalId] = useState("");
  const [holdKind, setHoldKind] = useState("MILK");
  const [holdReason, setHoldReason] = useState("");
  const [releaseEvidence, setReleaseEvidence] = useState("");
  const [releaseHoldId, setReleaseHoldId] = useState("");

  const [treatAnimalId, setTreatAnimalId] = useState("");
  const [medicine, setMedicine] = useState("");
  const [dose, setDose] = useState("");
  const [unit, setUnit] = useState("ml");
  const [withdrawalDate, setWithdrawalDate] = useState("");
  const [treatNotes, setTreatNotes] = useState("");

  const [formError, setFormError] = useState<string | null>(null);
  const [savedMessage, setSavedMessage] = useState<string | null>(null);

  const createHold = useMutation({
    mutationFn: (key: string) =>
      clientRequest<HealthHold>(
        backendPath("health-holds"),
        withIdempotencyKey(key, {
          method: "POST",
          body: JSON.stringify({
            animal_id: holdAnimalId,
            restriction_kind: holdKind,
            reason: holdReason,
          }),
        }),
      ),
    onSuccess: async (result) => {
      setSavedMessage(`Hold raised for ${result.data.animal_no}. Milk holds set eligibility to held.`);
      setHoldReason("");
      setFormError(null);
      await queryClient.invalidateQueries({ queryKey: ["health-holds"] });
      await queryClient.invalidateQueries({ queryKey: ["animals"] });
    },
    onError: (error) => {
      setSavedMessage(null);
      setFormError(error instanceof ApiError ? error.message : "Could not raise hold");
    },
  });

  const releaseHold = useMutation({
    mutationFn: () =>
      clientRequest<HealthHold>(backendPath(`health-holds/${releaseHoldId}/release`), {
        method: "POST",
        body: JSON.stringify({ evidence: releaseEvidence }),
      }),
    onSuccess: async (result) => {
      setSavedMessage(`Hold released for ${result.data.animal_no}.`);
      setReleaseEvidence("");
      setReleaseHoldId("");
      setFormError(null);
      await queryClient.invalidateQueries({ queryKey: ["health-holds"] });
      await queryClient.invalidateQueries({ queryKey: ["animals"] });
    },
    onError: (error) => {
      setSavedMessage(null);
      setFormError(error instanceof ApiError ? error.message : "Could not release hold");
    },
  });

  const createTreatment = useMutation({
    mutationFn: (key: string) =>
      clientRequest<Treatment>(
        backendPath("treatments"),
        withIdempotencyKey(key, {
          method: "POST",
          body: JSON.stringify({
            animal_id: treatAnimalId,
            medicine,
            dose,
            unit,
            withdrawal_until: withdrawalDate ? new Date(withdrawalDate).toISOString() : undefined,
            notes: treatNotes || undefined,
          }),
        }),
      ),
    onSuccess: async (result) => {
      setSavedMessage(`Treatment recorded for ${result.data.animal_no}.`);
      setMedicine("");
      setDose("");
      setTreatNotes("");
      setWithdrawalDate("");
      setFormError(null);
      await queryClient.invalidateQueries({ queryKey: ["treatments"] });
    },
    onError: (error) => {
      setSavedMessage(null);
      setFormError(error instanceof ApiError ? error.message : "Could not save treatment");
    },
  });

  if (animals.isLoading || activeHolds.isLoading || treatments.isLoading || reports.isLoading || me.isLoading) {
    return <LoadingPanel message="Loading health records…" />;
  }

  const animalList = (animals.data?.data ?? []).filter(
    (animal) => animal.status === "ACTIVE" || animal.status === "REPORTED",
  );
  const holds = activeHolds.data?.data ?? [];
  const treatmentRows = treatments.data?.data ?? [];
  const incidents = reports.data?.data ?? [];
  const attention = animalList.filter((animal) => animal.status === "REPORTED");

  return (
    <div className="space-y-8">
      <PageTitleWithIcon
        icon={HeartPulse}
        colors={moduleIconColors.health}
        title="Health management"
        description="Raise health holds (milk or movement), record vet medicine with withdrawal dates, and review incident reports."
      />

      <section className="space-y-3">
        <h2 className="font-serif text-xl text-[#00313C]">Active holds · ప్రస్తుత నిలుపుదలలు</h2>
        {holds.length === 0 ? (
          <p className="text-sm text-[#63666A]">No active health holds.</p>
        ) : (
          <div className="surface-card overflow-hidden rounded-[1.6rem]">
            <div className="table-scroll">
              <table className="min-w-full text-left text-sm">
                <thead className="bg-[#F4F7F8] text-[#63666A]">
                  <tr>
                    <th className="px-4 py-3 font-medium">Animal</th>
                    <th className="px-4 py-3 font-medium">Kind</th>
                    <th className="px-4 py-3 font-medium">Reason</th>
                    <th className="px-4 py-3 font-medium">Started</th>
                  </tr>
                </thead>
                <tbody>
                  {holds.map((hold) => (
                    <tr key={hold.id} className="border-t border-[rgb(136_139_141_/_0.15)]">
                      <td className="px-4 py-3">
                        <Link className="link-contact" href={`/animals/${hold.animal_id}`}>
                          {hold.animal_name ? `${hold.animal_no} · ${hold.animal_name}` : hold.animal_no}
                        </Link>
                      </td>
                      <td className="px-4 py-3">{displayLabel(hold.restriction_kind)}</td>
                      <td className="px-4 py-3">{hold.reason}</td>
                      <td className="px-4 py-3">{farmDateTime(hold.started_at)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        )}
      </section>

      {canManage ? (
        <>
          <CollapsibleSection title="Raise health hold" icon={ShieldAlert} defaultOpen>
            <form
              className="space-y-4"
              onSubmit={(event) => {
                event.preventDefault();
                if (!holdAnimalId) {
                  setFormError("Choose an animal.");
                  return;
                }
                createHold.mutate(nextIdempotencyKey());
              }}
            >
              <div className="grid gap-3 md:grid-cols-2">
                <select className={inputClass} value={holdAnimalId} onChange={(e) => setHoldAnimalId(e.target.value)} required>
                  <option value="">Select animal</option>
                  {animalList.map((animal) => (
                    <option key={animal.id} value={animal.id}>
                      {animalLabel(animal)}
                    </option>
                  ))}
                </select>
                <select className={inputClass} value={holdKind} onChange={(e) => setHoldKind(e.target.value)} aria-label="Restriction">
                  <PicklistOptions list="healthRestrictionKind" />
                </select>
                <textarea
                  className={`${inputClass} md:col-span-2`}
                  value={holdReason}
                  onChange={(e) => setHoldReason(e.target.value)}
                  placeholder="Reason (required) · కారణం"
                  rows={2}
                  required
                  minLength={3}
                />
              </div>
              <ActionButton type="submit" icon={ShieldAlert} loading={createHold.isPending}>
                Raise hold
              </ActionButton>
            </form>
          </CollapsibleSection>

          <CollapsibleSection title="Release hold with evidence" icon={HeartPulse}>
            <form
              className="space-y-4"
              onSubmit={(event) => {
                event.preventDefault();
                if (!releaseHoldId) {
                  setFormError("Choose a hold to release.");
                  return;
                }
                releaseHold.mutate();
              }}
            >
              <select className={inputClass} value={releaseHoldId} onChange={(e) => setReleaseHoldId(e.target.value)} required>
                <option value="">Select active hold</option>
                {holds.map((hold) => (
                  <option key={hold.id} value={hold.id}>
                    {hold.animal_no} · {displayLabel(hold.restriction_kind)}
                  </option>
                ))}
              </select>
              <textarea
                className={inputClass}
                value={releaseEvidence}
                onChange={(e) => setReleaseEvidence(e.target.value)}
                placeholder="Clearance evidence (required)"
                rows={2}
                required
                minLength={3}
              />
              <ActionButton type="submit" icon={HeartPulse} loading={releaseHold.isPending} disabled={holds.length === 0}>
                Release hold
              </ActionButton>
            </form>
          </CollapsibleSection>

          <CollapsibleSection title="Record treatment" icon={Pill}>
            <form
              className="space-y-4"
              onSubmit={(event) => {
                event.preventDefault();
                if (!treatAnimalId) {
                  setFormError("Choose an animal.");
                  return;
                }
                createTreatment.mutate(nextIdempotencyKey());
              }}
            >
              <select className={inputClass} value={treatAnimalId} onChange={(e) => setTreatAnimalId(e.target.value)} required>
                <option value="">Select animal</option>
                {animalList.map((animal) => (
                  <option key={animal.id} value={animal.id}>
                    {animalLabel(animal)}
                  </option>
                ))}
              </select>
              <input className={inputClass} value={medicine} onChange={(e) => setMedicine(e.target.value)} placeholder="Medicine name" required />
              <div className="grid gap-3 md:grid-cols-2">
                <input className={inputClass} value={dose} onChange={(e) => setDose(e.target.value)} placeholder="Dose (e.g. 15.000)" required />
                <input className={inputClass} value={unit} onChange={(e) => setUnit(e.target.value)} placeholder="Unit (ml, tablet)" required />
              </div>
              <label className="form-label block">
                Milk withdrawal until (optional)
                <input className={`${inputClass} mt-1 w-full`} type="datetime-local" value={withdrawalDate} onChange={(e) => setWithdrawalDate(e.target.value)} />
              </label>
              <textarea className={inputClass} value={treatNotes} onChange={(e) => setTreatNotes(e.target.value)} placeholder="Notes" rows={2} />
              <ActionButton type="submit" icon={Pill} loading={createTreatment.isPending}>
                Save treatment
              </ActionButton>
            </form>
          </CollapsibleSection>
        </>
      ) : isReadOnlyAdmin ? (
        <p className="text-sm text-[#63666A]">Review active holds and treatment history. Supervisors raise and release holds in the field.</p>
      ) : null}

      {formError ? <p className="text-sm text-[#9b3d2f]">{formError}</p> : null}
      {savedMessage ? <p className="text-sm text-[#00B2A9]">{savedMessage}</p> : null}

      <div className="grid gap-4 md:grid-cols-2">
        <div>
          <h2 className="font-serif text-xl text-[#00313C]">Reported animals</h2>
          {attention.length === 0 ? (
            <p className="mt-3 text-sm text-[#63666A]">No animals are marked reported.</p>
          ) : (
            <ul className="mt-3 space-y-2 text-sm">
              {attention.map((animal) => (
                <li key={animal.id}>
                  <Link className="link-contact" href={`/animals/${animal.id}`}>
                    {animalLabel(animal)} · {displayLabel(animal.status)}
                  </Link>
                </li>
              ))}
            </ul>
          )}
        </div>
        {isReadOnlyAdmin ? (
          <div className="md:col-span-2">
            <h2 className="font-serif text-xl text-[#00313C]">Incident, birth, and death reports</h2>
            <p className="mt-1 text-sm text-[#63666A]">
              Each report shows the person who submitted it. Open a report to see the attached photo.
            </p>
            <div className="mt-4">
              <HerdReportPanel canSubmit standalone />
            </div>
          </div>
        ) : (
          <div>
            <h2 className="font-serif text-xl text-[#00313C]">Farm incident reports</h2>
            {incidents.length === 0 ? (
              <EmptyPanel title="No reports" message="Incident reports from the field will appear here." />
            ) : (
              <ul className="mt-3 space-y-2 text-sm text-[#63666A]">
                {incidents.slice(0, 8).map((report) => (
                  <li key={report.id}>
                    {displayLabel(report.kind)} · {report.animal_no} · {report.farm_date}
                  </li>
                ))}
              </ul>
            )}
          </div>
        )}
      </div>

      {treatmentRows.length > 0 ? (
        <div>
          <h2 className="mb-3 font-serif text-xl text-[#00313C]">Treatment history</h2>
          <div className="surface-card overflow-hidden rounded-[1.6rem]">
            <div className="table-scroll">
              <table className="min-w-full text-left text-sm">
                <thead className="bg-[#F4F7F8] text-[#63666A]">
                  <tr>
                    <th className="px-4 py-3 font-medium">Animal</th>
                    <th className="px-4 py-3 font-medium">Medicine</th>
                    <th className="px-4 py-3 font-medium">Dose</th>
                    <th className="px-4 py-3 font-medium">Given</th>
                    <th className="px-4 py-3 font-medium">Withdrawal</th>
                  </tr>
                </thead>
                <tbody>
                  {treatmentRows.map((row) => (
                    <tr key={row.id} className="border-t border-[rgb(136_139_141_/_0.15)]">
                      <td className="px-4 py-3">{row.animal_name ? `${row.animal_no} · ${row.animal_name}` : row.animal_no}</td>
                      <td className="px-4 py-3">{row.medicine}</td>
                      <td className="px-4 py-3">
                        {row.dose} {row.unit}
                      </td>
                      <td className="px-4 py-3">{farmDateTime(row.administered_at)}</td>
                      <td className="px-4 py-3">{row.withdrawal_until ? farmDateTime(row.withdrawal_until) : "—"}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        </div>
      ) : null}
    </div>
  );
}