"use client";

import { useQuery } from "@tanstack/react-query";

import { ErrorPanel, LoadingPanel } from "@/components/status-panel";
import { backendPath, clientRequest } from "@/lib/api/client";
import type { User } from "@/lib/api/types";
import { displayLabel, visiblePersonName } from "@/lib/labels";
import { roleDisplayName } from "@/lib/navigation/spec-navigation";

export function ProfileView() {
  const me = useQuery({
    queryKey: ["me"],
    queryFn: () => clientRequest<User>(backendPath("auth/me")),
  });

  if (me.isLoading) {
    return <LoadingPanel message="Loading profile…" />;
  }
  if (me.isError || !me.data?.data) {
    return <ErrorPanel title="Profile unavailable" message={me.error?.message ?? "Could not load profile"} />;
  }

  const user = me.data.data;

  return (
    <div className="space-y-6">
      <div>
        <h1 className="page-title">Profile</h1>
        <p className="mt-2 text-sm text-[#63666A]">Current signed-in account.</p>
      </div>
      <dl className="grid gap-4 surface-card rounded-2xl p-5 sm:grid-cols-2">
        <div>
          <dt className="text-xs uppercase tracking-wide text-[#63666A]">Display name</dt>
          <dd className="mt-1">{visiblePersonName(user.display_name, user.username)}</dd>
        </div>
        <div>
          <dt className="text-xs uppercase tracking-wide text-[#63666A]">Username</dt>
          <dd className="mt-1">{user.username}</dd>
        </div>
        <div>
          <dt className="text-xs uppercase tracking-wide text-[#63666A]">Role</dt>
          <dd className="mt-1">{roleDisplayName(user.role)}</dd>
        </div>
        <div>
          <dt className="text-xs uppercase tracking-wide text-[#63666A]">Status</dt>
          <dd className="mt-1">{displayLabel(user.status)}</dd>
        </div>
      </dl>
    </div>
  );
}
