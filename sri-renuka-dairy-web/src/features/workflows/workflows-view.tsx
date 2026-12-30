"use client";

import { ChevronDown, Shield, UserRound, Users } from "lucide-react";
import { useMemo, useState } from "react";

import {
  formsForRole,
  roleSummaries,
  workflowsForRole,
  type RoleFilter,
  type RoleKey,
} from "@/features/workflows/catalog";

const filters: Array<{ id: RoleFilter; label: string; icon: typeof Users }> = [
  { id: "ALL", label: "All roles", icon: Users },
  { id: "ADMIN", label: "Admin", icon: Shield },
  { id: "OPERATOR", label: "Supervisor", icon: UserRound },
];

const roleTone: Record<RoleKey, string> = {
  ADMIN: "bg-[#00B2A9] text-white",
  OPERATOR: "bg-[#00A3E0] text-white",
  WORKER: "bg-[#00313C] text-white",
  SYSTEM: "bg-white text-[#00313C]",
};

export function WorkflowsView() {
  const [role, setRole] = useState<RoleFilter>("ALL");
  const [openId, setOpenId] = useState<string | null>("F03");

  const visibleWorkflows = useMemo(() => workflowsForRole(role), [role]);
  const visibleForms = useMemo(() => formsForRole(role), [role]);
  const summaries =
    role === "ALL"
      ? (["ADMIN", "OPERATOR", "WORKER"] as const)
      : ([role] as const);

  return (
    <div className="space-y-10">
      <div>
        <p className="text-sm font-medium uppercase tracking-[0.22em] text-[#00313C]">
          Farm work
        </p>
        <h1 className="mt-2 font-serif text-4xl text-[#00313C] sm:text-5xl">
          Admin and Supervisor
        </h1>
        <p className="mt-4 max-w-3xl text-base leading-8 text-[#63666A]">
          Choose a role to see its forms and the 21 daily workflows. Switching
          roles here is for review only. Live farm records stay behind sign-in.
        </p>
      </div>

      <div className="tab-bar" role="tablist" aria-label="Role filter">
        {filters.map((filter) => {
          const Icon = filter.icon;
          const selected = role === filter.id;
          return (
            <button
              key={filter.id}
              type="button"
              role="tab"
              aria-selected={selected}
              onClick={() => setRole(filter.id)}
              className={`tab ${selected ? "tab-active" : ""}`}
            >
              <Icon size={16} aria-hidden="true" />
              {filter.label}
            </button>
          );
        })}
      </div>

      <section className="grid gap-4 lg:grid-cols-3">
        {summaries.map((key) => {
          const item = roleSummaries[key];
          return (
            <article
              key={key}
              className="surface-card rounded-[1.6rem] p-6"
            >
              <p className="text-xs uppercase tracking-wide text-[#00313C]">
                {item.duty}
              </p>
              <h2 className="mt-2 font-serif text-3xl text-[#00313C]">{item.title}</h2>
              <p className="mt-3 text-sm leading-7 text-[#63666A]">{item.summary}</p>
            </article>
          );
        })}
      </section>

      <section>
        <h2 className="font-serif text-3xl text-[#00313C]">Forms and actions</h2>
        <div className="mt-5 overflow-hidden surface-card rounded-[1.6rem]">
          <div className="hidden grid-cols-[8rem_minmax(0,1fr)_minmax(0,1.2fr)_minmax(0,1fr)] gap-4 border-b border-[rgb(136_139_141_/_0.3)] px-5 py-3 text-xs uppercase tracking-wide text-[#63666A] md:grid">
            <p>Role</p>
            <p>Action</p>
            <p>What this person enters</p>
            <p>After submission</p>
          </div>
          <ul>
            {visibleForms.map((form) => (
              <li
                key={`${form.owner}-${form.action}`}
                className="grid gap-2 border-b border-[rgb(136_139_141_/_0.3)] px-5 py-4 last:border-b-0 md:grid-cols-[8rem_minmax(0,1fr)_minmax(0,1.2fr)_minmax(0,1fr)] md:gap-4"
              >
                <p className="text-sm font-medium text-[#00313C]">{form.owner}</p>
                <p className="font-medium text-[#63666A]">{form.action}</p>
                <p className="text-sm leading-6 text-[#63666A]">{form.enters}</p>
                <p className="text-sm leading-6 text-[#63666A]">{form.after}</p>
              </li>
            ))}
          </ul>
        </div>
      </section>

      <section>
        <h2 className="font-serif text-3xl text-[#00313C]">Workflows</h2>
        <p className="mt-2 text-sm leading-7 text-[#63666A]">
          Open a workflow to see who acts next, the exception rule, and the record that must be kept.
        </p>
        <ul className="mt-5 space-y-3">
          {visibleWorkflows.map((workflow) => {
            const open = openId === workflow.id;
            return (
              <li
                key={workflow.id}
                className="overflow-hidden surface-card rounded-[1.6rem]"
              >
                <button
                  type="button"
                  aria-expanded={open}
                  onClick={() => setOpenId(open ? null : workflow.id)}
                  className="flex w-full items-start justify-between gap-4 px-5 py-4 text-left"
                >
                  <span>
                    <span className="text-xs font-medium uppercase tracking-wide text-[#00313C]">
                      {workflow.id}
                    </span>
                    <span className="mt-1 block font-serif text-2xl text-[#00313C]">
                      {workflow.title}
                    </span>
                    <span className="mt-2 block text-sm text-[#63666A]">
                      {workflow.roles.join(" · ")}
                    </span>
                  </span>
                  <span className="inline-flex items-center gap-1 text-sm text-[#00313C]">
                    {open ? "Hide" : "Open"}
                    <ChevronDown size={16} className={`transition-transform ${open ? "rotate-180" : ""}`} />
                  </span>
                </button>
                {open ? (
                  <div className="border-t border-[rgb(136_139_141_/_0.3)] px-5 py-5">
                    <ol className="space-y-3">
                      {workflow.steps.map((step, index) => (
                        <li key={`${workflow.id}-${index}`} className="flex flex-wrap items-start gap-3">
                          <span
                            className={`rounded-full px-3 py-1 text-xs font-medium ${roleTone[step.role]}`}
                          >
                            {step.role}
                          </span>
                          <span className="text-sm leading-6 text-[#63666A]">{step.action}</span>
                        </li>
                      ))}
                    </ol>
                    <p className="mt-4 text-sm leading-6 text-[#63666A]">
                      Exception: {workflow.exception}
                    </p>
                    <p className="mt-2 text-sm leading-6 text-[#63666A]">
                      Record: {workflow.record}
                    </p>
                  </div>
                ) : null}
              </li>
            );
          })}
        </ul>
      </section>
    </div>
  );
}
