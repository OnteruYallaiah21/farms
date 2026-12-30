"use client";

import Image from "next/image";

import { moreProductsComing, renukaCatalog } from "@/features/marketing/products";
import { ScrollReveal } from "@/features/marketing/scroll-reveal";

export function ProductShowcase() {
  return (
    <section className="home-products py-10 sm:py-14 md:py-20" aria-labelledby="products-heading">
      <div className="home-shell w-full">
        <ScrollReveal className="text-left">
          <p className="text-xs font-medium uppercase tracking-[0.18em] text-[#00B2A9] sm:text-sm">Our products</p>
          <h2 id="products-heading" className="mt-2 font-serif text-2xl text-[#00313C] sm:text-3xl md:text-4xl">
            Sri Renuka — Farm to Family
          </h2>
          <p className="mt-3 max-w-2xl text-sm leading-7 text-[#63666A] sm:text-base">
            Official Sri Renuka pack art — Farm to Family. More products will appear here as you add photos.
          </p>
        </ScrollReveal>

        <ul className="mt-6 grid grid-cols-1 gap-4 min-[480px]:grid-cols-2 sm:mt-10 lg:grid-cols-3">
          {renukaCatalog.map((product, index) => (
            <ScrollReveal key={product.id} as="li" delayMs={index * 70} className="group">
              <article className="surface-card flex h-full flex-col overflow-hidden rounded-[1.6rem] transition-shadow duration-300 group-hover:shadow-lg">
                <div
                  className="relative aspect-[4/3] w-full overflow-hidden"
                  style={{ background: product.imageBg ?? "#E8ECEE" }}
                >
                  <Image
                    src={product.imageSrc}
                    alt={product.imageAlt}
                    fill
                    sizes="(max-width: 640px) 100vw, (max-width: 1024px) 50vw, 33vw"
                    className="object-contain p-4 sm:p-6 transition-transform duration-700 group-hover:scale-[1.02]"
                  />
                  <span
                    className="absolute bottom-3 left-3 rounded-full px-3 py-1 text-[10px] font-semibold uppercase tracking-wider text-white shadow-sm"
                    style={{ backgroundColor: `${product.accent}dd` }}
                  >
                    Sri Renuka
                  </span>
                </div>
                <div className="flex flex-1 flex-col px-6 pb-6 pt-4">
                  <h3 className="font-serif text-xl text-[#00313C]">{product.name}</h3>
                  <p className="mt-2 flex-1 text-sm leading-6 text-[#63666A]">{product.tagline}</p>
                </div>
              </article>
            </ScrollReveal>
          ))}
        </ul>

        <ScrollReveal delayMs={120} className="mt-8 text-left">
          <p className="text-sm font-medium text-[#00313C]">Also from our dairy line</p>
          <ul className="mt-2 flex flex-wrap gap-2">
            {moreProductsComing.map((name) => (
              <li
                key={name}
                className="rounded-full bg-[#E6F9F7] px-3 py-1.5 text-xs font-medium text-[#004D47]"
              >
                {name}
              </li>
            ))}
          </ul>
        </ScrollReveal>
      </div>
    </section>
  );
}