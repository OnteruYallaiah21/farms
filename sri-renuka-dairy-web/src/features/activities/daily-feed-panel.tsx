"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Pencil, Send, Wheat } from "lucide-react";
import { useEffect, useMemo, useRef, useState } from "react";

import { ActionButton } from "@/components/action-button";
import { PicklistOptions } from "@/components/picklist-options";
import { CollapsibleSection } from "@/components/collapsible-section";
import { DecimalSelect } from "@/components/decimal-select";
import { ActorMeta, FormContextBanner, RecordMetaPanel, actorLabel, TimeMeta } from "@/components/record-meta";
import { EmptyPanel, ErrorPanel, LoadingPanel } from "@/components/status-panel";
import { FeedEntryEditDialog } from "@/features/supervisor/feed-entry-edit-dialog";
import { backendPath, clientRequest, nextIdempotencyKey, withIdempotencyKey } from "@/lib/api/client";
import { ApiError } from "@/lib/api/errors";
import type { Animal, FeedEntry } from "@/lib/api/types";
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

function formatFarmDateLabel(isoDate: string): string {
  const [year, month, day] = isoDate.split("-").map((part) => Number(part));
  if (!year || !month || !day) {
    return isoDate;
  }
  return new Intl.DateTimeFormat("en-IN", {
    timeZone: farmTimeZone,
    day: "numeric",
    month: "short",
    year: "numeric",
  }).format(new Date(Date.UTC(year, month - 1, day)));
}

function animalLabel(animal: Animal): string {
  return animal.name ? `${animal.animal_no} · ${animal.name}` : animal.animal_no;
}

function feedTypeLabel(value: string): string {
  return displayLabel(value) || value;
}

export function DailyFeedPanel({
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
    ? `feed-entries?page=1&page_size=100&farm_date=${farmDate}`
    : "feed-entries?page=1&page_size=50";
  const entries = useQuery({
    queryKey: ["feed-entries", formOnly ? farmDate : "all"],
    queryFn: () => clientRequest<FeedEntry[]>(backendPath(entriesPath)),
  });
  const feedAnimals = useMemo(
    () => (animals.data?.data ?? []).filter((animal) => animal.status === "ACTIVE"),
    [animals.data],
  );
  const [animalId, setAnimalId] = useState("");
  const [session, setSession] = useState("MORNING");
  const [feedType, setFeedType] = useState("DRY_FODDER");
  const [feedName, setFeedName] = useState("");
  const [quantity, setQuantity] = useState("");
  const [leftover, setLeftover] = useState("");
  const [animalCondition, setAnimalCondition] = useState<"NORMAL" | "ABNORMAL">("NORMAL");
  const [notes, setNotes] = useState("");
  const [formResetKey, setFormResetKey] = useState(0);
  const [formError, setFormError] = useState<string | null>(null);
  const [savedMessage, setSavedMessage] = useState<string | null>(null);
  const requestKey = useRef<string | null>(null);
  const [feedEditEntry, setFeedEditEntry] = useState<FeedEntry | null>(null);
  const useEditPopup = formOnly && allowTodayEdit;

  function loadEntryIntoForm(entry: FeedEntry) {
    if (useEditPopup) {
      setFeedEditEntry(entry);
      return;
    }
    setAnimalId(entry.animal_id);
    setSession(entry.session);
    setFeedType(entry.feed_type);
    setFormError(null);
    setSavedMessage(null);
    setQuantity(entry.quantity_kg ?? "");
    setLeftover(entry.leftover_kg ?? "");
    setNotes(entry.notes ?? "");
    setAnimalCondition(entry.notes?.trim() ? "ABNORMAL" : "NORMAL");
    setFormResetKey((n) => n + 1);
    if (entry.feed_type === "OTHER") {
      setFeedName(entry.feed_name ?? "");
    } else {
      setFeedName("");
    }
  }

  const selectedId = animalId || feedAnimals[0]?.id || "";
  const selectedAnimal = feedAnimals.find((animal) => animal.id === selectedId) ?? null;
  const submitted = (entries.data?.data ?? []).find(
    (entry) =>
      entry.animal_id === selectedId &&
      entry.farm_date === farmDate &&
      entry.session === session &&
      entry.feed_type === feedType,
  );
  const editToday = Boolean(
    allowTodayEdit && submitted && submitted.farm_date === farmDate,
  );
  const lockedPast = Boolean(submitted && !editToday);
  const canEditFields = !lockedPast;

  useEffect(() => {
    if (editToday && submitted) {
      setQuantity(submitted.quantity_kg ?? "");
      setLeftover(submitted.leftover_kg ?? "");
      setNotes(submitted.notes ?? "");
      setAnimalCondition(submitted.notes?.trim() ? "ABNORMAL" : "NORMAL");
      if (submitted.feed_type === "OTHER") {
        setFeedName(submitted.feed_name ?? "");
      }
      return;
    }
    if (!submitted) {
      setQuantity("");
      setLeftover("");
      setNotes("");
      setAnimalCondition("NORMAL");
    }
  }, [editToday, submitted, selectedId, session, feedType]);

  const submitEntry = useMutation({
    mutationFn: () => {
      if (!requestKey.current) {
        requestKey.current = nextIdempotencyKey();
      }
      const resolvedNotes = animalCondition === "ABNORMAL" ? notes.trim() || undefined : undefined;
      return clientRequest<FeedEntry>(
        backendPath("feed-entries"),
        withIdempotencyKey(requestKey.current, {
          method: "POST",
          body: JSON.stringify({
            animal_id: selectedId,
            session,
            feed_type: feedType,
            feed_name: feedType === "OTHER" ? feedName : undefined,
            quantity_kg: quantity,
            leftover_kg: leftover || undefined,
            notes: resolvedNotes,
          }),
        }),
      );
    },
    onSuccess: async (result) => {
      requestKey.current = null;
      if (allowTodayEdit) {
        setQuantity(result.data.quantity_kg ?? "");
        setLeftover(result.data.leftover_kg ?? "");
        setNotes(result.data.notes ?? "");
        setAnimalCondition(result.data.notes?.trim() ? "ABNORMAL" : "NORMAL");
        if (result.data.feed_type === "OTHER") {
          setFeedName(result.data.feed_name ?? "");
        }
      } else {
        setQuantity("");
        setLeftover("");
        setNotes("");
        setAnimalCondition("NORMAL");
        setFeedName("");
        setFormResetKey((n) => n + 1);
      }
      setFormError(null);
      setSavedMessage(
        allowTodayEdit
          ? `Saved ${result.data.feed_name} for ${result.data.animal_no} today.`
          : `Submitted ${result.data.feed_name} for ${result.data.animal_no}. Feeding time ${farmClock(result.data.fed_at)}. This record is locked.`,
      );
      await queryClient.invalidateQueries({ queryKey: ["feed-entries"] });
    },
    onError: (error) => {
      setSavedMessage(null);
      setFormError(error instanceof ApiError ? error.message : "Feed entry could not be submitted");
    },
  });

  if (animals.isLoading || entries.isLoading) {
    return <LoadingPanel message="Loading feed…" />;
  }
  if (animals.isError || entries.isError) {
    return <ErrorPanel title="Feed unavailable" message={animals.error?.message ?? entries.error?.message ?? "Could not load feed records"} />;
  }

  const list = entries.data?.data ?? [];
  const todayEntries = formOnly ? list.filter((entry) => entry.farm_date === farmDate) : list;
  const selectedEntryKey =
    selectedId && session && feedType ? `${selectedId}:${session}:${feedType}:${farmDate}` : undefined;
  if (canSubmit && feedAnimals.length === 0) {
    const emptyTitle = formOnly ? "Animal does not exist" : "No active animals";
    const emptyMessage = formOnly
      ? "No animal is registered for feeding yet. Register buffaloes in Admin, then come back to enter today's feed."
      : "Feed can be entered only for an active animal. Reported or dead animals stay closed.";
    return (
      <div className="space-y-4">
        <EmptyPanel title={emptyTitle} message={emptyMessage} />
        {!formOnly && list.length > 0 ? (
          <CollapsibleSection title="Animal-wise feed records" icon={Wheat}>
            <FeedTable entries={list} />
          </CollapsibleSection>
        ) : null}
        {formOnly && todayEntries.length > 0 ? (
          <CollapsibleSection
            title={`Today's feed reports · ${formatFarmDateLabel(farmDate)} (editable today)`}
            icon={Wheat}
            defaultOpen
          >
            <FeedTable
              entries={todayEntries}
              highlightDate={farmDate}
              compact
              allowTodayEdit={allowTodayEdit}
            />
          </CollapsibleSection>
        ) : null}
      </div>
    );
  }

  return (
    <div className="space-y-4">
      {canSubmit ? (
        <CollapsibleSection title="Enter animal feed" icon={Wheat} defaultOpen={formOnly}>
          <form
            className="grid gap-3 md:grid-cols-2"
            onSubmit={(event) => {
              event.preventDefault();
              if (!selectedId) {
                setFormError("Select an animal before submitting feed.");
                return;
              }
              if (feedType === "OTHER" && feedName.trim().length < 2) {
                setFormError("Enter the other feed name.");
                return;
              }
              submitEntry.mutate();
            }}
          >
            <p className="text-sm text-[#63666A] md:col-span-2">
              {allowTodayEdit
                ? "Per buffalo and session for today. Save kilograms (and optional leftover/notes). Today's rows stay editable until the farm day ends."
                : "Date and feeding time are recorded automatically. Choose the feed type, enter kilograms, then submit. After submit, that feed type stays locked for the animal and session."}
            </p>
            {formOnly && selectedAnimal ? (
              <FormContextBanner className="md:col-span-2">
                {animalLabel(selectedAnimal)} · {displayLabel(session)} · {feedTypeLabel(feedType)} · {farmDate}
              </FormContextBanner>
            ) : null}
            <label className="form-label">
              Animal
              <select
                className={`${inputClass} mt-1 w-full`}
                value={selectedId}
                onChange={(event) => {
                  setAnimalId(event.target.value);
                  setFormResetKey((n) => n + 1);
                }}
                required
              >
                {feedAnimals.map((animal) => (
                  <option key={animal.id} value={animal.id}>
                    {animalLabel(animal)}
                  </option>
                ))}
              </select>
            </label>
            <label className="form-label">
              Session
              <select
                className={`${inputClass} mt-1 w-full`}
                value={session}
                onChange={(event) => {
                  setSession(event.target.value);
                  setFormResetKey((n) => n + 1);
                }}
              >
                <PicklistOptions list="session" />
              </select>
            </label>
            <label className="form-label">
              Feed type
              <select
                className={`${inputClass} mt-1 w-full`}
                value={feedType}
                onChange={(event) => {
                  setFeedType(event.target.value);
                  setFormResetKey((n) => n + 1);
                }}
              >
                <PicklistOptions list="feedType" />
              </select>
            </label>
            <div className="form-label">
              <span>Quantity kg</span>
              <div className="mt-1">
                <DecimalSelect
                  key={`feed-qty-${formResetKey}`}
                  value={quantity}
                  onChange={setQuantity}
                  min={0}
                  max={30}
                  step={0.5}
                  decimals={1}
                  placeholder="Select kg"
                  suffix="kg"
                  ariaLabel="Quantity in kg"
                  className={`${inputClass} w-full`}
                  required
                  disabled={!canEditFields}
                  allowOther
                  otherPlaceholder="Enter kg (e.g. 2.25)"
                />
              </div>
            </div>
            <div className="form-label">
              <span>Leftover kg</span>
              <div className="mt-1">
                <DecimalSelect
                  key={`feed-leftover-${formResetKey}`}
                  value={leftover}
                  onChange={setLeftover}
                  min={0}
                  max={15}
                  step={0.5}
                  decimals={1}
                  placeholder="Select leftover"
                  suffix="kg"
                  ariaLabel="Leftover in kg"
                  className={`${inputClass} w-full`}
                  disabled={!canEditFields}
                  allowOther
                  otherPlaceholder="Enter leftover kg (e.g. 0.75)"
                />
              </div>
            </div>
            <label className="form-label">
              Animal condition
              <select
                className={`${inputClass} mt-1 w-full`}
                value={animalCondition}
                disabled={!canEditFields}
                onChange={(event) => {
                  const next = event.target.value as "NORMAL" | "ABNORMAL";
                  setAnimalCondition(next);
                  setNotes("");
                }}
              >
                <option value="NORMAL">Normal (సాధారణం)</option>
                <option value="ABNORMAL">Abnormal (అసాధారణం)</option>
              </select>
            </label>
            {animalCondition === "ABNORMAL" ? (
              <label className="form-label md:col-span-2">
                Notes
                <input
                  className={`${inputClass} mt-1 w-full`}
                  value={notes}
                  onChange={(event) => setNotes(event.target.value)}
                  placeholder="Enter abnormal condition notes"
                  disabled={!canEditFields}
                />
              </label>
            ) : null}
            {feedType === "OTHER" ? (
              <label className="form-label md:col-span-2">
                Other feed name
                <input
                  className={`${inputClass} mt-1 w-full`}
                  value={feedName}
                  onChange={(event) => setFeedName(event.target.value)}
                  placeholder="Feed name"
                  required
                  disabled={!canEditFields}
                />
              </label>
            ) : null}
            <p className="text-sm text-[#63666A] md:col-span-2">
              Today {farmDate}. Feeding time {submitted ? farmClock(submitted.fed_at) : "stamped on submit"}.
            </p>
            {editToday ? (
              <p className="text-sm text-[#63666A] md:col-span-2">
                Today's feed is saved. Change kg, leftover, or notes below and save again, or tap Edit in the table.
              </p>
            ) : null}
            {lockedPast ? (
              <RecordMetaPanel className="md:col-span-2" tone="locked">
                <p className="form-record-meta__title">
                  {selectedAnimal ? animalLabel(selectedAnimal) : "This animal"} already has {feedTypeLabel(feedType).toLowerCase()} submitted for {session.toLowerCase()} on {farmDate}. These values are locked.
                </p>
                <ActorMeta label="Submitted by" actor={submitted?.submitted_by} />
                <TimeMeta label="Fed at" value={submitted?.fed_at} />
              </RecordMetaPanel>
            ) : (
              <ActionButton
                type="submit"
                icon={Send}
                loading={submitEntry.isPending}
                loadingLabel="Saving…"
                className="btn btn-primary w-full sm:w-fit"
                disabled={feedAnimals.length === 0}
              >
                {editToday ? "Save today's feed" : "Submit feed record"}
              </ActionButton>
            )}
            {formError ? <p className="text-sm text-[#9b3d2f] md:col-span-2">{formError}</p> : null}
            {savedMessage ? <p className="text-sm text-[#00B388] md:col-span-2">{savedMessage}</p> : null}
          </form>
        </CollapsibleSection>
      ) : (
        <p className="text-sm leading-7 text-[#63666A]">
          Supervisors submit animal-wise feed type and kilograms. Date and feeding time are recorded automatically. Submitted records stay locked.
        </p>
      )}
      {todayEntries.length === 0 ? (
        <EmptyPanel
          title={formOnly ? "No feed today yet" : "No feed records yet"}
          message={
            formOnly
              ? "Today's feeding rows will appear here. Tap Edit to open a popup and change today's feed."
              : "Submitted animal feeding records will appear here."
          }
        />
      ) : (
        <CollapsibleSection
          title={
            formOnly
              ? `Today's feed reports · ${formatFarmDateLabel(farmDate)} (editable today)`
              : "Animal-wise feed records"
          }
          icon={Wheat}
          defaultOpen={formOnly}
        >
          <FeedTable
            entries={todayEntries}
            highlightDate={formOnly ? farmDate : undefined}
            compact={formOnly}
            allowTodayEdit={formOnly && allowTodayEdit}
            selectedEntryKey={selectedEntryKey}
            onEditEntry={formOnly && allowTodayEdit ? loadEntryIntoForm : undefined}
          />
        </CollapsibleSection>
      )}
      <FeedEntryEditDialog entry={feedEditEntry} onClose={() => setFeedEditEntry(null)} />
    </div>
  );
}

function FeedTable({
  entries,
  highlightDate,
  compact = false,
  allowTodayEdit = false,
  selectedEntryKey,
  onEditEntry,
}: {
  entries: FeedEntry[];
  highlightDate?: string;
  compact?: boolean;
  allowTodayEdit?: boolean;
  selectedEntryKey?: string;
  onEditEntry?: (entry: FeedEntry) => void;
}) {
  const entryKey = (entry: FeedEntry) => `${entry.animal_id}:${entry.session}:${entry.feed_type}:${entry.farm_date}`;

  if (compact) {
    return (
      <div className="table-scroll surface-card rounded-2xl">
        <table className="min-w-full text-left text-sm">
          <thead className="border-b border-[rgb(136_139_141_/_0.3)] bg-white text-[#63666A]">
            <tr>
              <th className="px-4 py-3 font-medium">Date</th>
              <th className="px-4 py-3 font-medium">Animal</th>
              <th className="px-4 py-3 font-medium">Session</th>
              <th className="px-4 py-3 font-medium">Feed</th>
              <th className="px-4 py-3 font-medium">Kg</th>
              <th className="px-4 py-3 font-medium">Leftover</th>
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
                  <td className="px-4 py-3 whitespace-nowrap">{formatFarmDateLabel(entry.farm_date)}</td>
                  <td className="px-4 py-3">{entry.animal_name ? `${entry.animal_no} · ${entry.animal_name}` : entry.animal_no}</td>
                  <td className="px-4 py-3">{displayLabel(entry.session)}</td>
                  <td className="px-4 py-3">{entry.feed_name}</td>
                  <td className="px-4 py-3">{entry.quantity_kg} kg</td>
                  <td className="px-4 py-3">{entry.leftover_kg ? `${entry.leftover_kg} kg` : "—"}</td>
                  {allowTodayEdit ? (
                    <td className="px-4 py-3">
                      {canEditRow && onEditEntry ? (
                        <button
                          type="button"
                          className="link-contact inline-flex items-center gap-1 text-sm font-medium"
                          title={`Edit ${entry.animal_no}${entry.animal_name ? ` · ${entry.animal_name}` : ""} · ${displayLabel(entry.session)} · ${feedTypeLabel(entry.feed_type)}`}
                          onClick={() => onEditEntry(entry)}
                        >
                          <Pencil size={14} aria-hidden />
                          Edit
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
            <th className="px-4 py-3 font-medium">Animal</th>
            <th className="px-4 py-3 font-medium">Date</th>
            <th className="px-4 py-3 font-medium">Session</th>
            <th className="px-4 py-3 font-medium">Feed</th>
            <th className="px-4 py-3 font-medium">Kg</th>
            <th className="px-4 py-3 font-medium">Leftover</th>
            <th className="px-4 py-3 font-medium">Notes</th>
            <th className="px-4 py-3 font-medium">Fed at</th>
            <th className="px-4 py-3 font-medium">Submitted by</th>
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
              <td className="px-4 py-3">{entry.feed_name}</td>
              <td className="px-4 py-3">{entry.quantity_kg} kg</td>
              <td className="px-4 py-3">{entry.leftover_kg ? `${entry.leftover_kg} kg` : "—"}</td>
              <td className="px-4 py-3">{entry.notes || "—"}</td>
              <td className="px-4 py-3">{farmClock(entry.fed_at)}</td>
              <td className="px-4 py-3">{actorLabel(entry.submitted_by)}</td>
              <td className="px-4 py-3">{displayLabel(entry.status)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
