"use client";

import Link from "next/link";

import { ViewFormatGallery } from "@/components/view-format-gallery";
import { bulkSeedSummary, demoAnimals, demoLogins, demoWorkflows } from "@/lib/demo/test-data-catalog";

export function TestDataReferenceView() {
  return (
    <div className="space-y-10">
      <section className="space-y-3">
        <h2 className="font-serif text-2xl text-[#00313C]">Test logins</h2>
        <p className="text-sm text-[#63666A]">
          Run <code className="rounded bg-[#F4F7F8] px-1">make seed</code> in the API project to load demo rows below.
        </p>
        <div className="table-scroll surface-card overflow-hidden rounded-[1.6rem]">
          <table className="min-w-full text-left text-sm">
            <thead className="bg-[#F4F7F8] text-[#63666A]">
              <tr>
                <th className="px-4 py-3 font-medium">Role</th>
                <th className="px-4 py-3 font-medium">Email (sign-in)</th>
                <th className="px-4 py-3 font-medium">Password</th>
                <th className="px-4 py-3 font-medium">Use for</th>
              </tr>
            </thead>
            <tbody>
              {demoLogins.map((row) => (
                <tr key={row.email} className="border-t border-[rgb(136_139_141_/_0.15)]">
                  <td className="px-4 py-3">{row.role}</td>
                  <td className="px-4 py-3 font-mono text-xs">{row.email}</td>
                  <td className="px-4 py-3 font-mono text-xs">{row.password}</td>
                  <td className="px-4 py-3">{row.note}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>

      <section className="space-y-3">
        <h2 className="font-serif text-2xl text-[#00313C]">Demo animals</h2>
        <div className="table-scroll surface-card overflow-hidden rounded-[1.6rem]">
          <table className="min-w-full text-left text-sm">
            <thead className="bg-[#F4F7F8] text-[#63666A]">
              <tr>
                <th className="px-4 py-3 font-medium">Number</th>
                <th className="px-4 py-3 font-medium">Name</th>
                <th className="px-4 py-3 font-medium">Status</th>
                <th className="px-4 py-3 font-medium">What to check</th>
                <th className="px-4 py-3 font-medium">Open</th>
              </tr>
            </thead>
            <tbody>
              {demoAnimals.map((row) => (
                <tr key={row.no} className="border-t border-[rgb(136_139_141_/_0.15)]">
                  <td className="px-4 py-3 font-mono text-xs">{row.no}</td>
                  <td className="px-4 py-3">{row.name}</td>
                  <td className="px-4 py-3">{row.status}</td>
                  <td className="px-4 py-3">{row.note}</td>
                  <td className="px-4 py-3">
                    {row.status !== "DEAD" ? (
                      <Link href={`/animals?q=${encodeURIComponent(row.no)}`} className="link-contact">
                        Search animals
                      </Link>
                    ) : (
                      <span className="text-[#63666A]">History only</span>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>

      <section className="space-y-3">
        <h2 className="font-serif text-2xl text-[#00313C]">Bulk operations seed</h2>
        <p className="text-sm text-[#63666A]">
          Loads <strong className="font-medium text-[#00313C]">90 days</strong> of morning/evening{" "}
          <code className="rounded bg-[#F4F7F8] px-1">milk</code>, <code className="rounded bg-[#F4F7F8] px-1">feed</code>, and{" "}
          <code className="rounded bg-[#F4F7F8] px-1">daily activity</code> for every active buffalo, plus monthly sales and
          approved bills for Trends &amp; analytics. Command:{" "}
          <code className="rounded bg-[#F4F7F8] px-1">{bulkSeedSummary.command}</code>
          {bulkSeedSummary.window ? ` — ${bulkSeedSummary.window}.` : "."}
        </p>
        <ul className="list-disc space-y-1 pl-5 text-sm text-[#63666A]">
          <li>{bulkSeedSummary.perBuffalo}</li>
          <li>{bulkSeedSummary.analytics}</li>
        </ul>
      </section>

      <section className="space-y-3">
        <h2 className="font-serif text-2xl text-[#00313C]">Sample workflows</h2>
        <ul className="grid gap-3 sm:grid-cols-2">
          {demoWorkflows.map((item) => (
            <li key={item.area} className="surface-card rounded-[1.4rem] p-4 text-sm">
              <p className="font-medium text-[#00313C]">{item.area}</p>
              <p className="mt-1 text-[#63666A]">{item.where}</p>
              <p className="mt-2 text-[#00B388]">{item.sample}</p>
            </li>
          ))}
        </ul>
      </section>

      <section className="space-y-3 border-t border-[rgb(136_139_141_/_0.2)] pt-8">
        <h2 className="font-serif text-2xl text-[#00313C]">View formats</h2>
        <ViewFormatGallery />
      </section>
    </div>
  );
}