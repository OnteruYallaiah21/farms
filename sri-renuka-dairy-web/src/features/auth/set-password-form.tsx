"use client";

import { KeyRound } from "lucide-react";
import { useRouter } from "next/navigation";
import { useState } from "react";

import { ActionButton } from "@/components/action-button";
import { ApiError } from "@/lib/api/errors";
import { clientRequest } from "@/lib/api/client";
import type { User } from "@/lib/api/types";
import { homePathForRole } from "@/lib/navigation/role-workspace";

export function SetPasswordForm({ user }: { user: User }) {
  const router = useRouter();
  const [currentPassword, setCurrentPassword] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [formError, setFormError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  async function onSubmit(event: React.FormEvent) {
    event.preventDefault();
    setFormError(null);
    if (newPassword !== confirmPassword) {
      setFormError("New password and confirmation must match.");
      return;
    }
    setSaving(true);
    try {
      const result = await clientRequest<User>("/api/auth/change-password", {
        method: "POST",
        body: JSON.stringify({
          current_password: currentPassword,
          new_password: newPassword,
        }),
      });
      router.replace(homePathForRole(result.data.role));
      router.refresh();
    } catch (error) {
      setFormError(error instanceof ApiError ? error.message : "Password could not be updated");
    } finally {
      setSaving(false);
    }
  }

  return (
    <form className="surface-card mx-auto max-w-md space-y-4 rounded-[1.6rem] p-6" onSubmit={onSubmit}>
      <h1 className="font-serif text-2xl text-[#00313C]">Set your password</h1>
      <p className="text-sm text-[#63666A]">
        Welcome{user.display_name ? `, ${user.display_name}` : ""}. Use the temporary password from your admin once,
        then choose a new password for {user.email}.
      </p>
      <label className="form-label block">
        Temporary password
        <input
          type="password"
          className="form-control mt-1"
          autoComplete="current-password"
          value={currentPassword}
          onChange={(event) => setCurrentPassword(event.target.value)}
          required
          minLength={8}
        />
      </label>
      <label className="form-label block">
        New password
        <input
          type="password"
          className="form-control mt-1"
          autoComplete="new-password"
          value={newPassword}
          onChange={(event) => setNewPassword(event.target.value)}
          required
          minLength={8}
        />
      </label>
      <label className="form-label block">
        Confirm new password
        <input
          type="password"
          className="form-control mt-1"
          autoComplete="new-password"
          value={confirmPassword}
          onChange={(event) => setConfirmPassword(event.target.value)}
          required
          minLength={8}
        />
      </label>
      {formError ? <p className="text-sm text-[#9b3d2f]">{formError}</p> : null}
      <ActionButton
        type="submit"
        icon={KeyRound}
        loading={saving}
        loadingLabel="Saving…"
        className="btn btn-primary w-full"
      >
        Save password and continue
      </ActionButton>
    </form>
  );
}