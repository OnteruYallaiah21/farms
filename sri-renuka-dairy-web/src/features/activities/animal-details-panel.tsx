"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { BadgeIndianRupee, CircleCheck, PawPrint, ShieldAlert, Skull } from "lucide-react";
import Link from "next/link";
import { useRef, useState } from "react";

import { ActionButton } from "@/components/action-button";
import { CollapsibleSection } from "@/components/collapsible-section";
import { Spinner } from "@/components/spinner";
import { EmptyPanel, ErrorPanel, LoadingPanel } from "@/components/status-panel";
import { backendPath, clientRequest, nextIdempotencyKey, withIdempotencyKey } from "@/lib/api/client";
import { ApiError } from "@/lib/api/errors";
import { ActorMeta, TimeMeta } from "@/components/record-meta";
import type { Animal, AnimalPurchase } from "@/lib/api/types";
import { barreFieldCaption } from "@/lib/breeds/breed-labels";
import { formatBreedLabel } from "@/lib/breeds/buffalo-breeds";
import { displayLabel } from "@/lib/labels";

export function AnimalDetailsPanel() {
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const animals = useQuery({
    queryKey: ["animals"],
    queryFn: () => clientRequest<Animal[]>(backendPath("animals?page=1&page_size=50")),
  });
  const selected = (animals.data?.data ?? []).find((animal) => animal.id === selectedId) ?? animals.data?.data?.[0] ?? null;
  const purchase = useQuery({
    queryKey: ["animal-purchase", selected?.id],
    enabled: Boolean(selected?.id) && selected?.origin === "PURCHASED",
    queryFn: () => clientRequest<AnimalPurchase>(backendPath(`animals/${selected?.id}/purchase`)),
  });

  if (animals.isLoading) {
    return <LoadingPanel message="Loading animal details…" />;
  }
  if (animals.isError) {
    return <ErrorPanel title="Animal details unavailable" message={animals.error.message} />;
  }

  const list = animals.data?.data ?? [];
  if (list.length === 0) {
    return <EmptyPanel title="No animals yet" message="Save animal details first, then open a record here." />;
  }

  return (
    <div className="space-y-4">
      <CollapsibleSection title="Registered animals" icon={PawPrint}>
        <div className="table-scroll surface-card rounded-2xl">
          <table className="min-w-full text-left text-sm">
            <thead className="border-b border-[rgb(136_139_141_/_0.3)] bg-white text-[#63666A]">
              <tr>
                <th className="px-4 py-3 font-medium">Animal</th>
                <th className="px-4 py-3 font-medium">Species</th>
                <th className="px-4 py-3 font-medium">Shed</th>
                <th className="px-4 py-3 font-medium">Milk</th>
                <th className="px-4 py-3 font-medium">Status</th>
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
                  <td className="px-4 py-3">{displayLabel(animal.milk_eligibility)}</td>
                  <td className="px-4 py-3">{displayLabel(animal.status)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </CollapsibleSection>
      {selected ? (
        <CollapsibleSection title={`${selected.animal_no}${selected.name ? ` · ${selected.name}` : ""}`} icon={PawPrint}>
          <div className="space-y-3">
            <CollapsibleSection title="Saved animal details" icon={PawPrint}>
              <div className="grid gap-2 text-sm text-[#63666A] sm:grid-cols-2">
                <p>
                  <Link className="link-contact font-medium" href={`/animals/${selected.id}`}>
                    Open Animal 360 history
                  </Link>
                </p>
                <p>Species: {displayLabel(selected.species)}</p>
                <p>Sex: {displayLabel(selected.sex)}</p>
                <p>
                  {barreFieldCaption(selected.species)}: {formatBreedLabel(selected.breed)}
                </p>
                <p>Life stage: {displayLabel(selected.life_stage)}</p>
                <p>Origin: {displayLabel(selected.origin)}</p>
                <p>Arrival: {selected.arrival_date}</p>
                <p>Shed: {selected.shed_name}</p>
                <p>Age: {selected.dob || `${selected.age_years ?? "-"} years`}</p>
                <p>Weight: {selected.initial_weight_kg ? `${selected.initial_weight_kg} kg` : "Not recorded"}</p>
                <p>Milk: {displayLabel(selected.milk_eligibility)}</p>
                <p>Status: {displayLabel(selected.status)}</p>
                <p>Ear tag: {selected.ear_tag || "Not recorded"}</p>
                <p>Colour: {selected.colour || "Not recorded"}</p>
                <p>Marks: {selected.marks || "Not recorded"}</p>
                <ActorMeta label="Registered by" actor={selected.created_by} />
                <TimeMeta label="Registered at" value={selected.created_at} />
              </div>
            </CollapsibleSection>
            <AnimalStatusForm key={`${selected.id}-${selected.version}`} animal={selected} />
            {selected.origin === "PURCHASED" ? (
              <CollapsibleSection title="Saved purchase information" icon={BadgeIndianRupee}>
                {purchase.isLoading ? (
                  <p className="inline-flex items-center gap-2 text-sm text-[#63666A]">
                    <Spinner />
                    Loading purchase details…
                  </p>
                ) : purchase.isError ? (
                  <p className="text-sm text-[#9b3d2f]">{purchase.error.message}</p>
                ) : purchase.data?.data ? (
                  <div className="grid gap-2 text-sm text-[#63666A] sm:grid-cols-2">
                    <p>Seller: {purchase.data.data.seller_name}</p>
                    <p>Seller phone: {purchase.data.data.seller_phone || "Not recorded"}</p>
                    <p>Village: {purchase.data.data.seller_village || "Not recorded"}</p>
                    <p>Purchase date: {purchase.data.data.purchase_date}</p>
                    <p>Price: ₹{purchase.data.data.price_inr}</p>
                    <p>Invoice: {purchase.data.data.invoice_no || "Not recorded"}</p>
                    <p>
                      Extra costs:{" "}
                      {purchase.data.data.extra_costs.length
                        ? purchase.data.data.extra_costs
                            .map((cost) => `${displayLabel(cost.type)} ₹${cost.amount_inr}${cost.payee ? ` · ${cost.payee}` : ""}`)
                            .join(", ")
                        : "Not recorded"}
                    </p>
                    <p className="sm:col-span-2">
                      Payments:{" "}
                      {purchase.data.data.payments.length
                        ? purchase.data.data.payments
                            .map((payment) => `₹${payment.amount_inr} · ${displayLabel(payment.method)}${payment.payee ? ` · ${payment.payee}` : ""}${payment.reference ? ` · ${payment.reference}` : ""}`)
                            .join("; ")
                        : "Not recorded"}
                    </p>
                  </div>
                ) : null}
              </CollapsibleSection>
            ) : null}
          </div>
        </CollapsibleSection>
      ) : null}
    </div>
  );
}

function AnimalStatusForm({ animal }: { animal: Animal }) {
  const queryClient = useQueryClient();
  const [reason, setReason] = useState("");
  const [formError, setFormError] = useState<string | null>(null);
  const [savedMessage, setSavedMessage] = useState<string | null>(null);
  const requestKey = useRef<string | null>(null);

  const updateStatus = useMutation({
    mutationFn: (status: "ACTIVE" | "REPORTED" | "DEAD") => {
      if (!requestKey.current) {
        requestKey.current = nextIdempotencyKey();
      }
      return clientRequest<Animal>(
        backendPath(`animals/${animal.id}/status`),
        withIdempotencyKey(requestKey.current, {
          method: "POST",
          body: JSON.stringify({
            status,
            reason,
            expected_version: animal.version,
          }),
        }),
      );
    },
    onSuccess: async (result) => {
      requestKey.current = null;
      setReason("");
      setFormError(null);
      setSavedMessage(`${result.data.animal_no} is now ${displayLabel(result.data.status).toLowerCase()}.`);
      await queryClient.invalidateQueries({ queryKey: ["animals"] });
    },
    onError: (error) => {
      requestKey.current = null;
      setSavedMessage(null);
      setFormError(error instanceof ApiError ? error.message : "Animal status could not be saved");
    },
  });

  const inactive = animal.status !== "ACTIVE";

  return (
    <CollapsibleSection title="Animal status" icon={ShieldAlert}>
      <div className="space-y-3">
        <p className="text-sm leading-7 text-[#63666A]">
          {inactive
            ? "This buffalo is not active, so milk and feed cannot be entered until it is marked active again."
            : "Mark a buffalo as reported or dead when it is no longer active. Milk and feed stay closed until it is active again."}
        </p>
        <label className="form-label">
          Reason
          <input
            className="form-control mt-1 w-full"
            value={reason}
            onChange={(event) => setReason(event.target.value)}
            placeholder="Why the status is changing"
          />
        </label>
        <div className="flex flex-wrap gap-2">
          {animal.status !== "ACTIVE" ? (
            <ActionButton
              type="button"
              icon={CircleCheck}
              loading={updateStatus.isPending}
              loadingLabel="Saving…"
              className="btn btn-primary"
              disabled={reason.trim().length < 3}
              onClick={() => updateStatus.mutate("ACTIVE")}
            >
              Mark active
            </ActionButton>
          ) : null}
          {animal.status !== "REPORTED" ? (
            <ActionButton
              type="button"
              icon={ShieldAlert}
              loading={updateStatus.isPending}
              loadingLabel="Saving…"
              className="btn btn-secondary"
              disabled={reason.trim().length < 3}
              onClick={() => updateStatus.mutate("REPORTED")}
            >
              Mark reported
            </ActionButton>
          ) : null}
          {animal.status !== "DEAD" ? (
            <ActionButton
              type="button"
              icon={Skull}
              loading={updateStatus.isPending}
              loadingLabel="Saving…"
              className="btn btn-secondary"
              disabled={reason.trim().length < 3}
              onClick={() => updateStatus.mutate("DEAD")}
            >
              Mark dead
            </ActionButton>
          ) : null}
        </div>
        {formError ? <p className="text-sm text-[#9b3d2f]">{formError}</p> : null}
        {savedMessage ? <p className="text-sm text-[#00B388]">{savedMessage}</p> : null}
      </div>
    </CollapsibleSection>
  );
}
