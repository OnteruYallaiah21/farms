"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useQuery } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";
import { LogOut, UserRound } from "lucide-react";

import { BrandMark } from "@/components/brand-mark";
import { ColoredNavIcon } from "@/components/colored-icon-badge";
import { Spinner } from "@/components/spinner";
import { backendPath, clientRequest } from "@/lib/api/client";
import type { User } from "@/lib/api/types";
import { visiblePersonName } from "@/lib/labels";
import { RoleAccessGuard } from "@/components/role-access-guard";
import { roleWorkSummary } from "@/lib/navigation/role-workspace";
import { isAdmin } from "@/lib/auth/permissions";
import { isNavActive, roleDisplayName, visibleSpecNavigation } from "@/lib/navigation/spec-navigation";

function ProfileMenu() {
  const pathname = usePathname();
  const router = useRouter();
  const menuRef = useRef<HTMLDivElement>(null);
  const [menuPath, setMenuPath] = useState<string | null>(null);
  const [signingOut, setSigningOut] = useState(false);
  const menuOpen = menuPath === pathname;
  const profileActive = pathname === "/profile" || pathname.startsWith("/profile/");

  function closeMenu() {
    setMenuPath(null);
  }

  async function logout() {
    closeMenu();
    setSigningOut(true);
    try {
      await fetch("/api/auth/logout", { method: "POST", credentials: "same-origin" });
      router.replace("/");
      router.refresh();
    } finally {
      setSigningOut(false);
    }
  }

  useEffect(() => {
    if (!menuOpen) {
      return;
    }
    function onPointerDown(event: PointerEvent) {
      if (!menuRef.current?.contains(event.target as Node)) {
        closeMenu();
      }
    }
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") {
        closeMenu();
      }
    }
    document.addEventListener("pointerdown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("pointerdown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [menuOpen]);

  return (
    <div className="relative" ref={menuRef}>
      <button
        type="button"
        aria-label="Profile"
        aria-haspopup="menu"
        aria-expanded={menuOpen}
        onClick={() => setMenuPath((openPath) => (openPath === pathname ? null : pathname))}
        className={`inline-flex h-11 w-11 items-center justify-center rounded-full border ${
          profileActive || menuOpen
            ? "border-[var(--accent-tab)] bg-white text-[#00313C]"
            : "border-[rgb(136_139_141_/_0.5)] bg-white text-[#00313C] hover:border-[var(--accent-contact)] hover:text-[var(--accent-contact)]"
        }`}
      >
        <UserRound size={18} />
      </button>
      {menuOpen ? (
        <div
          role="menu"
          className="surface-card absolute right-0 z-20 mt-2 w-44 overflow-hidden rounded-2xl py-1 shadow-sm"
        >
          <Link
            href="/profile"
            role="menuitem"
            className="link-contact flex min-h-11 items-center gap-2 px-4 py-2 text-sm hover:bg-[#F4F7F8]"
            onClick={closeMenu}
          >
            <UserRound size={16} aria-hidden="true" />
            Profile
          </Link>
          <button
            type="button"
            role="menuitem"
            onClick={logout}
            disabled={signingOut}
            className="btn-ghost link-contact flex min-h-11 w-full items-center gap-2 px-4 py-2 text-left text-sm"
          >
            {signingOut ? <Spinner /> : <LogOut size={16} aria-hidden="true" />}
            {signingOut ? "Signing out…" : "Sign out"}
          </button>
        </div>
      ) : null}
    </div>
  );
}

export function AppShell({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  const me = useQuery({
    queryKey: ["me"],
    queryFn: () => clientRequest<User>(backendPath("auth/me")),
  });

  const user = me.data?.data;
  const visibleLinks = visibleSpecNavigation(user?.role);

  return (
    <div className="flex min-h-full min-w-0 flex-1 flex-col bg-[#F4F7F8] lg:flex-row">
      <aside className="border-b border-[rgb(136_139_141_/_0.3)] bg-white lg:w-72 lg:border-b-0 lg:border-r">
        <div className="flex items-center justify-between gap-3 px-4 py-3 lg:px-6 lg:py-6">
          <Link href="/" className="flex min-w-0 items-center gap-3">
            <BrandMark size="sm" />
            <div className="min-w-0">
              <p className="truncate text-sm font-semibold text-[#00313C]">Sri Renuka Dairy</p>
              <p className="text-xs text-[#63666A]">Farm management</p>
            </div>
          </Link>
          <div className="lg:hidden">
            <ProfileMenu />
          </div>
        </div>
        <nav className="tab-bar flex-nowrap overflow-x-auto px-3 pb-3 lg:flex-col lg:flex-wrap lg:overflow-visible">
          {me.isLoading ? (
            <div className="flex items-center gap-2 px-3 py-2 text-sm text-[#63666A]">
              <Spinner />
              Loading menu…
            </div>
          ) : null}
          {visibleLinks.map((link) => {
            const Icon = link.icon;
            const active = isNavActive(pathname, link.href);
            return (
              <Link
                key={link.href}
                href={link.href}
                className={`tab inline-flex shrink-0 items-center gap-2 lg:items-start lg:py-2.5 ${active ? "tab-active" : ""}`}
                aria-current={active ? "page" : undefined}
                title={`${link.label} — ${link.hint}`}
              >
                <ColoredNavIcon href={link.href} icon={Icon} size={16} boxClassName="h-8 w-8 lg:mt-0.5" />
                <span className="min-w-0">
                  <span className="block truncate text-left">{link.label}</span>
                  <span className="mt-0.5 hidden max-w-[14rem] text-left text-[11px] font-normal leading-snug text-[#63666A] lg:block">
                    {link.hint}
                  </span>
                </span>
              </Link>
            );
          })}
        </nav>
        <div className="hidden border-t border-[rgb(136_139_141_/_0.3)] px-6 py-6 lg:block">
          <p className="inline-flex items-center gap-2 text-sm font-medium text-[#63666A]">
            {me.isLoading ? <Spinner /> : null}
            {visiblePersonName(user?.display_name, user?.username) ||
              (me.isLoading ? "Loading account…" : "Signed in")}
          </p>
          {user?.role ? (
            <>
              <p className="text-xs font-medium text-[#00313C]">{roleDisplayName(user.role)}</p>
              <p className="mt-2 text-xs leading-5 text-[#63666A]">{roleWorkSummary(user.role)}</p>
            </>
          ) : null}
        </div>
      </aside>
      <div className="flex min-h-full min-w-0 flex-1 flex-col">
        <header className="hidden items-center justify-between border-b border-[rgb(136_139_141_/_0.3)] bg-[#F4F7F8] px-6 py-4 lg:flex">
          <p className="inline-flex items-center gap-2 text-sm text-[#63666A]">
            {me.isLoading ? <Spinner /> : null}
            {visiblePersonName(user?.display_name, user?.username) || (me.isLoading ? "Loading…" : "")}
            {user?.role ? <span className="text-[#00B2A9]">· {roleDisplayName(user.role)}</span> : null}
          </p>
          <div className="ml-auto">
            <ProfileMenu />
          </div>
        </header>
        <main className="min-w-0 flex-1 px-4 py-5 pb-[max(1.25rem,env(safe-area-inset-bottom))] sm:px-6 sm:py-8 lg:px-8">
          <RoleAccessGuard role={user?.role} loading={me.isLoading}>
            {children}
          </RoleAccessGuard>
        </main>
      </div>
    </div>
  );
}