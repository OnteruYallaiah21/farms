import Link from "next/link";
import { redirect } from "next/navigation";
import { ArrowLeft } from "lucide-react";

import { BrandMark } from "@/components/brand-mark";
import { LoginForm } from "@/features/auth/login-form";
import { apiRequest } from "@/lib/api/server";
import type { User } from "@/lib/api/types";
import { hasSession } from "@/lib/auth/session";
import { homePathForRole } from "@/lib/navigation/role-workspace";

export const instant = false;

export default async function LoginPage() {
  if (await hasSession()) {
    try {
      const profile = await apiRequest<User>("/api/v1/auth/me");
      if (profile.body?.data?.must_change_password) {
        redirect("/set-password");
      }
      redirect(homePathForRole(profile.body?.data?.role));
    } catch {
      redirect("/dashboard");
    }
  }

  return (
    <div className="flex min-h-full flex-1 flex-col bg-[#F4F7F8] px-4 py-6 text-[#63666A] sm:px-6 sm:py-10">
      <div className="mx-auto flex w-full max-w-lg flex-col">
        <Link href="/" className="flex min-w-0 items-center gap-3">
          <BrandMark size="sm" preload />
          <div className="min-w-0">
            <p className="truncate text-sm font-semibold text-[#00313C]">Sri Renuka Dairy</p>
            <p className="text-xs text-[#63666A]">Farm to Family</p>
          </div>
        </Link>
        <section className="surface-card mt-6 rounded-2xl p-5 sm:mt-10 sm:p-8">
          <h1 className="page-title">Sign in</h1>
          <p className="mt-3 text-sm leading-6 text-[#63666A]">
            Use your farm email and password. New users must set a permanent password on first sign-in. Roles: Admin (animals, registration,
            approvals) and Supervisor (animal details, corrections, daily farm work).
          </p>
          <LoginForm />
          {process.env.NODE_ENV === "development" ? (
            <p className="mt-4 rounded-xl border border-[rgb(136_139_141_/_0.25)] bg-[#F4F7F8] px-3 py-2 text-xs leading-5 text-[#63666A]">
              <span className="font-medium text-[#00313C]">Local dev admin:</span>{" "}
              <span className="font-mono">support@rdairyfarms.com</span> · password{" "}
              <span className="font-mono">Welcome@8</span> (capital W, @ then 8). API must be up on{" "}
              <span className="font-mono">127.0.0.1:8081</span>.
            </p>
          ) : null}
          <Link href="/" className="link-contact mt-6 inline-flex items-center gap-2 text-sm">
            <ArrowLeft size={16} aria-hidden="true" />
            Back to home
          </Link>
        </section>
      </div>
    </div>
  );
}
