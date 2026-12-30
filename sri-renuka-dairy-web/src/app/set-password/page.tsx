import { redirect } from "next/navigation";

import { SetPasswordForm } from "@/features/auth/set-password-form";
import { fetchCurrentUser } from "@/lib/auth/current-user";
import { hasSession } from "@/lib/auth/session";
import { homePathForRole } from "@/lib/navigation/role-workspace";

export default async function SetPasswordPage() {
  if (!(await hasSession())) {
    redirect("/login");
  }
  const user = await fetchCurrentUser();
  if (!user) {
    redirect("/login");
  }
  if (!user.must_change_password) {
    redirect(homePathForRole(user.role));
  }
  return (
    <main className="mx-auto max-w-lg px-4 py-16">
      <SetPasswordForm user={user} />
    </main>
  );
}