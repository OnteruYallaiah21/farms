import {
  RENUKA_COLD_PRESSED_OIL,
  RENUKA_CURD,
  RENUKA_GHEE,
  RENUKA_MILK_BOTTLE,
  RENUKA_PANEER,
} from "@/features/marketing/brand-assets";

export type CatalogProduct = {
  id: string;
  name: string;
  tagline: string;
  imageSrc: string;
  imageAlt: string;
  imageFit?: "cover" | "contain";
  imageBg?: string;
  accent: string;
};

/** Official pack art only — add entries when new files land in `/public`. */
export const renukaCatalog: CatalogProduct[] = [
  {
    id: "milk",
    name: "Sri Renuka Milk",
    tagline: "Farm to Family — chilled daily from our herd.",
    imageSrc: RENUKA_MILK_BOTTLE,
    imageAlt: "Sri Renuka Dairy milk bottle — Farm to Family",
    imageFit: "contain",
    imageBg: "linear-gradient(160deg, #d4eaf4 0%, #eef6fa 45%, #ffffff 100%)",
    accent: "#00A3E0",
  },
  {
    id: "ghee",
    name: "Sri Renuka Cow Ghee",
    tagline: "Slow-clarified golden ghee — Farm to Family.",
    imageSrc: RENUKA_GHEE,
    imageAlt: "Sri Renuka Dairy cow ghee jar — Farm to Family",
    imageFit: "contain",
    imageBg: "linear-gradient(160deg, #f8f3e8 0%, #faf8f4 50%, #ffffff 100%)",
    accent: "#E8A317",
  },
  {
    id: "curd",
    name: "Sri Renuka Curd",
    tagline: "Thick set curd in traditional matki — Farm to Family.",
    imageSrc: RENUKA_CURD,
    imageAlt: "Sri Renuka Dairy curd — Farm to Family",
    imageFit: "contain",
    imageBg: "linear-gradient(160deg, #fceee6 0%, #faf6f3 50%, #ffffff 100%)",
    accent: "#00B2A9",
  },
  {
    id: "paneer",
    name: "Sri Renuka Paneer",
    tagline: "Soft fresh paneer cubes — Farm to Family.",
    imageSrc: RENUKA_PANEER,
    imageAlt: "Sri Renuka Dairy paneer — Farm to Family",
    imageFit: "contain",
    imageBg: "linear-gradient(160deg, #f0f7fa 0%, #fafcfd 50%, #ffffff 100%)",
    accent: "#00B2A9",
  },
  {
    id: "oil",
    name: "Sri Renuka Cold Pressed Oil",
    tagline: "Natural cold pressed oil — Farm to Family.",
    imageSrc: RENUKA_COLD_PRESSED_OIL,
    imageAlt: "Sri Renuka Dairy cold pressed oil — Farm to Family",
    imageFit: "contain",
    imageBg: "linear-gradient(160deg, #f4f8e8 0%, #fafbf5 50%, #ffffff 100%)",
    accent: "#7CB342",
  },
];

export const moreProductsComing = ["Buffalo ghee"] as const;