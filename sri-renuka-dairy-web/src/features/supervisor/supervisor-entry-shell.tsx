"use client";

import Link from "next/link";

export function SupervisorEntryShell({
  title,
  description,
  children,
}: {
  title: string;
  description: string;
  children: React.ReactNode;
}) {
  return (
    <div className="space-y-6">
      <div>
        <p className="text-sm text-[#63666A]">
          <Link href="/dashboard" className="link-contact font-medium">
            ← Back to Home
          </Link>
        </p>
        <h1 className="page-title mt-3">{title}</h1>
        <p className="mt-2 max-w-3xl text-sm leading-6 text-[#63666A]">{description}</p>
      </div>
      {children}
    </div>
  );
}