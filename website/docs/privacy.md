# Website privacy notice

The marketing application owns one notice per supported language at the locale-aware privacy path.
English uses `/privacy/` and translations use their registered prefix. The notice covers both
website hostnames. Both footers link to it through `shared/marketing.ts`, using the current
deployment origin and selected language.

Keep the landing-page addition to the privacy link beside the copyright. The reading page uses
the existing wordmark, header, colors, fonts and footer. Product positioning stays on the homepage
through `product-note.astro`. Do not add consent checkboxes, banners or analytics during copy work.

## Content ownership

`public/src/content/privacy/` owns the typed notice catalogs, stable section identities, reference
destinations and revision date. Each registered language requires its own complete catalog under
`privacy/locales/`. Shared routing and the marketing document head preserve the privacy page when
switching languages and emit its own canonical, language alternatives and localized metadata.

The notice is EU-oriented. It describes the actual technical processing, purposes and legal basis,
provider and transfers, retention, relevant rights, and the controller's identity and contact.
Non-commercial operation does not by itself establish a GDPR exemption. Keep the notice separate
from product terms or an assertion that all legal obligations have been satisfied.

## Verification before publication

The responsible operator must confirm the legal identity and public contact. The hosting owner must
confirm the deployed logging/tracing and security features, retention periods, cookies or similar
storage, and applicable international-transfer arrangements. Source configuration and provider
documentation do not prove those account settings. Do not invent a legal identity, email address,
retention period, cookie inventory, EU-only processing guarantee or consent exemption.

Do not merge unresolved facts or placeholder legal copy into an automatically deployed branch.
The revision date records a real content revision rather than the build date. The contact mailbox
must receive mail before publication. A forwarding alias requires a verified destination address
and enabled rule, with public MX records resolving to the routing service.

Workers diagnostics can include URLs, browser information, approximate location and request IDs.
They are not inherently anonymous. Keep their documented retention separate from Cloudflare
network/security processing and from privacy correspondence. Recheck the notice if the plan,
retention, logging fields, export destinations, security features or email handling changes.

The protected launch uses one Cloudflare Access application for both website hostnames. Account
registration in the website code and the separate Access sign-in are different responsibilities.
The notice describes the sign-in email, authentication decisions and essential session cookies
while Access is enabled. The configured Zero Trust Free plan retains Access logs for 24 hours.
Keep that period separate from Worker logs and traces. Review these conditional statements when
changing the Access configuration or opening the websites to anonymous visitors.

For every public update, review meaning and natural language in every registered locale, factual
claims, source links, desktop/mobile layout, keyboard navigation and emitted metadata. Check the
privacy links on both websites and preserve useful content without JavaScript. The regular website
build, formatting and HTML checks apply. A source review is not a legal opinion or a deployed-cookie
audit.

## Primary references

- [EDPB transparency guidance](https://www.edpb.europa.eu/system/files/documents/2023-09/wp260rev01_en.pdf)
- [AEPD privacy-policy guidance](https://www.aepd.es/guias/decalogo-politicas-de-privacidad-adaptacion-rgpd.pdf)
- [AEPD cookie guidance](https://www.aepd.es/guias/guia-cookies.pdf)
- [Cloudflare privacy policy](https://www.cloudflare.com/privacypolicy/)
- [Cloudflare processing terms](https://www.cloudflare.com/cloudflare-customer-dpa/)
- [Cloudflare cookie documentation](https://developers.cloudflare.com/fundamentals/reference/policies-compliances/cloudflare-cookies/)
- [Cloudflare Access cookies](https://developers.cloudflare.com/cloudflare-one/access-controls/applications/http-apps/authorization-cookie/)
- [Zero Trust log retention](https://developers.cloudflare.com/cloudflare-one/insights/logs/)
