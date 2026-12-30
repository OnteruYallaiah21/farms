"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { LogIn } from "lucide-react";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { ActionButton } from "@/components/action-button";
import { ApiError } from "@/lib/api/errors";
import { clientRequest } from "@/lib/api/client";
import type { User } from "@/lib/api/types";
import { homePathForRole } from "@/lib/navigation/role-workspace";

const loginSchema = z.object({
  email: z.string().trim().email("Enter a valid email address").max(254),
  password: z.string().min(8, "Password must be at least 8 characters").max(72),
});

type LoginValues = z.infer<typeof loginSchema>;

export function LoginForm() {
  const router = useRouter();
  const [formError, setFormError] = useState<string | null>(null);
  const form = useForm<LoginValues>({
    resolver: zodResolver(loginSchema),
    defaultValues: { email: "", password: "" },
  });

  async function onSubmit(values: LoginValues) {
    setFormError(null);
    try {
      const signedIn = await clientRequest<User>("/api/auth/login", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          email: values.email.trim(),
          password: values.password.trim(),
        }),
      });
      if (signedIn.data.must_change_password) {
        router.replace("/set-password");
      } else {
        router.replace(homePathForRole(signedIn.data.role));
      }
      router.refresh();
    } catch (error) {
      setFormError(error instanceof ApiError ? error.message : "Sign-in could not be completed");
    }
  }

  return (
    <form
      className="mt-6 space-y-4"
      noValidate
      onSubmit={(event) => {
        event.preventDefault();
        void form.handleSubmit(onSubmit)(event);
      }}
    >
      <label className="block text-sm">
        <span className="form-label">Email</span>
        <input
          type="email"
          className="form-control mt-1"
          autoComplete="email"
          {...form.register("email")}
        />
        {form.formState.errors.email ? (
          <span className="mt-1 block text-xs text-[#9b3d2f]">
            {form.formState.errors.email.message}
          </span>
        ) : null}
      </label>
      <label className="block text-sm">
        <span className="form-label">Password</span>
        <input
          type="password"
          className="form-control mt-1"
          autoComplete="current-password"
          {...form.register("password")}
        />
        {form.formState.errors.password ? (
          <span className="mt-1 block text-xs text-[#9b3d2f]">
            {form.formState.errors.password.message}
          </span>
        ) : null}
      </label>
      {formError ? <p className="text-sm text-[#9b3d2f]">{formError}</p> : null}
      <ActionButton
        type="submit"
        icon={LogIn}
        loading={form.formState.isSubmitting}
        loadingLabel="Signing in…"
        className="btn btn-primary w-full sm:w-auto"
      >
        Sign in
      </ActionButton>
    </form>
  );
}