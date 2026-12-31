"use client";

import { useQuery } from "@tanstack/react-query";
import { History, Search } from "lucide-react";
import Link from "next/link";
import { useState } from "react";

import { ColoredIconBadge } from "@/components/colored-icon-badge";
import { EmptyPanel, LoadingPanel } from "@/components/status-panel";
import { backendPath, clientRequest } from "@/lib/api/client";
import type { Animal, AnimalArrival } from "@/lib/api/types";
import { displayLabel } from "@/lib/labels";
import { moduleIconColors } from "@/lib/navigation/nav-icon-colors";

function Animal360Card({
  id,
  animal_no,
  name,
  arrival_date,
  sex,
  species,
  status,
  subtitle,
}: {
  id: string;
  animal_no: string;
  name?: string | null;
  arrival_date?: string;
  sex: string;
  species: string;
  status: string;
  subtitle?: string;
}) {
  return (
    <Link
      href={`/animals/${id}`}
      className="surface-card flex items-start gap-3 rounded-[1.6rem] p-5 transition hover:border-[#00B2A9]"
    >
      <ColoredIconBadge icon={History} colors={moduleIconColors.animals} size={18} className="h-11 w-11" rounded="full" />
      <span className="min-w-0">
        <span className="block font-medium text-[#00313C]">
          {animal_no}
          {name ? ` · ${name}` : ""}
        </span>
        <span className="mt-1 block text-sm text-[#63666A]">
          {subtitle ??
            `Arrived ${arrival_date ?? "—"} · ${displayLabel(sex)} · ${displayLabel(species)} · ${displayLabel(status)}`}
        </span>
        <span className="mt-2 block text-sm text-[#00B2A9]">Open Animal 360</span>
      </span>
    </Link>
  );
}

export function Animal360SearchSection({ arrivals }: { arrivals: AnimalArrival[] }) {
  const [query, setQuery] = useState("");
  const trimmed = query.trim();
  const searching = trimmed.length > 0;

  const searchResults = useQuery({
    queryKey: ["animals", "home-360-search", trimmed],
    enabled: searching,
    queryFn: () =>
      clientRequest<Animal[]>(
        backendPath(`animals?q=${encodeURIComponent(trimmed)}&page=1&page_size=20`),
      ),
  });

  const resultAnimals = searchResults.data?.data ?? [];

  return (
    <section className="space-y-3">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <h2 className="font-serif text-2xl text-[#00313C]">Animal history and 360</h2>
        <Link
          href={searching ? `/animals?q=${encodeURIComponent(trimmed)}` : "/animals"}
          className="link-contact text-sm font-medium"
        >
          {searching ? "Open full search" : "All animals"}
        </Link>
      </div>

      <div className="surface-card rounded-[1.6rem] p-4">
        <label className="flex items-center gap-2">
          <Search size={18} className="shrink-0 text-[#00B2A9]" aria-hidden="true" />
          <span className="sr-only">Search animals by number or name</span>
          <input
            className="form-control"
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder="Search barre / buffalo number (e.g. BF-001), ear tag, or name · బర్రె నంబర్"
            autoComplete="off"
          />
        </label>
        <p className="mt-2 text-xs text-[#63666A]">
          Type an animal number to open Animal 360. Partial matches work (e.g. BF-00).
        </p>
      </div>

      {searching ? (
        searchResults.isLoading ? (
          <LoadingPanel message="Searching animals…" />
        ) : searchResults.isError ? (
          <EmptyPanel title="Search unavailable" message="Could not search animals. Try again or open the Animals page." />
        ) : resultAnimals.length === 0 ? (
          <EmptyPanel
            title="No match"
            message={`No animal found for “${trimmed}”. Check the barre number (BF-…) or open Animals for the full list.`}
          />
        ) : (
          <>
            <p className="text-sm text-[#63666A]">
              {resultAnimals.length} result{resultAnimals.length === 1 ? "" : "s"} for &ldquo;{trimmed}&rdquo;
            </p>
            <div className="mt-3 grid gap-4 md:grid-cols-2">
              {resultAnimals.map((animal) => (
                <Animal360Card
                  key={animal.id}
                  id={animal.id}
                  animal_no={animal.animal_no}
                  name={animal.name}
                  arrival_date={animal.arrival_date}
                  sex={animal.sex}
                  species={animal.species}
                  status={animal.status}
                  subtitle={`${displayLabel(animal.species)} · ${displayLabel(animal.sex)} · ${displayLabel(animal.life_stage)} · ${displayLabel(animal.status)}`}
                />
              ))}
            </div>
          </>
        )
      ) : arrivals.length === 0 ? (
        <EmptyPanel title="No animals yet" message="Register animals under Animal management, then search them here by number." />
      ) : (
        <>
          <p className="text-sm text-[#63666A]">Recent arrivals — or search by number above.</p>
          <div className="grid gap-4 md:grid-cols-2">
            {arrivals.map((animal) => (
              <Animal360Card
                key={animal.id}
                id={animal.id}
                animal_no={animal.animal_no}
                name={animal.name}
                arrival_date={animal.arrival_date}
                sex={animal.sex}
                species={animal.species}
                status={animal.status}
              />
            ))}
          </div>
        </>
      )}
    </section>
  );
}