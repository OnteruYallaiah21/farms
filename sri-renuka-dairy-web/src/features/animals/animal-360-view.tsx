"use client";

import { useQuery } from "@tanstack/react-query";
import { BadgeIndianRupee, History, PawPrint, Pencil } from "lucide-react";
import Link from "next/link";
import { useParams, useSearchParams } from "next/navigation";
import { useState } from "react";
import type { LucideIcon } from "lucide-react";

import { ActionButton } from "@/components/action-button";
import { AnimalProfileLink } from "@/components/animal-profile-link";
import { ColoredIconBadge } from "@/components/colored-icon-badge";
import { ErrorPanel, LoadingPanel } from "@/components/status-panel";
import { ActorMeta, RecordMetaPanel, TimeMeta } from "@/components/record-meta";
import { AnimalEditPanel } from "@/features/animals/animal-edit-panel";
import { AnimalHistoryTimeline } from "@/features/animals/animal-history-timeline";
import { backendPath, clientRequest } from "@/lib/api/client";
import type { Animal, AnimalHistory, AnimalHistorySummary, AnimalPurchase, User } from "@/lib/api/types";
import { isAdmin } from "@/lib/auth/permissions";
import { barreFieldCaption } from "@/lib/breeds/breed-labels";
import { formatBreedLabel } from "@/lib/breeds/buffalo-breeds";
import { profileFieldVisual } from "@/lib/animals/profile-field-style";
import { displayLabel } from "@/lib/labels";
import { moduleIconColors } from "@/lib/navigation/nav-icon-colors";

const emptySummary: AnimalHistorySummary = {
  birth_reports: 0,
  death_reports: 0,
  incident_reports: 0,
  milk_records: 0,
  feed_records: 0,
};

export function Animal360View() {
  const params = useParams<{ id: string }>();
  const searchParams = useSearchParams();
  const animalId = params.id;
  const [editing, setEditing] = useState(searchParams.get("edit") === "1");
  const [savedMessage, setSavedMessage] = useState<string | null>(null);
  const me = useQuery({
    queryKey: ["me"],
    queryFn: () => clientRequest<User>(backendPath("auth/me")),
  });
  const admin = isAdmin(me.data?.data.role);

  const history = useQuery({
    queryKey: ["animal-history", animalId],
    enabled: Boolean(animalId) && Boolean(me.data?.data.role),
    queryFn: () => clientRequest<AnimalHistory>(backendPath(`animals/${animalId}/history`)),
  });
  const purchase = useQuery({
    queryKey: ["animal-purchase", animalId],
    enabled: admin && Boolean(animalId),
    queryFn: () => clientRequest<AnimalPurchase>(backendPath(`animals/${animalId}/purchase`)),
  });

  const damId = history.data?.data.animal.dam_id ?? null;
  const motherInHistory = history.data?.data.events.find((event) => event.kind === "REGISTERED")
    ?.related_animal;
  const dam = useQuery({
    queryKey: ["animal-dam", damId],
    enabled: Boolean(damId) && Boolean(history.data) && !motherInHistory,
    queryFn: () => clientRequest<Animal>(backendPath(`animals/${damId}`)),
  });

  if (me.isLoading || history.isLoading) {
    return <LoadingPanel message="Loading Animal 360…" />;
  }
  if (me.isError || history.isError) {
    return (
      <ErrorPanel
        title="Animal 360 unavailable"
        message={me.error?.message ?? history.error?.message ?? "Could not load animal history"}
      />
    );
  }

  const payload = history.data?.data;
  const animal = payload?.animal;
  const events = payload?.events ?? [];
  const summary = payload?.summary ?? emptySummary;

  if (!animal) {
    return <ErrorPanel title="Animal 360 unavailable" message="This animal record was not found." />;
  }

  const isDead = animal.status === "DEAD" || summary.death_reports > 0;
  const mother =
    events.find((event) => event.kind === "REGISTERED")?.related_animal ??
    (dam.data?.data
      ? {
          id: dam.data.data.id,
          animal_no: dam.data.data.animal_no,
          name: dam.data.data.name,
        }
      : null);
  const calves = events
    .filter((event) => event.kind === "OFFSPRING" && event.related_animal)
    .map((event) => event.related_animal!);

  return (
    <div className="space-y-6">
      <div>
        <Link href="/animals" className="link-contact text-sm font-medium">
          Back to Animal management
        </Link>
        <h1 className="page-title mt-2">
          <span className="text-[#00786C]">{animal.animal_no}</span>
          {animal.name ? (
            <>
              {" "}
              <span className="text-[#00313C]">· {animal.name}</span>
            </>
          ) : null}
        </h1>
        <div className="mt-3 flex flex-wrap gap-2 text-sm">
          <ProfileMetaChip label="Arrived" value={animal.arrival_date} />
          <ProfileMetaChip label="Status" value={displayLabel(animal.status)} />
          <ProfileMetaChip label="Animal number" value={animal.animal_no} />
        </div>
        <p className="mt-2 text-sm text-[#63666A]">
          Fixed identity and lifecycle counts stay on the left. Daily milk, feed, births, and deaths appear by date on
          the right.
        </p>
      </div>

      <div className="grid gap-6 xl:grid-cols-[minmax(300px,380px)_1fr] xl:items-start">
        <aside className="space-y-4 xl:sticky xl:top-4">
          <section className="surface-card space-y-4 rounded-[1.6rem] border-l-4 border-[#00786C] p-5">
            <div className="flex items-start justify-between gap-3">
              <ProfileSectionHeader
                icon={PawPrint}
                title="Identity"
                subtitle="Permanent animal profile · శాశ్వత వివరాలు"
              />
              {admin && !editing ? (
                <ActionButton
                  type="button"
                  icon={Pencil}
                  className="btn btn-secondary shrink-0"
                  onClick={() => {
                    setSavedMessage(null);
                    setEditing(true);
                  }}
                >
                  Edit
                </ActionButton>
              ) : null}
            </div>
            {savedMessage ? <p className="text-sm text-[#00B388]">{savedMessage}</p> : null}
            {admin && editing ? (
              <AnimalEditPanel
                animal={animal}
                onCancel={() => setEditing(false)}
                onSaved={() => {
                  setEditing(false);
                  setSavedMessage("Animal details saved.");
                }}
              />
            ) : (
              <>
                <ProfileFieldGrid
                  rows={[
                    ["Arrived", animal.arrival_date],
                    ["Status", displayLabel(animal.status)],
                    ["Milk", displayLabel(animal.milk_eligibility)],
                  ]}
                />
                <ProfileFieldGrid
                  rows={[
                    ["Animal number", animal.animal_no],
                    ["Ear tag", animal.ear_tag || "Not recorded"],
                    ["Species", displayLabel(animal.species)],
                    [barreFieldCaption(animal.species), formatBreedLabel(animal.breed)],
                    ["Sex", displayLabel(animal.sex)],
                    ["Life stage", displayLabel(animal.life_stage)],
                    ["Origin", displayLabel(animal.origin)],
                    ["Shed", animal.shed_name],
                    ["Date of birth", animal.dob || "Not recorded"],
                    ["Age", animal.dob ? "From DOB" : `${animal.age_years ?? "—"} years`],
                    ["Weight", animal.initial_weight_kg ? `${animal.initial_weight_kg} kg` : "Not recorded"],
                    ["Colour", animal.colour || "Not recorded"],
                    ["Marks", animal.marks || "Not recorded"],
                  ]}
                />
              </>
            )}
            {calves.length > 0 ? (
              <div className="rounded-lg bg-[#E6F9F0] px-3 py-2.5 text-sm">
                <p className="text-xs font-semibold uppercase tracking-wide text-[#00B388]">
                  {calves.length === 1 ? "Calf" : "Calves"}
                </p>
                <ul className="mt-1 space-y-1 text-[#00313C]">
                  {calves.map((calf) => (
                    <li key={calf.id}>
                      <AnimalProfileLink animalId={calf.id} animalNo={calf.animal_no} name={calf.name} />
                    </li>
                  ))}
                </ul>
              </div>
            ) : null}
            {animal.origin === "BORN_HERE" && mother ? (
              <div className="rounded-lg bg-[#E6F9F7] px-3 py-2.5 text-sm">
                <p className="text-xs font-semibold uppercase tracking-wide text-[#00786C]">Mother (dam)</p>
                <p className="mt-1 text-[#00313C]">
                  Born to{" "}
                  <AnimalProfileLink
                    animalId={mother.id}
                    animalNo={mother.animal_no}
                    name={mother.name}
                  />
                </p>
              </div>
            ) : null}
            <RecordMetaPanel className="mt-3">
              <ActorMeta label="Registered by" actor={animal.created_by} />
              <TimeMeta label="Registered at" value={animal.created_at} />
            </RecordMetaPanel>
          </section>

          {admin ? (
            <section className="surface-card space-y-3 rounded-[1.6rem] border-l-4 border-[#E85D4C] p-5">
              <ProfileSectionHeader
                icon={BadgeIndianRupee}
                colors={moduleIconColors.finance}
                title="Purchase"
                subtitle="Admin only · కొనుగోలు"
              />
              {purchase.isLoading ? (
                <p className="text-sm text-[#63666A]">Loading purchase details…</p>
              ) : purchase.isError || !purchase.data?.data ? (
                <p className="text-sm text-[#63666A]">
                  {animal.origin === "PURCHASED"
                    ? "Purchase details are not available for this animal."
                    : "No purchase record (born on farm)."}
                </p>
              ) : (
                <>
                  <ProfileFieldGrid
                    rows={[
                      ["Seller", purchase.data.data.seller_name],
                      ["Seller phone", purchase.data.data.seller_phone || "Not recorded"],
                      ["Seller address", purchase.data.data.seller_village || "Not recorded"],
                      ["Purchase date", purchase.data.data.purchase_date],
                      ["Price", `₹${purchase.data.data.price_inr}`],
                      [
                        "UPI / invoice ref",
                        purchase.data.data.invoice_no ||
                          purchase.data.data.payments.find((p) => p.reference)?.reference ||
                          "—",
                      ],
                    ]}
                  />
                  {(purchase.data.data.attachments?.length ?? 0) > 0 ? (
                    <ul className="mt-3 space-y-1 text-sm text-[#00313C]">
                      {purchase.data.data.attachments?.map((file) => (
                        <li key={file.id}>
                          <a
                            className="font-medium text-[#007A5E] hover:underline"
                            href={`/api/backend/animals/${animalId}/purchase/attachments/${file.id}`}
                            target="_blank"
                            rel="noreferrer"
                          >
                            {file.name}
                          </a>
                        </li>
                      ))}
                    </ul>
                  ) : null}
                </>
              )}
            </section>
          ) : null}

          <section className="surface-card space-y-4 rounded-[1.6rem] border-l-4 border-[#00B2A9] p-5">
            <ProfileSectionHeader
              icon={History}
              title="Lifecycle totals"
              subtitle="Births include registered calves and birth reports"
            />
            <ProfileFieldGrid
              rows={[
                ["Births reported", String(summary.birth_reports)],
                ["Deaths reported", String(summary.death_reports)],
                ["Incidents", String(summary.incident_reports)],
                ["Milk records", String(summary.milk_records)],
                ["Feed records", String(summary.feed_records)],
              ]}
            />
            {animal.sex === "FEMALE" && summary.birth_reports === 0 ? (
              <p className="text-xs text-[#63666A]">
                Register a calf linked to this mother, or submit a birth report, to increase the birth count.
              </p>
            ) : null}
            {isDead ? (
              <p className="rounded-xl bg-[#FFF4F2] px-3 py-2 text-sm text-[#9b3d2f]">This animal is marked dead; milk and feed are closed.</p>
            ) : null}
          </section>
        </aside>

        <section className="min-w-0 space-y-4">
          <div className="flex items-center gap-2">
            <History size={20} className="text-[#00B2A9]" aria-hidden="true" />
            <h2 className="font-serif text-2xl text-[#00313C]">History</h2>
          </div>
          <AnimalHistoryTimeline events={events} />
        </section>
      </div>
    </div>
  );
}

function ProfileSectionHeader({
  icon: Icon,
  title,
  subtitle,
  colors = moduleIconColors.animals,
}: {
  icon: LucideIcon;
  title: string;
  subtitle: string;
  colors?: (typeof moduleIconColors)[keyof typeof moduleIconColors];
}) {
  return (
    <div className="flex items-start gap-3">
      <ColoredIconBadge icon={Icon} colors={colors} size={18} className="h-10 w-10" rounded="full" />
      <div>
        <h2 className="font-serif text-lg text-[#00313C]">{title}</h2>
        <p className="text-sm text-[#63666A]">{subtitle}</p>
      </div>
    </div>
  );
}

function ProfileMetaChip({ label, value }: { label: string; value: string }) {
  const visual = profileFieldVisual(label, value);
  return (
    <span
      className="inline-flex flex-col rounded-xl px-3 py-2"
      style={{ backgroundColor: visual.surface ?? "#F4F7F8" }}
    >
      <span className="text-[10px] font-semibold uppercase tracking-wide" style={{ color: visual.labelColor }}>
        {label}
      </span>
      <span className="font-medium" style={{ color: visual.valueColor }}>
        {value}
      </span>
    </span>
  );
}

function ProfileFieldGrid({ rows }: { rows: [string, string][] }) {
  return (
    <dl className="grid gap-2 text-sm sm:grid-cols-2">
      {rows.map(([label, value]) => {
        const visual = profileFieldVisual(label, value);
        return (
          <div
            key={label}
            className="min-w-0 rounded-lg px-2 py-1.5"
            style={{ backgroundColor: visual.surface }}
          >
            <dt className="text-xs font-semibold uppercase tracking-wide" style={{ color: visual.labelColor }}>
              {label}
            </dt>
            <dd className="mt-0.5 font-medium" style={{ color: visual.valueColor }}>
              {value}
            </dd>
          </div>
        );
      })}
    </dl>
  );
}