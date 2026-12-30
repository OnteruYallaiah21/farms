"use client";

import { usePathname, useRouter } from "next/navigation";
import { useEffect } from "react";

import { LoadingPanel } from "@/components/status-panel";
import type { RoleName } from "@/lib/api/types";
import { canAccessAppPath, homePathForRole } from "@/lib/navigation/role-workspace";

export function RoleAccessGuard({
  role,
  loading,
  children,
}: {
  role: RoleName | string | undefined;
  loading: boolean;
  children: React.ReactNode;
}) {
  const pathname = usePathname();
  const router = useRouter();
  const allowed = Boolean(role) && canAccessAppPath(role, pathname);

  useEffect(() => {
    if (loading || !role) {
      return;
    }
    if (!canAccessAppPath(role, pathname)) {
      router.replace(homePathForRole(role));
    }
  }, [loading, pathname, role, router]);

  if (loading) {
    return <LoadingPanel message="Loading workspace…" />;
  }
  if (!allowed) {
    return <LoadingPanel message="Opening your workspace…" />;
  }

  return children;
}