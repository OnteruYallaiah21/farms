"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Ban, CircleCheck, UserPlus } from "lucide-react";
import { useRef, useState } from "react";

import { ActionButton } from "@/components/action-button";
import { PicklistOptions } from "@/components/picklist-options";
import { EmptyPanel, ErrorPanel, LoadingPanel } from "@/components/status-panel";
import { backendPath, clientRequest, nextIdempotencyKey, withIdempotencyKey } from "@/lib/api/client";
import { ApiError } from "@/lib/api/errors";
import type { RoleName, User, UserStatus } from "@/lib/api/types";
import { farmDateTime, visiblePersonName } from "@/lib/labels";

export function UsersView() {
  const queryClient = useQueryClient();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [phone, setPhone] = useState("");
  const [role, setRole] = useState<RoleName>("OPERATOR");
  const [formError, setFormError] = useState<string | null>(null);
  const [savedMessage, setSavedMessage] = useState<string | null>(null);
  const createRequestKey = useRef<string | null>(null);
  const updateRequestKey = useRef<string | null>(null);

  const users = useQuery({
    queryKey: ["users"],
    queryFn: () => clientRequest<User[]>(backendPath("users?page=1&page_size=50")),
  });

  const createUser = useMutation({
    mutationFn: () => {
      if (!createRequestKey.current) {
        createRequestKey.current = nextIdempotencyKey();
      }
      return clientRequest<User>(
        backendPath("users"),
        withIdempotencyKey(createRequestKey.current, {
          method: "POST",
          body: JSON.stringify({
            email,
            password,
            display_name: displayName,
            phone,
            role,
          }),
        }),
      );
    },
    onSuccess: async (result) => {
      createRequestKey.current = null;
      setEmail("");
      setPassword("");
      setDisplayName("");
      setPhone("");
      setRole("OPERATOR");
      setFormError(null);
      setSavedMessage(
        `Added ${visiblePersonName(result.data.display_name, result.data.username)}. They must sign in with this email and temporary password, then set a new password.`,
      );
      await queryClient.invalidateQueries({ queryKey: ["users"] });
    },
    onError: (error) => {
      setSavedMessage(null);
      setFormError(error instanceof ApiError ? error.message : "User could not be created");
    },
  });

  const updateUser = useMutation({
    mutationFn: (user: User) => {
      if (!updateRequestKey.current) {
        updateRequestKey.current = nextIdempotencyKey();
      }
      return clientRequest<User>(
        backendPath(`users/${user.id}`),
        withIdempotencyKey(updateRequestKey.current, {
          method: "PATCH",
          body: JSON.stringify({
            status: user.status === "ACTIVE" ? "DISABLED" : "ACTIVE",
            version: user.version,
          }),
        }),
      );
    },
    onSuccess: async () => {
      updateRequestKey.current = null;
      await queryClient.invalidateQueries({ queryKey: ["users"] });
    },
  });

  if (users.isLoading) {
    return <LoadingPanel message="Loading users…" />;
  }
  if (users.isError) {
    return <ErrorPanel title="Users unavailable" message={users.error.message} />;
  }

  const userList = users.data?.data ?? [];

  return (
    <div className="space-y-6">
      <div>
        <h1 className="page-title">Users</h1>
        <p className="mt-2 text-sm text-[#63666A]">
          Add farm accounts with display name, mobile number, email login, and a temporary password. First sign-in requires a new password.
        </p>
      </div>
      <form
        className="grid gap-3 surface-card rounded-2xl border-l-4 border-[#00786C] p-5 md:grid-cols-2"
        onSubmit={(event) => {
          event.preventDefault();
          createUser.mutate();
        }}
      >
        <label className="form-label md:col-span-2">
          Display name
          <input
            value={displayName}
            onChange={(event) => setDisplayName(event.target.value)}
            placeholder="Name shown in the app"
            className="form-control mt-1"
            required
          />
        </label>
        <label className="form-label">
          Mobile number
          <input
            type="tel"
            value={phone}
            onChange={(event) => setPhone(event.target.value)}
            placeholder="10-digit mobile"
            className="form-control mt-1"
            required
            minLength={10}
            maxLength={20}
            autoComplete="tel"
          />
        </label>
        <label className="form-label">
          Email (login)
          <input
            type="email"
            value={email}
            onChange={(event) => setEmail(event.target.value)}
            placeholder="person@example.com"
            className="form-control mt-1"
            required
            autoComplete="off"
          />
        </label>
        <label className="form-label">
          Temporary password
          <input
            type="password"
            value={password}
            onChange={(event) => setPassword(event.target.value)}
            placeholder="At least 8 characters"
            className="form-control mt-1"
            required
            minLength={8}
            autoComplete="new-password"
          />
        </label>
        <label className="form-label md:col-span-2">
          Role
          <select
            value={role}
            onChange={(event) => setRole(event.target.value as RoleName)}
            className="form-control mt-1"
          >
            <PicklistOptions list="assignableUserRole" />
          </select>
        </label>
        <ActionButton
          type="submit"
          icon={UserPlus}
          loading={createUser.isPending}
          loadingLabel="Adding…"
          className="btn btn-primary w-full md:col-span-2 md:w-fit"
        >
          Add user
        </ActionButton>
        {formError ? <p className="text-sm text-[#9b3d2f] md:col-span-2">{formError}</p> : null}
        {savedMessage ? <p className="text-sm text-[#00B388] md:col-span-2">{savedMessage}</p> : null}
      </form>
      {userList.length === 0 ? (
        <EmptyPanel title="No users" message="No user records were returned." />
      ) : (
        <div className="table-scroll surface-card rounded-2xl">
          <table className="min-w-full text-left text-sm">
            <thead className="border-b border-[rgb(136_139_141_/_0.3)] bg-white text-[#63666A]">
              <tr>
                <th className="px-4 py-3 font-medium">Name</th>
                <th className="px-4 py-3 font-medium">Phone</th>
                <th className="px-4 py-3 font-medium">Email</th>
                <th className="px-4 py-3 font-medium">Role</th>
                <th className="px-4 py-3 font-medium">Status</th>
                <th className="px-4 py-3 font-medium">First login</th>
                <th className="px-4 py-3 font-medium">Created</th>
                <th className="px-4 py-3 font-medium">Action</th>
              </tr>
            </thead>
            <tbody>
              {userList.map((user) => (
                <tr key={user.id} className="border-t border-[rgb(136_139_141_/_0.3)]">
                  <td className="px-4 py-3 font-medium text-[#1a1a1a]">
                    {visiblePersonName(user.display_name, user.username)}
                  </td>
                  <td className="px-4 py-3 tabular-nums">{user.phone ?? "—"}</td>
                  <td className="px-4 py-3">{user.email}</td>
                  <td className="px-4 py-3">{user.role}</td>
                  <td className="px-4 py-3">{user.status as UserStatus}</td>
                  <td className="px-4 py-3">
                    {user.must_change_password ? (
                      <span className="text-[#E85D4C]">Password required</span>
                    ) : (
                      <span className="text-[#63666A]">Complete</span>
                    )}
                  </td>
                  <td className="px-4 py-3">{farmDateTime(user.created_at)}</td>
                  <td className="px-4 py-3">
                    <ActionButton
                      type="button"
                      icon={user.status === "ACTIVE" ? Ban : CircleCheck}
                      loading={updateUser.isPending && updateUser.variables?.id === user.id}
                      loadingLabel="Saving…"
                      className="btn btn-ghost"
                      onClick={() => updateUser.mutate(user)}
                    >
                      {user.status === "ACTIVE" ? "Disable" : "Enable"}
                    </ActionButton>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}