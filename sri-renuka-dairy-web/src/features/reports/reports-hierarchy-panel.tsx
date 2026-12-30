"use client";

import Link from "next/link";
import { ChevronRight } from "lucide-react";

import {
  accessLabel,
  reportHierarchyLevels,
  statusLabel,
  type ReportAccess,
  type ReportStatus,
} from "@/lib/reports/report-hierarchy";

function StatusPill({ status }: { status: ReportStatus }) {
  const tone =
    status === "live"
      ? "bg-[#E6F7F5] text-[#00786C]"
      : status === "partial"
        ? "bg-[#FFF8E6] text-[#8A6A00]"
        : "bg-[#F4F7F8] text-[#63666A]";
  return (
    <span className={`shrink-0 rounded-full px-2.5 py-0.5 text-xs font-medium ${tone}`}>
      {statusLabel(status)}
    </span>
  );
}

function AccessPill({ access }: { access: ReportAccess }) {
  return (
    <span className="rounded-full bg-[#F4F7F8] px-2.5 py-0.5 text-xs text-[#63666A]">{accessLabel(access)}</span>
  );
}

export function ReportsHierarchyPanel() {
  return (
    <div className="space-y-8">
      <p className="max-w-3xl text-sm leading-7 text-[#63666A]">
        Three levels — from today&apos;s overview down to health, stock, sales, and money. Matches the specification report list.
        Items marked <strong className="font-medium text-[#00313C]">Available now</strong> open existing screens; others are on the
        roadmap.
      </p>

      <ol className="space-y-10">
        {reportHierarchyLevels.map((tier) => (
          <li key={tier.level} className="space-y-4">
            <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1 border-b border-[rgb(136_139_141_/_0.2)] pb-3">
              <span className="font-mono text-sm font-semibold text-[#00B2A9]">Level {tier.level}</span>
              <h2 className="font-serif text-2xl text-[#00313C]">{tier.title}</h2>
              <p className="w-full text-sm text-[#63666A]">{tier.description}</p>
            </div>

            <ul className="space-y-6 pl-0 sm:pl-4">
              {tier.groups.map((group) => (
                <li key={group.id} className="space-y-3">
                  <div className="flex flex-wrap items-center gap-2">
                    <h3 className="font-medium text-[#00313C]">{group.title}</h3>
                    <AccessPill access={group.access} />
                  </div>
                  <p className="text-sm text-[#63666A]">{group.summary}</p>

                  <ul className="space-y-2 border-l-2 border-[#00B2A9]/30 pl-4">
                    {group.reports.map((report) => (
                      <li key={report.id}>
                        {report.href ? (
                          <Link
                            href={report.href}
                            className="surface-card flex flex-col gap-2 rounded-2xl p-4 transition hover:border-[#00B2A9] sm:flex-row sm:items-center sm:justify-between"
                          >
                            <span className="min-w-0">
                              <span className="flex items-center gap-2 font-medium text-[#00313C]">
                                {report.title}
                                <ChevronRight size={16} className="text-[#00B2A9]" aria-hidden="true" />
                              </span>
                              <span className="mt-1 block text-sm text-[#63666A]">{report.summary}</span>
                            </span>
                            <span className="flex flex-wrap gap-2">
                              <StatusPill status={report.status} />
                              <AccessPill access={report.access} />
                            </span>
                          </Link>
                        ) : (
                          <span className="surface-card flex flex-col gap-2 rounded-2xl p-4 sm:flex-row sm:items-center sm:justify-between">
                            <span className="min-w-0">
                              <span className="block font-medium text-[#00313C]">{report.title}</span>
                              <span className="mt-1 block text-sm text-[#63666A]">{report.summary}</span>
                            </span>
                            <span className="flex flex-wrap gap-2">
                              <StatusPill status={report.status} />
                              <AccessPill access={report.access} />
                            </span>
                          </span>
                        )}
                      </li>
                    ))}
                  </ul>
                </li>
              ))}
            </ul>
          </li>
        ))}
      </ol>
    </div>
  );
}