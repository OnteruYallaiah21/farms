import Link from "next/link";

import { SpecModuleShell } from "@/components/spec-module-shell";
import { settingsLinks } from "@/lib/navigation/spec-navigation";

export default function SettingsPage() {
  return (
    <SpecModuleShell
      title="Users and settings"
      description="Add users with email and a temporary password, assign roles, and review audit history. New users set their own password on first sign-in."
    >
      <div className="grid gap-4 sm:grid-cols-3">
        {settingsLinks.map((link) => {
          const Icon = link.icon;
          return (
            <Link
              key={link.href}
              href={link.href}
              className="surface-card flex items-center gap-3 rounded-[1.6rem] p-5 transition hover:border-[#00B2A9]"
            >
              <span className="inline-flex h-10 w-10 items-center justify-center rounded-full bg-[#F4F7F8] text-[#00B2A9]">
                <Icon size={18} aria-hidden="true" />
              </span>
              <span className="font-medium text-[#00313C]">{link.label}</span>
            </Link>
          );
        })}
      </div>
    </SpecModuleShell>
  );
}