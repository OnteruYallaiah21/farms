"use client";

import { useQuery } from "@tanstack/react-query";

import { EmptyPanel, ErrorPanel, LoadingPanel } from "@/components/status-panel";
import { backendPath, clientRequest } from "@/lib/api/client";
import type { AuditLog } from "@/lib/api/types";

export function AuditView() {
  const logs = useQuery({
    queryKey: ["audit-logs"],
    queryFn: () => clientRequest<AuditLog[]>(backendPath("audit-logs?page=1&page_size=50")),
  });

  if (logs.isLoading) {
    return <LoadingPanel message="Loading audit logs…" />;
  }
  if (logs.isError) {
    return <ErrorPanel title="Audit unavailable" message={logs.error.message} />;
  }

  const entries = logs.data?.data ?? [];

  return (
    <div className="space-y-6">
      <div>
        <h1 className="page-title">Audit</h1>
        <p className="mt-2 text-sm text-[#63666A]">Farm activity recorded by the API.</p>
      </div>
      {entries.length === 0 ? (
        <EmptyPanel title="No audit entries" message="No audit records were returned." />
      ) : (
        <div className="table-scroll surface-card rounded-2xl">
          <table className="min-w-full text-left text-sm">
            <thead className="border-b border-[rgb(136_139_141_/_0.3)] bg-white text-[#63666A]">
              <tr>
                <th className="px-4 py-3 font-medium">When</th>
                <th className="px-4 py-3 font-medium">Module</th>
                <th className="px-4 py-3 font-medium">Action</th>
                <th className="px-4 py-3 font-medium">Resource</th>
              </tr>
            </thead>
            <tbody>
              {entries.map((entry) => (
                <tr key={entry.id} className="border-t border-[rgb(136_139_141_/_0.3)]">
                  <td className="px-4 py-3">{new Date(entry.created_at).toLocaleString()}</td>
                  <td className="px-4 py-3">{entry.module}</td>
                  <td className="px-4 py-3">{entry.action}</td>
                  <td className="px-4 py-3">{entry.resource_type}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
