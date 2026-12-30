"use client";

import Link from "next/link";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Plus } from "lucide-react";
import { useRef, useState } from "react";

import { ActionButton } from "@/components/action-button";
import { EmptyPanel, ErrorPanel, LoadingPanel } from "@/components/status-panel";
import { backendPath, clientRequest, nextIdempotencyKey, withIdempotencyKey } from "@/lib/api/client";
import { ApiError } from "@/lib/api/errors";
import type { Farm, User } from "@/lib/api/types";
import { isAdmin } from "@/lib/auth/permissions";
import { farmDateTime } from "@/lib/labels";

export function FarmsView() {
  const queryClient = useQueryClient();
  const [name, setName] = useState("");
  const [code, setCode] = useState("");
  const [formError, setFormError] = useState<string | null>(null);
  const createRequestKey = useRef<string | null>(null);

  const me = useQuery({
    queryKey: ["me"],
    queryFn: () => clientRequest<User>(backendPath("auth/me")),
  });
  const farms = useQuery({
    queryKey: ["farms"],
    queryFn: () => clientRequest<Farm[]>(backendPath("farms?page=1&page_size=50")),
  });

  const createFarm = useMutation({
    mutationFn: () => {
      if (!createRequestKey.current) {
        createRequestKey.current = nextIdempotencyKey();
      }
      return clientRequest<Farm>(
        backendPath("farms"),
        withIdempotencyKey(createRequestKey.current, {
          method: "POST",
          body: JSON.stringify({ name, code, timezone: "Asia/Kolkata" }),
        }),
      );
    },
    onSuccess: async () => {
      createRequestKey.current = null;
      setName("");
      setCode("");
      setFormError(null);
      await queryClient.invalidateQueries({ queryKey: ["farms"] });
    },
    onError: (error) => {
      setFormError(error instanceof ApiError ? error.message : "Farm could not be created");
    },
  });

  if (me.isLoading || farms.isLoading) {
    return <LoadingPanel message="Loading farms…" />;
  }
  if (farms.isError) {
    return <ErrorPanel title="Farms unavailable" message={farms.error.message} />;
  }

  const farmList = farms.data?.data ?? [];

  return (
    <div className="space-y-6">
      <div>
        <h1 className="page-title">Farms</h1>
        <p className="mt-2 text-sm text-[#63666A]">Farm records available to this account.</p>
      </div>
      {isAdmin(me.data?.data.role) ? (
        <form
          className="grid gap-3 surface-card rounded-2xl p-5 md:grid-cols-[1fr_10rem_auto]"
          onSubmit={(event) => {
            event.preventDefault();
            createFarm.mutate();
          }}
        >
          <input
            value={name}
            onChange={(event) => setName(event.target.value)}
            placeholder="Farm name"
            className="form-control"
            required
            minLength={2}
          />
          <input
            value={code}
            onChange={(event) => setCode(event.target.value)}
            placeholder="Code"
            className="form-control"
            required
            minLength={2}
          />
          <ActionButton
            type="submit"
            icon={Plus}
            loading={createFarm.isPending}
            loadingLabel="Adding…"
            className="btn btn-primary"
          >
            Add farm
          </ActionButton>
          {formError ? <p className="text-sm text-[#9b3d2f] md:col-span-3">{formError}</p> : null}
        </form>
      ) : null}
      {farmList.length === 0 ? (
        <EmptyPanel title="No farms" message="No farm records were returned." />
      ) : (
        <div className="table-scroll surface-card rounded-2xl">
          <table className="min-w-full text-left text-sm">
            <thead className="border-b border-[rgb(136_139_141_/_0.3)] bg-white text-[#63666A]">
              <tr>
                <th className="px-4 py-3 font-medium">Name</th>
                <th className="px-4 py-3 font-medium">Code</th>
                <th className="px-4 py-3 font-medium">Status</th>
                <th className="px-4 py-3 font-medium">Timezone</th>
                <th className="px-4 py-3 font-medium">Created</th>
              </tr>
            </thead>
            <tbody>
              {farmList.map((farm) => (
                <tr key={farm.id} className="border-t border-[rgb(136_139_141_/_0.3)]">
                  <td className="px-4 py-3">
                    <Link href={`/farms/${farm.id}`} className="link-contact underline">
                      {farm.name}
                    </Link>
                  </td>
                  <td className="px-4 py-3">{farm.code}</td>
                  <td className="px-4 py-3">{farm.status}</td>
                  <td className="px-4 py-3">{farm.timezone}</td>
                  <td className="px-4 py-3">{farmDateTime(farm.created_at)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
