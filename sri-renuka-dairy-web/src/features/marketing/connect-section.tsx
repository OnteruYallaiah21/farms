"use client";

import {
  getSiteContact,
  getSocialLinks,
  hasConnectContent,
  hasPhone,
  phoneHref,
} from "@/features/marketing/site-contact";
import { BrandSocialBadge, PhoneBrandBadge, type SocialBrandName } from "@/features/marketing/social-brand-icons";

const footerLinkFocus =
  "rounded-full focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[#7EE8E0]";

/** Connect block — footer only (phone + brand-colour icon links). */
export function ConnectFooterLinks() {
  const contact = getSiteContact();
  const tel = phoneHref(contact);
  const showPhone = hasPhone(contact) && tel;
  const social = getSocialLinks(contact);

  if (!hasConnectContent(contact)) {
    return null;
  }

  return (
    <div className="mt-4 border-t border-white/15 pt-4 sm:mt-3">
      <p className="text-xs font-semibold uppercase tracking-wider text-[#7EE8E0]">Connect us</p>
      {showPhone ? (
        <a
          href={tel}
          className={`mt-2 inline-flex max-w-full items-center gap-2.5 text-sm text-white/95 hover:text-white ${footerLinkFocus}`}
        >
          <PhoneBrandBadge />
          <span className="tabular-nums">{contact.phoneDisplay || contact.phoneTel}</span>
        </a>
      ) : null}
      {social.length > 0 ? (
        <ul className="mt-3 flex flex-wrap gap-2.5" aria-label="Social and maps">
          {social.map((item) => (
            <li key={item.id}>
              <a
                href={item.href}
                className={footerLinkFocus}
                target="_blank"
                rel="noopener noreferrer"
                title={item.label}
                aria-label={item.label}
              >
                <BrandSocialBadge name={item.id as SocialBrandName} />
              </a>
            </li>
          ))}
        </ul>
      ) : null}
    </div>
  );
}