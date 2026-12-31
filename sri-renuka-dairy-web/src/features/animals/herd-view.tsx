"use client";

import { useQuery } from "@tanstack/react-query";
import { History, PawPrint, Pencil, Search } from "lucide-react";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useMemo, useState } from "react";

import { PageTitleWithIcon } from "@/components/colored-icon-badge";
import { EmptyPanel, ErrorPanel, LoadingPanel } from "@/components/status-panel";
import { moduleIconColors } from "@/lib/navigation/nav-icon-colors";
import { backendPath, clientRequest } from "@/lib/api/client";
import type { Animal, User } from "@/lib/api/types";
import { AnimalRegistrationPanel } from "@/features/animals/animal-registration-panel";
import { isAdmin } from "@/lib/auth/permissions";
import { profileFieldVisual } from "@/lib/animals/profile-field-style";
import { displayLabel } from "@/lib/labels";

function HerdMetaPill({ label, value }: { label: string; value: string }) {
  const visual = profileFieldVisual(label, value);
  return (
    <span
      className="inline-flex items-center gap-1 rounded-full px-2 py-0.5 font-medium"
      style={{ backgroundColor: visual.surface ?? "#F4F7F8" }}
    >
      <span style={{ color: visual.labelColor }}>{label}</span>
      <span style={{ color: visual.valueColor }}>{value}</span>
    </span>
  );
}

export function HerdView() {
  const searchParams = useSearchParams();
  const me = useQuery({
    queryKey: ["me"],
    queryFn: () => clientRequest<User>(backendPath("auth/me")),
  });
  const [query, setQuery] = useState(searchParams.get("q") ?? "");

  const listPath = useMemo(() => {
    const params = new URLSearchParams({ page: "1", page_size: "100" });
    for (const key of ["species", "sex", "status", "milk_eligibility", "arrival_date", "life_stage"]) {
      const value = searchParams.get(key);
      if (value) {
        params.set(key, value);
      }
    }
    if (query.trim()) {
      params.set("q", query.trim());
    }
    return `animals?${params.toString()}`;
  }, [query, searchParams]);

  const animals = useQuery({
    queryKey: ["animals", listPath],
    enabled: Boolean(me.data?.data.role),
    queryFn: () => clientRequest<Animal[]>(backendPath(listPath)),
  });

  if (me.isLoading || animals.isLoading) {
    return <LoadingPanel message="Loading animals…" />;
  }
  if (me.isError || animals.isError) {
    return (
      <ErrorPanel
        title="Animals unavailable"
        message={me.error?.message ?? animals.error?.message ?? "Could not load animals"}
      />
    );
  }

  const herd = searchParams.get("herd");
  const rows = (animals.data?.data ?? []).filter((animal) => {
    if (herd !== "non_milking") {
      return true;
    }
    return animal.status === "ACTIVE" && !(animal.sex === "FEMALE" && animal.milk_eligibility === "ELIGIBLE");
  });
  const filters = [
    searchParams.get("species"),
    searchParams.get("sex"),
    searchParams.get("status"),
    searchParams.get("milk_eligibility"),
    searchParams.get("arrival_date"),
    searchParams.get("life_stage"),
    herd === "non_milking" ? "Non-milking" : null,
  ].filter(Boolean);

  return (
    <div className="space-y-6">
      <div className="space-y-4">
        <PageTitleWithIcon
          icon={PawPrint}
          colors={moduleIconColors.animals}
          title="Animals"
          description="Each animal keeps a permanent number and a full history. Open Animal 360 for the complete record."
        />
      </div>

      {isAdmin(me.data?.data.role) ? <AnimalRegistrationPanel /> : null}

      <div className="surface-card rounded-[1.6rem] p-4">
        <label className="flex items-center gap-2">
          <Search size={16} className="text-[#00B2A9]" aria-hidden="true" />
          <input
            className="form-control"
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder="Search number, tag, or name"
          />
        </label>
        {filters.length > 0 ? (
          <p className="mt-3 text-sm text-[#63666A]">
            Filter: {filters.map((item) => displayLabel(item) || item).join(" · ")}{" "}
            <Link href="/animals" className="link-contact">
              Clear
            </Link>
          </p>
        ) : null}
      </div>

      {rows.length === 0 ? (
        <EmptyPanel title="No animals" message="No animal records match this view." />
      ) : (
        <div className="grid gap-4 md:grid-cols-2">
          {rows.map((animal) => (
            <div key={animal.id} className="surface-card flex items-start gap-3 rounded-[1.6rem] p-5">
              <span className="inline-flex h-11 w-11 items-center justify-center rounded-full bg-[#F4F7F8] text-[#00B2A9]">
                <PawPrint size={18} aria-hidden="true" />
              </span>
              <span className="min-w-0 flex-1">
                <Link href={`/animals/${animal.id}`} className="block font-medium">
                  <span style={{ color: profileFieldVisual("Animal number", animal.animal_no).valueColor }}>
                    {animal.animal_no}
                  </span>
                  {animal.name ? <span className="text-[#00313C]"> · {animal.name}</span> : null}
                </Link>
                <span className="mt-2 flex flex-wrap gap-1.5 text-xs">
                  <HerdMetaPill label="Arrived" value={animal.arrival_date} />
                  <HerdMetaPill label="Status" value={displayLabel(animal.status)} />
                </span>
                <span className="mt-1 block text-sm text-[#63666A]">
                  {displayLabel(animal.sex)} · {displayLabel(animal.life_stage)}
                </span>
                <span className="mt-1 block text-sm text-[#63666A]">
                  {displayLabel(animal.milk_eligibility)} · {animal.shed_name}
                </span>
                <span className="mt-2 flex flex-wrap gap-3">
                  <Link href={`/animals/${animal.id}`} className="inline-flex items-center gap-1 text-sm text-[#00B2A9]">
                    <History size={14} aria-hidden="true" />
                    Animal 360
                  </Link>
                  {isAdmin(me.data?.data.role) ? (
                    <Link
                      href={`/animals/${animal.id}?edit=1`}
                      className="inline-flex items-center gap-1 text-sm text-[#00786C]"
                    >
                      <Pencil size={14} aria-hidden="true" />
                      Edit
                    </Link>
                  ) : null}
                </span>
              </span>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
