import { Milk, PawPrint } from "lucide-react";

import { displayLabel } from "@/lib/labels";
import { viewFormatLabels } from "@/lib/demo/test-data-catalog";

/** Static samples of standard UI patterns for QA and design review. */
export function ViewFormatGallery() {
  return (
    <div className="space-y-8">
      <p className="text-sm text-[#63666A]">
        Reference layouts used across the farm app. Match these when adding new screens.
      </p>

      <section className="space-y-3">
        <h3 className="font-medium text-[#00313C]">{viewFormatLabels.metricTile}</h3>
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          <div className="surface-card rounded-[1.6rem] p-5">
            <span className="inline-flex h-10 w-10 items-center justify-center rounded-full bg-[#F4F7F8] text-[#00B2A9]">
              <PawPrint size={18} aria-hidden="true" />
            </span>
            <p className="mt-3 text-xs uppercase tracking-wide text-[#63666A]">Total animals</p>
            <p className="mt-2 font-serif text-3xl text-[#00B388]">5</p>
          </div>
          <div className="surface-card rounded-[1.6rem] p-5">
            <span className="inline-flex h-10 w-10 items-center justify-center rounded-full bg-[#F4F7F8] text-[#00B2A9]">
              <Milk size={18} aria-hidden="true" />
            </span>
            <p className="mt-3 text-xs uppercase tracking-wide text-[#63666A]">Milk today (L)</p>
            <p className="mt-2 font-serif text-3xl text-[#00B388]">6.75</p>
          </div>
        </div>
      </section>

      <section className="space-y-3">
        <h3 className="font-medium text-[#00313C]">{viewFormatLabels.moduleCard}</h3>
        <div className="surface-card flex max-w-md gap-3 rounded-[1.4rem] p-4">
          <span className="inline-flex h-11 w-11 shrink-0 items-center justify-center rounded-2xl bg-[#F4F7F8] text-[#00B2A9]">
            <PawPrint size={20} aria-hidden="true" />
          </span>
          <span>
            <span className="block font-medium text-[#00313C]">Animal management</span>
            <span className="mt-1 block text-sm text-[#63666A]">Animal list, full history, and registration</span>
          </span>
        </div>
      </section>

      <section className="space-y-3">
        <h3 className="font-medium text-[#00313C]">{viewFormatLabels.dataTable}</h3>
        <div className="surface-card overflow-hidden rounded-[1.6rem]">
          <div className="table-scroll">
            <table className="min-w-full text-left text-sm">
              <thead className="bg-[#F4F7F8] text-[#63666A]">
                <tr>
                  <th className="px-4 py-3 font-medium">Animal</th>
                  <th className="px-4 py-3 font-medium">Session</th>
                  <th className="px-4 py-3 font-medium">Milk</th>
                  <th className="px-4 py-3 font-medium">Status</th>
                </tr>
              </thead>
              <tbody>
                <tr className="border-t border-[rgb(136_139_141_/_0.15)]">
                  <td className="px-4 py-3 font-medium text-[#00313C]">BF-001 · Lakshmi</td>
                  <td className="px-4 py-3">Morning</td>
                  <td className="px-4 py-3">6.750 L</td>
                  <td className="px-4 py-3">{displayLabel("SUBMITTED")}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </section>

      <section className="space-y-3">
        <h3 className="font-medium text-[#00313C]">{viewFormatLabels.statusChip}</h3>
        <p className="flex flex-wrap gap-2 text-sm">
          {["ACTIVE", "SUBMITTED", "PENDING", "APPROVED", "DEAD"].map((code) => (
            <span key={code} className="rounded-full bg-[#F4F7F8] px-3 py-1 text-[#00313C]">
              {displayLabel(code)}
            </span>
          ))}
        </p>
      </section>

      <section className="space-y-3">
        <h3 className="font-medium text-[#00313C]">{viewFormatLabels.formField}</h3>
        <div className="surface-card max-w-md space-y-3 rounded-2xl p-4">
          <label className="block text-sm">
            <span className="form-label">Sample field</span>
            <input className="form-control mt-1" readOnly value="BF-001" />
          </label>
          <label className="block text-sm">
            <span className="form-label">Quantity (L)</span>
            <input className="form-control mt-1" readOnly value="6.750" />
          </label>
        </div>
      </section>
    </div>
  );
}