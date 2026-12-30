"use client";

import { useQuery } from "@tanstack/react-query";

import { ErrorPanel, LoadingPanel } from "@/components/status-panel";
import { backendPath, clientRequest } from "@/lib/api/client";
import type { Permission, Role } from "@/lib/api/types";

export function RolesView() {
  const roles = useQuery({
    queryKey: ["roles"],
    queryFn: () => clientRequest<Role[]>(backendPath("roles")),
  });
  const permissions = useQuery({
    queryKey: ["permissions"],
    queryFn: () => clientRequest<Permission[]>(backendPath("permissions")),
  });

  if (roles.isLoading || permissions.isLoading) {
    return <LoadingPanel message="Loading roles…" />;
  }
  if (roles.isError || permissions.isError) {
    return (
      <ErrorPanel
        title="Roles unavailable"
        message={roles.error?.message ?? permissions.error?.message ?? "Could not load roles"}
      />
    );
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="page-title">Roles</h1>
        <p className="mt-2 text-sm text-[#63666A]">Role and permission catalog from the API.</p>
      </div>
      <div className="grid gap-4 md:grid-cols-3">
        {(roles.data?.data ?? []).map((role) => (
          <article key={role.id} className="surface-card rounded-2xl p-5">
            <h2 className="font-serif text-xl text-[#00313C]">{role.name}</h2>
            <p className="mt-2 text-sm text-[#63666A]">{role.description}</p>
          </article>
        ))}
      </div>
      <div className="table-scroll surface-card rounded-2xl">
        <table className="min-w-full text-left text-sm">
          <thead className="border-b border-[rgb(136_139_141_/_0.3)] bg-white text-[#63666A]">
            <tr>
              <th className="px-4 py-3 font-medium">Permission</th>
              <th className="px-4 py-3 font-medium">Description</th>
            </tr>
          </thead>
          <tbody>
            {(permissions.data?.data ?? []).map((permission) => (
              <tr key={permission.id} className="border-t border-[rgb(136_139_141_/_0.3)]">
                <td className="px-4 py-3 font-mono text-xs">{permission.code}</td>
                <td className="px-4 py-3">{permission.description}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
