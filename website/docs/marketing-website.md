# Marketing website development

The marketing application lives in `website/public/`. It uses Astro to emit static HTML and
component-scoped CSS. Small browser enhancements own navigation, media, clipboard feedback, and
the approved SVG facial animation. The application does not require a client framework runtime.
Public documentation belongs to the separate `website/documentation/` application.

## Local commands

Use Node `26.13.1`, recorded in `website/.node-version`. From `website/`:

```sh
pnpm dev --port 4321
pnpm --filter @valado/public validate:html
pnpm --filter @valado/public preview --port 4322
```

Install workspace dependencies and run lint, check, build or format checks through
`website/package.json`. [Website operations](operations.md#deployment-contract) owns environment
selection, packaging and deployment, and
[local Cloudflare validation](operations.md#local-cloudflare-validation) covers local packaging and
delivery checks. The standard build applies the shared 300-line source limit and keeps the
Cloudflare video adapter in its isolated project with generated Worker types.

Astro's development command may detach its server. Use the CLI's reported
`pnpm exec astro dev status`, `pnpm exec astro dev logs` and `pnpm exec astro dev stop` operations
from the application directory when managing that server. The preview command serves the built
files.

## Components and state

`marketing-page.astro` composes sections. `content/site.ts` owns chapter identity, media paths and
destination configuration. `shared/installation.ts` owns installation and initialization recipes.
Localized text stays in catalogs.
The page owns video coordination and chapter activity. Hero copy/artwork and capability details
have separate components with scoped styles. Header browser behavior lives in
`features/navigation/header-element.ts`. Each enhanced element owns its event
listeners, observers, animation frames, and cleanup. Browser clipboard access implements the
clipboard feature's typed capability and returns explicit outcomes.

`installation.astro` preserves the approved two-column installation section before `GetStarted`.
Go-first language tabs and installation-method tabs are shared with documentation.
`quick-start.astro` uses the same adapter identities and recipes. A page-scoped adapter-selection
event keeps the two controls aligned without global state, storage or cross-origin communication.
Copy feedback and tab keyboard behavior have small shared browser owners, and icons are local
assets with provenance. Both applications reuse `shared/components/installation-tabs.astro`, its
`installation-element.ts` enhancement, `shared/installation.ts` and `shared/browser/clipboard.ts`.
Component contracts live in [components](components.md), including keyboard navigation and no-JS
labels. Commands wrap visually without changing their copied shell syntax. Do not replace
installed-CLI onboarding with source-build instructions.

`agent-skill-setup.astro` adds optional agent setup after CLI installation. The supplied command
contract lives in `shared/agent-skill.ts`. Both applications render it through
`shared/components/agent-skill-command.astro` with localized controls and the existing clipboard
capability. Skill implementation and version alignment belong to their separate work streams.

`name-origin.astro` presents the Galician name after `GetStarted` and before the footer. Its typed
`origin` catalog entries own the copy and the headline's lead/emphasis units. `origin-artwork.astro`
owns the static flag, pole and wall composition. The dictionary destination lives in
`content/site.ts`. Both languages use the same responsive layout, with the illustration above the
copy on narrow screens. The section adds no browser code and remains readable without JavaScript.

`privacy-page.astro` renders the notice from `content/privacy/`. Its metadata and language links use
the privacy route identity instead of the homepage. Both applications use `shared/marketing.ts`
for privacy destinations. `product-note.astro` keeps the existing product clarification on the
homepage, separate from the footer reused by the notice. Follow the [privacy gate](privacy.md)
before changing or publishing legal content.

Content, navigation links, language choices, and native video controls are present before JS.
Without JS, the mascot uses its original still image. Reduced motion keeps the same complete
character and disables nonessential movement. The facial animation reuses the reference rig's
geometry, clipping paths, and timing equations without changing the original image assets.

Canonical website artwork lives in `website/shared/assets/`. `provenance.json` records the
approved reference revision and SHA-256 hashes of its images, posters and four videos. Delivery
WebPs preserve the reference's decoded pixels.

## Add a language

No component, route, sitemap or metadata branch needs to be added:

1. Register the language code, native name and short control label in
   `website/shared/i18n/locales.ts`.
2. Add `website/public/src/content/locales/<code>.ts` exporting `messages` satisfying
   `MarketingCopy`. Start from the catalog shape, then translate every message and metadata field.
3. Add `website/public/src/content/privacy/locales/<code>.ts` satisfying `PrivacyCopy`. Review its
   legal meaning and natural language against the notice's verified processing details.

The registry drives Astro i18n configuration, static routes, language choices and alternate URLs.
English remains unprefixed, other registered languages use their code as the path prefix, and
catalogs are discovered at build time. A missing catalog fails with its expected path, and missing
typed fields fail the standard build's type check. There is no silent English fallback at another
language URL.

Keep commands, flags, rule IDs and media filenames literal. Follow
[copy and localization](copy-and-localization.md#translation-language-and-review) for terminology,
review and layout parity. Use an action for `Get started`, not a section label, and adapt wording
without language-specific CSS, smaller fonts or alternate layouts. Existing footage is English,
with localized controls, file names and summaries. A passing build does not establish translation
review.

## SEO and destinations

`layouts/page.astro` owns the marketing document head. The configured site URL owns production
canonicals, and language alternatives and the sitemap derive from registered routes. Error pages
and development or local-preview output are `noindex` without a misleading homepage canonical. The
local review and production workflow is documented in
[operations](operations.md#deployment-contract).

`content/site.ts` owns documentation destinations by page identity. Verify deployed destinations,
source visibility and installer availability before public onboarding. Keep product rollout and
verification records outside these guides.

The [mandatory design gate](DESIGN.md#mandatory-change-gate) applies to every public
change. Validate emitted HTML and inspect real browser behavior. Static validators do not prove
remote HTTP status, keyboard usability, natural translations or real-user Core Web Vitals.
