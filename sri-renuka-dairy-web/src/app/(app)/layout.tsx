import { redirect } from "next/navigation";

import { AppShell } from "@/components/app-shell";
import { fetchCurrentUser } from "@/lib/auth/current-user";
import { hasSession } from "@/lib/auth/session";

export const instant = false;

export default async function AuthenticatedLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  if (!(await hasSession())) {
    redirect("/login");
  }
  const user = await fetchCurrentUser();
  if (user?.must_change_password) {
    redirect("/set-password");
  }

  return <AppShell>{children}</AppShell>;
}
