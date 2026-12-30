"use client";

import Link from "next/link";
import { ArrowRight, ClipboardCheck, LayoutDashboard, LogIn, Milk, PawPrint } from "lucide-react";

import { BrandMark } from "@/components/brand-mark";
import { ConnectFooterLinks } from "@/features/marketing/connect-section";
import { HeroRenukaBackdrop } from "@/features/marketing/hero-renuka-visual";
import { MilkPourPhoto } from "@/features/marketing/milk-pour-photo";
import { ProductShowcase } from "@/features/marketing/product-showcase";
import { ScrollReveal } from "@/features/marketing/scroll-reveal";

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

type HomeLandingProps = {
  signedIn: boolean;
  primaryHref: string;
  primaryLabel: string;
};

export function HomeLanding({ signedIn, primaryHref, primaryLabel }: HomeLandingProps) {
  return (
    <div className="home-landing flex min-h-full min-w-0 flex-1 flex-col bg-[#F4F7F8] text-[#63666A]">
      <header className="home-landing__header relative z-50 shrink-0 border-b border-[rgb(136_139_141_/_0.3)] bg-white shadow-sm">
        <div className="home-shell home-shell--header flex w-full items-center justify-between gap-2 py-3 sm:gap-3 sm:py-3.5">
          <Link href="/" className="flex min-w-0 flex-1 items-center gap-2 text-left sm:gap-3 md:flex-none">
            <BrandMark size="sm" />
            <div className="min-w-0 text-left">
              <p className="truncate font-serif text-[0.95rem] leading-tight text-[#00313C] sm:text-lg md:text-xl">
                Sri Renuka Dairy
              </p>
              <p className="mt-0.5 text-[10px] leading-tight tracking-wide text-[#63666A] sm:text-xs">Farm to Family</p>
            </div>
          </Link>
          <Link
            href={primaryHref}
            className="btn btn-secondary max-w-[55%] shrink-0 px-3 text-xs sm:max-w-none sm:px-4 sm:text-sm"
          >
            {signedIn ? <LayoutDashboard size={16} aria-hidden="true" /> : <LogIn size={16} aria-hidden="true" />}
            <span className="truncate">{primaryLabel}</span>
          </Link>
        </div>
      </header>

      <main className="relative z-0 flex min-w-0 w-full flex-1 flex-col">
        <section className="home-hero w-full bg-[#F4F7F8] px-0 pt-4 sm:pt-5 md:pt-6">
          <div className="home-hero__media relative mx-auto h-[clamp(15rem,52svh,34rem)] w-full max-w-[100vw] overflow-hidden sm:h-[clamp(17rem,56svh,38rem)]">
            <HeroRenukaBackdrop />
          </div>
        </section>

        <section className="home-pour-band relative bg-gradient-to-b from-[#00313C] to-[#08404D] py-10 sm:py-14 md:py-16">
          <div className="home-shell grid w-full items-center gap-8 md:grid-cols-2 md:gap-12 lg:gap-16">
            <ScrollReveal className="text-left">
              <p className="text-xs font-medium uppercase tracking-[0.18em] text-[#7EE8E0] sm:text-sm">From bottle to glass</p>
              <h2 className="mt-2 font-serif text-2xl text-white sm:text-3xl md:text-4xl">Real farm freshness</h2>
              <p className="mt-3 text-sm leading-7 text-[#D0E8E6] sm:mt-4 sm:text-base sm:leading-8">
                Every litre we record on the farm is part of the same care that reaches your table — milk, ghee, paneer,
                and the rest of the Sri Renuka line.
              </p>
            </ScrollReveal>
            <ScrollReveal delayMs={120} className="flex justify-start md:justify-end">
              <MilkPourPhoto />
            </ScrollReveal>
          </div>
        </section>

        <section className="py-8 sm:py-12 md:py-16">
          <div className="home-shell w-full">
            <ScrollReveal className="text-left">
              <p className="text-xs font-medium uppercase tracking-[0.18em] text-[#00313C] sm:text-sm">Daily dairy work</p>
              <h2 className="mt-2 font-serif text-2xl text-[#00313C] sm:text-3xl md:text-4xl">
                Keep animals, milk, and approvals in one place
              </h2>
            </ScrollReveal>
            <ul className="mt-6 grid gap-4 sm:mt-8 sm:grid-cols-2 sm:gap-5 lg:grid-cols-3">
              {highlights.map((item, index) => {
                const Icon = item.icon;
                return (
                  <ScrollReveal key={item.title} as="li" delayMs={index * 90}>
                    <article className="surface-card h-full rounded-[1.25rem] p-5 sm:rounded-[1.6rem] sm:p-6">
                      <span className="inline-flex h-11 w-11 items-center justify-center rounded-2xl bg-[#00B2A9] text-white sm:h-12 sm:w-12">
                        <Icon aria-hidden="true" className="h-5 w-5" />
                      </span>
                      <h3 className="mt-4 font-serif text-xl text-[#00313C] sm:mt-5 sm:text-2xl">{item.title}</h3>
                      <p className="mt-2 text-sm leading-7 text-[#63666A] sm:mt-3">{item.text}</p>
                    </article>
                  </ScrollReveal>
                );
              })}
            </ul>
          </div>
        </section>

        <ProductShowcase />
      </main>

      <footer className="bg-[#00313C] py-6 text-white sm:py-8">
        <div className="home-shell flex w-full flex-col gap-6 lg:flex-row lg:items-start lg:justify-between">
          <div className="flex min-w-0 items-start gap-3 text-left">
            <BrandMark size="sm" />
            <div className="min-w-0">
              <p className="font-serif text-base text-white sm:text-lg">Sri Renuka Dairy</p>
              <p className="text-xs text-white/90 sm:text-sm">Farm to Family — dairy products and calm farm operations.</p>
              <ConnectFooterLinks />
            </div>
          </div>
          <Link href={primaryHref} className="btn btn-primary w-full shrink-0 lg:w-fit">
            {signedIn ? <LayoutDashboard size={16} aria-hidden="true" /> : <ArrowRight size={16} aria-hidden="true" />}
            {primaryLabel}
          </Link>
        </div>
      </footer>
    </div>
  );
}