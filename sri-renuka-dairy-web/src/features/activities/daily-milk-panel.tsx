"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Milk, Pencil, Play, Send } from "lucide-react";
import { useMemo, useRef, useState } from "react";

import { ActionButton } from "@/components/action-button";
import { PicklistOptions } from "@/components/picklist-options";
import { CollapsibleSection } from "@/components/collapsible-section";
import { DecimalSelect, LitresMlSelect } from "@/components/decimal-select";
import { ActorMeta, FormContextBanner, RecordMetaPanel, actorLabel, TimeMeta } from "@/components/record-meta";
import { EmptyPanel, ErrorPanel, LoadingPanel } from "@/components/status-panel";
import { MilkEntryEditDialog } from "@/features/supervisor/milk-entry-edit-dialog";
import { backendPath, clientRequest, nextIdempotencyKey, withIdempotencyKey } from "@/lib/api/client";
import { ApiError } from "@/lib/api/errors";
import type { Animal, MilkEntry } from "@/lib/api/types";
import { displayLabel, farmClock } from "@/lib/labels";

const inputClass = "form-control";
const farmTimeZone = "Asia/Kolkata";

function farmToday(): string {
  return new Intl.DateTimeFormat("en-CA", {
    timeZone: farmTimeZone,
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).format(new Date());
}

function animalLabel(animal: Animal): string {
  return animal.name ? `${animal.animal_no} · ${animal.name}` : animal.animal_no;
}

export function DailyMilkPanel({
  canSubmit = true,
  formOnly = false,
  allowTodayEdit = false,
}: {
  canSubmit?: boolean;
  formOnly?: boolean;
  allowTodayEdit?: boolean;
}) {
  const queryClient = useQueryClient();
  const farmDate = farmToday();
  const animals = useQuery({
    queryKey: ["animals"],
    queryFn: () => clientRequest<Animal[]>(backendPath("animals?page=1&page_size=50")),
  });
  const entriesPath = formOnly
    ? `milk-entries?page=1&page_size=100&farm_date=${farmDate}`
    : "milk-entries?page=1&page_size=50";
  const entries = useQuery({
    queryKey: ["milk-entries", formOnly ? farmDate : "all"],
    queryFn: () => clientRequest<MilkEntry[]>(backendPath(entriesPath)),
  });
  const milkAnimals = useMemo(
    () => (animals.data?.data ?? []).filter((animal) => animal.sex === "FEMALE" && animal.status === "ACTIVE"),
    [animals.data],
  );
  const [animalId, setAnimalId] = useState("");
  const [session, setSession] = useState("MORNING");
  const [quantity, setQuantity] = useState("");
  const [fat, setFat] = useState("");
  const [temperatureC, setTemperatureC] = useState("");
  const [formResetKey, setFormResetKey] = useState(0);
  const [formError, setFormError] = useState<string | null>(null);
  const [savedMessage, setSavedMessage] = useState<string | null>(null);
  const startKey = useRef<string | null>(null);
  const requestKey = useRef<string | null>(null);
  const [milkEditEntry, setMilkEditEntry] = useState<MilkEntry | null>(null);
  const useEditPopup = formOnly && allowTodayEdit;

  function loadEntryIntoForm(entry: MilkEntry) {
    if (useEditPopup) {
      setMilkEditEntry(entry);
      return;
    }
    setAnimalId(entry.animal_id);
    setSession(entry.session);
    setFormError(null);
    setSavedMessage(null);
    if (entry.status === "SUBMITTED") {
      setQuantity(entry.quantity_litres ?? "");
      setFat(entry.fat_percent ?? "");
      setTemperatureC(entry.temperature_c ?? "");
    }
  }

  const selectedId = animalId || milkAnimals[0]?.id || "";
  const selectedAnimal = milkAnimals.find((animal) => animal.id === selectedId) ?? null;
  const current = (entries.data?.data ?? []).find(
    (entry) => entry.animal_id === selectedId && entry.farm_date === farmDate && entry.session === session,
  );
  const started = current?.status === "STARTED" ? current : null;
  const submitted = current?.status === "SUBMITTED" ? current : null;
  const editToday = Boolean(
    allowTodayEdit && submitted && submitted.farm_date === farmDate,
  );
  const canEnterValues = allowTodayEdit || Boolean(started || editToday);

  const startMilking = useMutation({
    mutationFn: () => {
      if (!startKey.current) {
        startKey.current = nextIdempotencyKey();
      }
      return clientRequest<MilkEntry>(
        backendPath("milk-entries/starts"),
        withIdempotencyKey(startKey.current, {
          method: "POST",
          body: JSON.stringify({
            animal_id: selectedId,
            session,
          }),
        }),
      );
    },
    onSuccess: async (result) => {
      startKey.current = null;
      setFormError(null);
      setSavedMessage(`Started ${result.data.animal_no} ${result.data.session.toLowerCase()} milking at ${farmClock(result.data.milking_started_at)}.`);
      await queryClient.invalidateQueries({ queryKey: ["milk-entries"] });
      await queryClient.invalidateQueries({ queryKey: ["reports"] });
    },
    onError: (error) => {
      setSavedMessage(null);
      setFormError(error instanceof ApiError ? error.message : "Milking could not be started");
    },
  });

  const submitEntry = useMutation({
    mutationFn: () => {
      if (!requestKey.current) {
        requestKey.current = nextIdempotencyKey();
      }
      return clientRequest<MilkEntry>(
        backendPath("milk-entries"),
        withIdempotencyKey(requestKey.current, {
          method: "POST",
          body: JSON.stringify({
            animal_id: selectedId,
            session,
            quantity_litres: quantity,
            fat_percent: fat,
            temperature_c: temperatureC.trim(),
          }),
        }),
      );
    },
    onSuccess: async (result) => {
      requestKey.current = null;
      setQuantity("");
      setFat("");
      setTemperatureC("");
      setFormResetKey((n) => n + 1);
      setFormError(null);
      setSavedMessage(
        allowTodayEdit
          ? `Saved ${result.data.animal_no} ${result.data.session.toLowerCase()} milk for today. Form cleared for the next entry.`
          : `Submitted ${result.data.animal_no} ${result.data.session.toLowerCase()} milk. This record is locked.`,
      );
      await queryClient.invalidateQueries({ queryKey: ["milk-entries"] });
      await queryClient.invalidateQueries({ queryKey: ["reports"] });
    },
    onError: (error) => {
      setSavedMessage(null);
      setFormError(error instanceof ApiError ? error.message : "Milk entry could not be submitted");
    },
  });

  if (animals.isLoading || entries.isLoading) {
    return <LoadingPanel message="Loading milk…" />;
  }
  if (animals.isError || entries.isError) {
    return <ErrorPanel title="Milk unavailable" message={animals.error?.message ?? entries.error?.message ?? "Could not load milk records"} />;
  }

  const list = entries.data?.data ?? [];
  const todayEntries = formOnly
    ? list.filter((entry) => entry.farm_date === farmDate)
    : list;
  if (canSubmit && milkAnimals.length === 0) {
    return (
      <div className="space-y-4">
        <EmptyPanel title="No active buffaloes" message="Milk can be entered only for an active buffalo. Reported or dead animals stay closed." />
        {list.length > 0 ? (
          <CollapsibleSection title="Barre-wise milk · బర్రె పాలు" icon={Milk}>
            <MilkTable entries={list} />
          </CollapsibleSection>
        ) : null}
      </div>
    );
  }

  return (
    <div className="space-y-4">
      {canSubmit ? (
        <CollapsibleSection title="Enter buffalo milk" icon={Milk} defaultOpen={formOnly}>
          <form
            className="grid gap-3 md:grid-cols-2"
            onSubmit={(event) => {
              event.preventDefault();
              if (!selectedId) {
                setFormError("Select a buffalo before submitting milk.");
                return;
              }
              if (!canEnterValues) {
                setFormError("Start milking before recording the milk.");
                return;
              }
              submitEntry.mutate();
            }}
          >
            <p className="text-sm text-[#63666A] md:col-span-2">
              {allowTodayEdit
                ? "Morning, mid-day, lunch, other, or evening session for today. Enter litres, fat %, and animal temperature (°C), then save. The form clears after saving, and you can edit today's saved rows below."
                : "Date and time are recorded automatically. Start milking when work begins, then enter milk litres, fat %, and body temperature after collection. After submit, the record stays locked."}
            </p>
            <select
              className={inputClass}
              value={selectedId}
              onChange={(event) => {
                setAnimalId(event.target.value);
                setQuantity("");
                setFat("");
                setTemperatureC("");
                setFormResetKey((n) => n + 1);
                setFormError(null);
                setSavedMessage(null);
                requestKey.current = null;
              }}
              required
            >
              {milkAnimals.map((animal) => (
                <option key={animal.id} value={animal.id}>
                  {animalLabel(animal)}
                </option>
              ))}
            </select>
            <select
              className={inputClass}
              value={session}
              onChange={(event) => {
                setSession(event.target.value);
                setQuantity("");
                setFat("");
                setTemperatureC("");
                setFormResetKey((n) => n + 1);
                setFormError(null);
                setSavedMessage(null);
                requestKey.current = null;
              }}
            >
              <PicklistOptions list="session" />
            </select>
            {formOnly && selectedAnimal ? (
              <FormContextBanner className="md:col-span-2">
                {animalLabel(selectedAnimal)} · {displayLabel(session)} · {farmDate}
              </FormContextBanner>
            ) : null}
            <p className="text-sm text-[#63666A] md:col-span-2">
              Today {farmDate}. Milking start {started || submitted ? farmClock((started ?? submitted)?.milking_started_at) : allowTodayEdit ? "recorded on save" : "not started"}. Milk collected {submitted ? farmClock(submitted.collected_at) : started ? "waiting" : "—"}.
            </p>
            {editToday && submitted ? (
              <p className="text-sm text-[#63666A] md:col-span-2">
                Today&apos;s {session.toLowerCase()} milk is already saved ({submitted.quantity_litres} L, {submitted.fat_percent}% fat, {submitted.temperature_c ?? "—"}°C). Saving here updates it, or tap Edit on the row below.
              </p>
            ) : submitted && !allowTodayEdit ? (
              <RecordMetaPanel className="md:col-span-2" tone="locked">
                <p className="form-record-meta__title">
                  {selectedAnimal ? animalLabel(selectedAnimal) : "This buffalo"} already has a submitted {session.toLowerCase()} milk record for {farmDate}. These values are locked.
                </p>
                <ActorMeta label="Started by" actor={submitted.started_by} />
                <ActorMeta label="Submitted by" actor={submitted.submitted_by} />
                <TimeMeta label="Submitted at" value={submitted.submitted_at} />
              </RecordMetaPanel>
            ) : started ? (
              <p className="text-sm text-[#63666A] md:col-span-2">
                Milking has started. Enter milk litres, fat %, and animal temperature (°C), then submit.
              </p>
            ) : allowTodayEdit ? (
              <p className="text-sm text-[#63666A] md:col-span-2">
                Enter milk litres, fat %, and animal temperature (°C), then tap Save milk.
              </p>
            ) : (
              <p className="text-sm text-[#63666A] md:col-span-2">
                Tap Start milking first. Then the milk and fat boxes will open for this buffalo.
              </p>
            )}
            <div className="form-label">
              <span>Milk litres</span>
              <div className="mt-1">
                <LitresMlSelect
                  key={`milk-qty-${formResetKey}`}
                  value={quantity}
                  onChange={setQuantity}
                  minLitres={0}
                  maxLitres={25}
                  className={`${inputClass} w-full`}
                  required
                  disabled={!canEnterValues}
                  allowOther
                  otherPlaceholder="Enter litres (e.g. 4.25)"
                />
              </div>
            </div>
            <div className="form-label">
              <span>Fat %</span>
              <div className="mt-1">
                <DecimalSelect
                  key={`milk-fat-${formResetKey}`}
                  value={fat}
                  onChange={setFat}
                  min={4}
                  max={11}
                  step={0.1}
                  decimals={1}
                  placeholder="Select fat %"
                  suffix="%"
                  ariaLabel="Fat percentage"
                  className={`${inputClass} w-full`}
                  required
                  disabled={!canEnterValues}
                  allowOther
                  otherPlaceholder="Enter fat % (e.g. 3.5 or 12.2)"
                />
              </div>
            </div>
            <div className="form-label md:col-span-2">
              <span>Animal temperature (°C)</span>
              <div className="mt-1 md:max-w-xs">
                <DecimalSelect
                  value={temperatureC}
                  onChange={setTemperatureC}
                  min={30}
                  max={45}
                  step={0.1}
                  decimals={1}
                  placeholder="Select temperature"
                  suffix="°C"
                  ariaLabel="Animal temperature in Celsius"
                  className={`${inputClass} w-full`}
                  required
                  disabled={!canEnterValues}
                />
              </div>
            </div>
            {canEnterValues ? (
              <ActionButton
                type="submit"
                icon={Send}
                loading={submitEntry.isPending}
                loadingLabel="Saving…"
                className="btn btn-primary w-full sm:w-fit"
                disabled={milkAnimals.length === 0}
              >
                {allowTodayEdit ? "Save milk" : "Submit milk record"}
              </ActionButton>
            ) : (
              <ActionButton
                type="button"
                icon={Play}
                loading={startMilking.isPending}
                loadingLabel="Starting…"
                className="btn btn-primary w-full sm:w-fit"
                disabled={milkAnimals.length === 0}
                onClick={() => {
                  if (!selectedId) {
                    setFormError("Select a buffalo before starting milking.");
                    return;
                  }
                  startMilking.mutate();
                }}
              >
                Start milking
              </ActionButton>
            )}
            {formError ? <p className="text-sm text-[#9b3d2f] md:col-span-2">{formError}</p> : null}
            {savedMessage ? <p className="text-sm text-[#00B388] md:col-span-2">{savedMessage}</p> : null}
          </form>
        </CollapsibleSection>
      ) : (
        <p className="text-sm leading-7 text-[#63666A]">
          Supervisors submit buffalo-wise milk and fat. Date and milking times are recorded automatically. Submitted records stay locked.
        </p>
      )}
      {todayEntries.length === 0 ? (
        <EmptyPanel
          title={formOnly ? "No milk today yet" : "No milk records yet"}
          message={
            formOnly
              ? "Today's saved milk rows will appear here. Tap Edit to open a popup and change litres, fat, or temperature."
              : "Started and submitted buffalo milk records will appear here."
          }
        />
      ) : (
        <CollapsibleSection
          title={formOnly ? "Today's milk reports (editable today)" : "Barre-wise milk · బర్రె పాలు"}
          icon={Milk}
          defaultOpen={formOnly}
        >
          <MilkTable
            entries={todayEntries}
            highlightDate={formOnly ? farmDate : undefined}
            compact={formOnly}
            allowTodayEdit={formOnly && allowTodayEdit}
            selectedEntryKey={
              selectedId && session ? `${selectedId}:${session}:${farmDate}` : undefined
            }
            onEditEntry={formOnly && allowTodayEdit ? loadEntryIntoForm : undefined}
          />
        </CollapsibleSection>
      )}
      <MilkEntryEditDialog entry={milkEditEntry} onClose={() => setMilkEditEntry(null)} />
    </div>
  );
}

function MilkTable({
  entries,
  highlightDate,
  compact = false,
  allowTodayEdit = false,
  selectedEntryKey,
  onEditEntry,
}: {
  entries: MilkEntry[];
  highlightDate?: string;
  compact?: boolean;
  allowTodayEdit?: boolean;
  selectedEntryKey?: string;
  onEditEntry?: (entry: MilkEntry) => void;
}) {
  const entryKey = (entry: MilkEntry) => `${entry.animal_id}:${entry.session}:${entry.farm_date}`;

  if (compact) {
    return (
      <div className="table-scroll surface-card rounded-2xl">
        <table className="min-w-full text-left text-sm">
          <thead className="border-b border-[rgb(136_139_141_/_0.3)] bg-white text-[#63666A]">
            <tr>
              <th className="px-4 py-3 font-medium">Barre (బర్రె)</th>
              <th className="px-4 py-3 font-medium">Session</th>
              <th className="px-4 py-3 font-medium">Milk</th>
              <th className="px-4 py-3 font-medium">Fat</th>
              <th className="px-4 py-3 font-medium">Temp (°C)</th>
              <th className="px-4 py-3 font-medium">Status</th>
              {allowTodayEdit ? <th className="px-4 py-3 font-medium">Action</th> : null}
            </tr>
          </thead>
          <tbody>
            {entries.map((entry) => {
              const active = selectedEntryKey === entryKey(entry);
              const canEditRow = allowTodayEdit && entry.farm_date === highlightDate;
              return (
                <tr
                  key={entry.id}
                  className={`border-t border-[rgb(136_139_141_/_0.3)] ${active ? "bg-[#E8F8F6]" : highlightDate && entry.farm_date === highlightDate ? "bg-[#F4F7F8]/80" : ""}`}
                >
                  <td className="px-4 py-3">{entry.animal_name ? `${entry.animal_no} · ${entry.animal_name}` : entry.animal_no}</td>
                  <td className="px-4 py-3">{displayLabel(entry.session)}</td>
                  <td className="px-4 py-3">{entry.quantity_litres ? `${entry.quantity_litres} L` : "—"}</td>
                  <td className="px-4 py-3">{entry.fat_percent ? `${entry.fat_percent}%` : "—"}</td>
                  <td className="px-4 py-3">{entry.temperature_c ? `${entry.temperature_c}` : "—"}</td>
                  <td className="px-4 py-3">{displayLabel(entry.status)}</td>
                  {allowTodayEdit ? (
                    <td className="px-4 py-3">
                      {canEditRow && onEditEntry ? (
                        <button
                          type="button"
                          className="link-contact inline-flex items-center gap-1 text-sm font-medium"
                          title={`Edit ${entry.animal_no}${entry.animal_name ? ` · ${entry.animal_name}` : ""} · ${displayLabel(entry.session)}`}
                          onClick={() => onEditEntry(entry)}
                        >
                          <Pencil size={14} aria-hidden />
                          {entry.status === "SUBMITTED" ? "Edit" : "Continue"}
                        </button>
                      ) : (
                        <span className="text-sm text-[#63666A]">—</span>
                      )}
                    </td>
                  ) : null}
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    );
  }

  return (
    <div className="table-scroll surface-card rounded-2xl">
      <table className="min-w-full text-left text-sm">
        <thead className="border-b border-[rgb(136_139_141_/_0.3)] bg-white text-[#63666A]">
          <tr>
            <th className="px-4 py-3 font-medium">Barre (బర్రె)</th>
            <th className="px-4 py-3 font-medium">Date</th>
            <th className="px-4 py-3 font-medium">Session</th>
            <th className="px-4 py-3 font-medium">Started</th>
            <th className="px-4 py-3 font-medium">Started by</th>
            <th className="px-4 py-3 font-medium">Collected</th>
            <th className="px-4 py-3 font-medium">Milk</th>
            <th className="px-4 py-3 font-medium">Fat</th>
            <th className="px-4 py-3 font-medium">Temp (°C)</th>
            <th className="px-4 py-3 font-medium">Submitted by</th>
            <th className="px-4 py-3 font-medium">Submitted at</th>
            <th className="px-4 py-3 font-medium">Status</th>
          </tr>
        </thead>
        <tbody>
          {entries.map((entry) => (
            <tr
              key={entry.id}
              className={`border-t border-[rgb(136_139_141_/_0.3)] ${highlightDate && entry.farm_date === highlightDate ? "bg-[#F4F7F8]/80" : ""}`}
            >
              <td className="px-4 py-3">{entry.animal_name ? `${entry.animal_no} · ${entry.animal_name}` : entry.animal_no}</td>
              <td className="px-4 py-3">{entry.farm_date}</td>
              <td className="px-4 py-3">{displayLabel(entry.session)}</td>
              <td className="px-4 py-3">{farmClock(entry.milking_started_at)}</td>
              <td className="px-4 py-3">{actorLabel(entry.started_by)}</td>
              <td className="px-4 py-3">{farmClock(entry.collected_at)}</td>
              <td className="px-4 py-3">{entry.quantity_litres ? `${entry.quantity_litres} L` : "—"}</td>
              <td className="px-4 py-3">{entry.fat_percent ? `${entry.fat_percent}%` : "—"}</td>
              <td className="px-4 py-3">{entry.temperature_c ? `${entry.temperature_c}` : "—"}</td>
              <td className="px-4 py-3">{actorLabel(entry.submitted_by)}</td>
              <td className="px-4 py-3">{entry.submitted_at ? farmClock(entry.submitted_at) : "—"}</td>
              <td className="px-4 py-3">{displayLabel(entry.status)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
