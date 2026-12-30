"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Save } from "lucide-react";
import { useRef, useState } from "react";

import { ActionButton } from "@/components/action-button";
import { PicklistOptions } from "@/components/picklist-options";
import { ErrorPanel, LoadingPanel } from "@/components/status-panel";
import { backendPath, clientRequest, nextIdempotencyKey, withIdempotencyKey } from "@/lib/api/client";
import { ApiError } from "@/lib/api/errors";
import type { Farm, FarmStatus, User } from "@/lib/api/types";
import { isAdmin } from "@/lib/auth/permissions";

function FarmEditForm({ farm }: { farm: Farm }) {
  const queryClient = useQueryClient();
  const [name, setName] = useState(farm.name);
  const [timezone, setTimezone] = useState(farm.timezone);
  const [status, setStatus] = useState<FarmStatus>(farm.status);
  const [formError, setFormError] = useState<string | null>(null);
  const updateRequestKey = useRef<string | null>(null);

  const updateFarm = useMutation({
    mutationFn: () => {
      if (!updateRequestKey.current) {
        updateRequestKey.current = nextIdempotencyKey();
      }
      return clientRequest<Farm>(
        backendPath(`farms/${farm.id}`),
        withIdempotencyKey(updateRequestKey.current, {
          method: "PATCH",
          body: JSON.stringify({
            name,
            timezone,
            status,
            version: farm.version,
          }),
        }),
      );
    },
    onSuccess: async () => {
      updateRequestKey.current = null;
      setFormError(null);
      await queryClient.invalidateQueries({ queryKey: ["farm", farm.id] });
      await queryClient.invalidateQueries({ queryKey: ["farms"] });
    },
    onError: (error) => {
      setFormError(error instanceof ApiError ? error.message : "Farm could not be updated");
    },
  });

  return (
    <form
      className="space-y-4 surface-card rounded-2xl p-5"
      onSubmit={(event) => {
        event.preventDefault();
        updateFarm.mutate();
      }}
    >
      <label className="block text-sm">
        <span className="form-label">Name</span>
        <input
          value={name}
          onChange={(event) => setName(event.target.value)}
          className="mt-1 w-full form-control"
        />
      </label>
      <label className="block text-sm">
        <span className="form-label">Timezone</span>
        <input
          value={timezone}
          onChange={(event) => setTimezone(event.target.value)}
          className="mt-1 w-full form-control"
        />
      </label>
      <label className="block text-sm">
        <span className="form-label">Status</span>
        <select
          value={status}
          onChange={(event) => setStatus(event.target.value as FarmStatus)}
          className="mt-1 w-full form-control"
        >
          <PicklistOptions list="farmStatus" />
        </select>
      </label>
      {formError ? <p className="text-sm text-[#9b3d2f]">{formError}</p> : null}
      <ActionButton
        type="submit"
        icon={Save}
        loading={updateFarm.isPending}
        loadingLabel="Saving…"
        className="btn btn-primary"
      >
        Save farm
      </ActionButton>
    </form>
  );
}

export function FarmDetailView({ farmId }: { farmId: string }) {
  const me = useQuery({
    queryKey: ["me"],
    queryFn: () => clientRequest<User>(backendPath("auth/me")),
  });
  const farm = useQuery({
    queryKey: ["farm", farmId],
    queryFn: () => clientRequest<Farm>(backendPath(`farms/${farmId}`)),
  });

  if (farm.isLoading || me.isLoading) {
    return <LoadingPanel message="Loading farm…" />;
  }
  if (farm.isError || !farm.data?.data) {
    return <ErrorPanel title="Farm unavailable" message={farm.error?.message ?? "Farm not found"} />;
  }

  const record = farm.data.data;

  return (
    <div className="space-y-6">
      <div>
        <p className="text-xs uppercase tracking-wide text-[#63666A]">{record.code}</p>
        <h1 className="page-title">{record.name}</h1>
        <p className="mt-2 text-sm text-[#63666A]">
          {record.status} · {record.timezone}
        </p>
      </div>
      {isAdmin(me.data?.data.role) ? <FarmEditForm key={record.version} farm={record} /> : null}
    </div>
  );
}
