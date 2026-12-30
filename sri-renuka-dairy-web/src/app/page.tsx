import Link from "next/link";
import { ArrowRight, ClipboardCheck, LayoutDashboard, LogIn, Milk, PawPrint } from "lucide-react";

import { BrandMark } from "@/components/brand-mark";
import { hasSession } from "@/lib/auth/session";

export const instant = false;

const highlights = [
  {
    title: "Animal care",
    text: "Keep each buffalo and cow identified, housed, and ready for daily work.",
    icon: PawPrint,
  },
  {
    title: "Daily milk",
    text: "Record morning and evening milk against the animal tag.",
    icon: Milk,
  },
  {
    title: "Farm approvals",
    text: "Supervisors raise corrections and bills. Admins review them before they become farm records.",
    icon: ClipboardCheck,
  },
] as const;

const roles = [
  {
    title: "Admin",
    text: "Register animals, watch animal totals, and decide pending approvals.",
  },
  {
    title: "Supervisor",
    text: "Check animal details, raise corrections, and submit daily farm work.",
  },
] as const;

export default async function HomePage() {
  const signedIn = await hasSession();
  const primaryHref = signedIn ? "/dashboard" : "/login";
  const primaryLabel = signedIn ? "Open dashboard" : "Sign in";

  return (
    <div className="flex min-h-full flex-1 flex-col bg-[#F4F7F8] text-[#63666A]">
      <header className="sticky top-0 z-20 border-b border-[rgb(136_139_141_/_0.3)] bg-white/90 backdrop-blur-md">
        <div className="mx-auto flex w-full max-w-6xl items-center justify-between gap-3 px-4 py-3 sm:px-8">
          <Link href="/" className="flex min-w-0 items-center gap-2 sm:gap-3">
            <BrandMark size="sm" />
            <div className="min-w-0">
              <p className="truncate font-serif text-base leading-none text-[#00313C] sm:text-lg">
                Sri Renuka Dairy
              </p>
              <p className="mt-1 hidden text-xs tracking-wide text-[#63666A] sm:block">
                Farm to Family
              </p>
            </div>
          </Link>
          <Link
            href={primaryHref}
            className="btn btn-secondary shrink-0"
          >
            {signedIn ? <LayoutDashboard size={16} aria-hidden="true" /> : <LogIn size={16} aria-hidden="true" />}
            {primaryLabel}
          </Link>
        </div>
      </header>

      <main className="flex w-full flex-1 flex-col">
        <section className="bg-[#00313C] px-4 py-10 text-center text-white sm:px-8 sm:py-14 lg:py-20 lg:text-left">
          <div className="mx-auto flex w-full max-w-6xl flex-col items-center gap-8 lg:flex-row lg:items-center lg:gap-16">
            <BrandMark size="hero" preload />
            <div className="max-w-2xl">
              <p className="text-sm font-medium uppercase tracking-[0.22em] text-white sm:tracking-[0.28em]">
                From the farm
              </p>
              <h1 className="mt-4 font-serif text-4xl leading-[0.95] text-white sm:text-6xl">
                Farm to Family
              </h1>
              <p className="mt-4 text-xl text-white">Sri Renuka Dairy</p>
              <p className="mt-5 text-base leading-8 text-white sm:text-lg">
                A calm dairy workspace for animal records, daily milk, and the people
                who care for the animals. Sign in to open the work for your role.
              </p>
              <div className="mt-8 flex flex-wrap justify-center gap-3 lg:justify-start">
                <Link
                  href={primaryHref}
                  className="btn btn-primary w-full sm:w-auto"
                >
                  {signedIn ? <LayoutDashboard size={16} aria-hidden="true" /> : <LogIn size={16} aria-hidden="true" />}
                  {signedIn ? "Continue to dashboard" : "Sign in to the farm"}
                </Link>
              </div>
            </div>
          </div>
        </section>

        <section className="px-4 py-10 sm:px-8 sm:py-16">
          <div className="mx-auto w-full max-w-6xl">
            <p className="text-sm font-medium uppercase tracking-[0.22em] text-[#00313C]">
              Daily dairy work
            </p>
            <h2 className="mt-2 font-serif text-3xl text-[#00313C] sm:text-4xl">
              Keep animals, milk, and approvals in one place
            </h2>
            <ul className="mt-8 grid gap-5 md:grid-cols-3">
              {highlights.map((item) => {
                const Icon = item.icon;
                return (
                  <li
                    key={item.title}
                    className="surface-card rounded-[1.6rem] p-6"
                  >
                    <span className="inline-flex h-12 w-12 items-center justify-center rounded-2xl bg-[#00B2A9] text-white">
                      <Icon aria-hidden="true" className="h-5 w-5" />
                    </span>
                    <h3 className="mt-5 font-serif text-2xl text-[#00313C]">{item.title}</h3>
                    <p className="mt-3 text-sm leading-7 text-[#63666A]">{item.text}</p>
                  </li>
                );
              })}
            </ul>
          </div>
        </section>

        <section className="px-4 py-10 sm:px-8 sm:py-16">
          <div className="mx-auto w-full max-w-6xl">
            <p className="text-sm font-medium uppercase tracking-[0.22em] text-[#00313C]">
              Farm roles
            </p>
            <h2 className="mt-2 font-serif text-3xl text-[#00313C] sm:text-4xl">
              Each role opens the work it is allowed to do
            </h2>
            <ul className="mt-8 grid gap-5 md:grid-cols-2">
              {roles.map((item) => (
                <li
                  key={item.title}
                  className="surface-card rounded-[1.6rem] p-6"
                >
                  <h3 className="font-serif text-2xl text-[#00313C]">{item.title}</h3>
                  <p className="mt-3 text-sm leading-7 text-[#63666A]">{item.text}</p>
                </li>
              ))}
            </ul>
          </div>
        </section>
      </main>

      <footer className="bg-[#00313C] px-4 py-8 text-white sm:px-8">
        <div className="mx-auto flex w-full max-w-6xl flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <div className="flex items-center gap-3">
            <BrandMark size="sm" />
            <div>
              <p className="font-serif text-lg text-white">Sri Renuka Dairy</p>
              <p className="text-sm text-white">
                Dairy farm management for the people who care for the animals.
              </p>
            </div>
          </div>
          <Link
            href={primaryHref}
            className="btn btn-primary w-fit"
          >
            {signedIn ? <LayoutDashboard size={16} aria-hidden="true" /> : <ArrowRight size={16} aria-hidden="true" />}
            {primaryLabel}
          </Link>
        </div>
      </footer>
    </div>
  );
}
