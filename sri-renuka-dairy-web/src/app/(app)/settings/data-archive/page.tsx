import { redirect } from "next/navigation";

import { SpecModuleShell } from "@/components/spec-module-shell";
import { DataArchivePanel } from "@/features/settings/data-archive-panel";
import { fetchCurrentUser } from "@/lib/auth/current-user";
import { isAdmin } from "@/lib/auth/permissions";

export default async function DataArchivePage() {
  const user = await fetchCurrentUser();
  if (!isAdmin(user?.role)) {
    redirect("/dashboard");
  }

  return (
    <SpecModuleShell
      title="Data archive"
      description="Save a portable snapshot of your database. This action is recorded in audit history."
    >
      <DataArchivePanel />
    </SpecModuleShell>
  );
}