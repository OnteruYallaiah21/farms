/** Edit defaults here, or override with `NEXT_PUBLIC_*` in `.env.local` (see `.env.example`). */
export const SITE_CONTACT_DEFAULTS = {
  phoneDisplay: "+91 98765 43210",
  phoneTel: "+919876543210",
  whatsappUrl: "https://wa.me/919876543210",
  instagramUrl: "https://www.instagram.com/",
  twitterUrl: "https://twitter.com/",
  facebookUrl: "https://www.facebook.com/",
  youtubeUrl: "https://www.youtube.com/",
  mapsUrl: "https://maps.app.goo.gl/qzYHeyc6U6Lun1QM7",
} as const;

function readEnv(key: string): string {
  return process.env[key]?.trim() ?? "";
}

export type SiteContact = {
  phoneDisplay: string;
  phoneTel: string;
  whatsappUrl: string;
  instagramUrl: string;
  twitterUrl: string;
  facebookUrl: string;
  youtubeUrl: string;
  mapsUrl: string;
};

export function getSiteContact(): SiteContact {
  const d = SITE_CONTACT_DEFAULTS;
  return {
    phoneDisplay: readEnv("NEXT_PUBLIC_CONTACT_PHONE_DISPLAY") || d.phoneDisplay,
    phoneTel: readEnv("NEXT_PUBLIC_CONTACT_PHONE_TEL") || d.phoneTel,
    whatsappUrl: readEnv("NEXT_PUBLIC_WHATSAPP_URL") || d.whatsappUrl,
    instagramUrl: readEnv("NEXT_PUBLIC_INSTAGRAM_URL") || d.instagramUrl,
    twitterUrl: readEnv("NEXT_PUBLIC_TWITTER_URL") || d.twitterUrl,
    facebookUrl: readEnv("NEXT_PUBLIC_FACEBOOK_URL") || d.facebookUrl,
    youtubeUrl: readEnv("NEXT_PUBLIC_YOUTUBE_URL") || d.youtubeUrl,
    mapsUrl: readEnv("NEXT_PUBLIC_MAPS_URL") || d.mapsUrl,
  };
}

export type SocialLink = {
  id: string;
  label: string;
  href: string;
};

export function getSocialLinks(contact: SiteContact): SocialLink[] {
  return [
    { id: "whatsapp", label: "WhatsApp", href: contact.whatsappUrl },
    { id: "instagram", label: "Instagram", href: contact.instagramUrl },
    { id: "facebook", label: "Facebook", href: contact.facebookUrl },
    { id: "youtube", label: "YouTube", href: contact.youtubeUrl },
    { id: "twitter", label: "X / Twitter", href: contact.twitterUrl },
    { id: "maps", label: "Google Maps", href: contact.mapsUrl },
  ].filter((item) => item.href);
}

export function hasPhone(contact: SiteContact): boolean {
  return Boolean(contact.phoneDisplay || contact.phoneTel);
}

export function phoneHref(contact: SiteContact): string {
  if (contact.phoneTel) {
    const digits = contact.phoneTel.replace(/\s/g, "");
    return digits.startsWith("tel:") ? digits : `tel:${digits}`;
  }
  const cleaned = contact.phoneDisplay.replace(/[^\d+]/g, "");
  return cleaned ? `tel:${cleaned}` : "";
}

export function hasConnectContent(contact: SiteContact): boolean {
  return hasPhone(contact) || getSocialLinks(contact).length > 0;
}