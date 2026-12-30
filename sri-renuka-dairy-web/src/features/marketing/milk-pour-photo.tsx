"use client";

import Image from "next/image";

import { RENUKA_MILK_BOTTLE } from "@/features/marketing/brand-assets";
import { ScrollReveal } from "@/features/marketing/scroll-reveal";

/** Official Sri Renuka milk pack (your `public/milkbottle.png`). */
export function MilkPourPhoto() {
  return (
    <ScrollReveal className="home-milk-photo w-full max-w-sm md:max-w-md">
      <figure className="home-milk-photo__frame overflow-hidden rounded-2xl bg-gradient-to-b from-[#d4eaf4] to-[#eef6fa] shadow-[0_20px_50px_rgb(0_0_0_/_0.25)]">
        <div className="relative aspect-square w-full p-6 sm:p-8">
          <Image
            src={RENUKA_MILK_BOTTLE}
            alt="Sri Renuka Dairy milk bottle — Farm to Family"
            fill
            sizes="(max-width: 768px) 90vw, 20rem"
            className="object-contain drop-shadow-lg"
            priority
          />
        </div>
        <figcaption className="border-t border-[#00313C]/10 bg-white/60 px-4 py-3 text-left text-sm font-medium text-[#00313C]">
          Sri Renuka Milk — Farm to Family
        </figcaption>
      </figure>
    </ScrollReveal>
  );
}