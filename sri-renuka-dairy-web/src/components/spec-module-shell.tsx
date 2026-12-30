"use client";

import type { ReactNode } from "react";
import { useQuery } from "@tanstack/react-query";

import { ModuleDiscoveryGrid } from "@/components/module-discovery-grid";
import { EmptyPanel } from "@/components/status-panel";
import { backendPath, clientRequest } from "@/lib/api/client";
import type { User } from "@/lib/api/types";
export function SpecModuleShell({
  title,
  description,
  children,
  phase,
  showOtherModules,
}: {
  title: string;
  description: string;
  children?: ReactNode;
  phase?: string;
  /** When true, list other farm modules at the bottom (sidebar already lists them). */
  showOtherModules?: boolean;
}) {
  const me = useQuery({
    queryKey: ["me"],
    queryFn: () => clientRequest<User>(backendPath("auth/me")),
    enabled: showOtherModules === true,
  });
  const role = me.data?.data.role;
  const showNav = showOtherModules === true && role;

  return (
    <div className="space-y-8">
      <div>
        <h1 className="page-title">{title}</h1>
        <p className="mt-2 max-w-3xl text-sm leading-6 text-[#63666A]">{description}</p>
        {phase ? (
          <p className="mt-2 text-xs uppercase tracking-wide text-[#63666A]">Specification phase {phase}</p>
        ) : null}
      </div>
      {children}
      {showNav && role ? (
        <ModuleDiscoveryGrid role={role} hideCurrent title="Other farm modules" />
      ) : null}
    </div>
  );
}

export function SpecPhasePlaceholder({
  title,
  body,
  phase,
}: {
  title: string;
  body: string;
  phase: string;
}) {
  return (
    <SpecModuleShell title={title} description={body} phase={phase}>
      <EmptyPanel title="Coming next" message={`This module is on the implementation roadmap (${phase}).`} />
    </SpecModuleShell>
  );
}