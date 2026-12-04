# Marketing website development

The marketing application lives in `website/public/`. It uses Astro to emit static HTML and
component-scoped CSS. Small browser enhancements own navigation, media, clipboard feedback, and
the approved SVG facial animation. The application does not require a client framework runtime.
Public documentation belongs to the separate `website/documentation/` application.

## Local commands

Use Node `26.13.1`, recorded in `website/.node-version`. Run these commands from `website/`:

```sh
pnpm install --frozen-lockfile
pnpm dev --port 4321
pnpm lint
pnpm check
pnpm build
pnpm --filter @valado/public validate:html
pnpm format:check
pnpm --filter @valado/public preview --port 4322
```

`pnpm build` prepares local links for the built previews. Use `pnpm build:production` for
production origins. Website origins are owned by `shared/site.ts`.
See [environment selection](OPERATIONS.md#deployment-contract) before packaging a deployment.
Cloudflare Workers Builds uses `pnpm cloudflare:build:marketing` from the website workspace and
deploys the production Worker on pushes to `main` after initial activation. The build command
does not publish. Follow the [Workers Builds settings](OPERATIONS.md#workers-builds-setup).

The standard build runs ESLint with zero warnings, checks shared modules and Astro, then checks the
Cloudflare video adapter. ESLint enforces the 300-line authored source limit. It generates Worker
types from the production configuration into ignored `worker-configuration.d.ts`. The adapter's
isolated TypeScript project keeps runtime types out of browser code. Local packaging and delivery
checks are described in [website operations](OPERATIONS.md#local-cloudflare-validation).

Astro's development command may detach its server. Use
the CLI's reported `pnpm exec astro dev status`, `pnpm exec astro dev logs`, and
`pnpm exec astro dev stop` operations from the application directory when managing that server. The
preview command serves the built files.

## Components and state

`MarketingPage.astro` composes sections. `content/site.ts` owns chapter identity, media paths and
destination configuration. `shared/installation.ts` owns installation and initialization recipes.
Localized text stays in catalogs.
The page owns video coordination and chapter activity. Hero copy/artwork and capability details
have separate components with scoped styles. Header browser behavior lives in
`features/navigation/headerElement.ts`. Each enhanced element owns its event
listeners, observers, animation frames, and cleanup. Browser clipboard access implements the
clipboard feature's typed capability and returns explicit outcomes.

`Installation.astro` preserves the approved two-column installation section before `GetStarted`.
Go-first language tabs and installation-method tabs are shared with documentation.
`QuickStart.astro` uses the same adapter identities and recipes. A page-scoped adapter-selection
event keeps the two controls aligned without global state, storage or cross-origin communication.
Copy feedback and tab keyboard behavior have small shared browser owners. Icons are local assets
with provenance. Both applications use `shared/components/InstallationTabs.astro`, its
`installationElement.ts` browser enhancement, `shared/installation.ts` and
`shared/browser/clipboard.ts`. Tabs support arrow keys, Home and End. Without JavaScript, both
methods remain readable and the copy controls stay hidden. Commands wrap visually without changing
their copied shell syntax. Do not replace installed-CLI onboarding with source-build instructions.

`AgentSkillSetup.astro` adds optional agent setup after CLI installation. The supplied command
contract lives in `shared/agentSkill.ts`. Both applications render it through
`shared/components/AgentSkillCommand.astro` with localized controls and the existing clipboard
capability. Skill implementation and version alignment belong to their separate work streams.

`NameOrigin.astro` presents the Galician name after `GetStarted` and before the footer. Its typed
`origin` catalog entries own the copy and the headline's lead/emphasis units. `OriginArtwork.astro`
owns the static flag, pole and wall composition. The dictionary destination lives in
`content/site.ts`. Both languages use the same responsive layout, with the illustration above the
copy on narrow screens. The section adds no browser code and remains readable without JavaScript.

`PrivacyPage.astro` renders the notice from `content/privacy/`. Its metadata and language links use
the privacy route identity instead of the homepage. Both applications use `shared/marketing.ts`
for privacy destinations. `ProductNote.astro` keeps the existing product clarification on the
homepage, separate from the footer reused by the notice. Follow the [privacy gate](PRIVACY.md)
before changing or publishing legal content.

Content, navigation links, language choices, and native video controls are present before JS.
Without JS, the mascot uses its original still image. Reduced motion keeps the same complete
character and disables nonessential movement. The facial animation reuses the reference rig's
geometry, clipping paths, and timing equations without changing the original image assets.

Canonical website artwork lives in `website/shared/assets/`. `provenance.json` records the
approved reference revision and SHA-256 hashes of its images, posters, and four videos. Delivery
WebPs preserve the reference's decoded pixels. Repository README artwork is a separate existing
consumer and has not been overwritten during the marketing migration.

## Add a language

No component, route, sitemap, or metadata branch needs to be added:

1. Register the language code, native name, and short control label in
   `website/shared/i18n/locales.ts`.
2. Add `website/public/src/content/locales/<code>.ts`. Export `messages` satisfying
   `MarketingCopy`. Start from the catalog shape, then translate every message and metadata field.
3. Add `website/public/src/content/privacy/locales/<code>.ts`, satisfying `PrivacyCopy`. Review its
   legal meaning and natural language against the notice's verified processing details.

The registry drives Astro i18n configuration, static routes, language choices, and alternate URLs.
English remains unprefixed. Other registered languages use their code as the path prefix. Catalogs
are discovered at build time. A missing catalog fails with its expected path. Missing typed fields
fail the standard build's type check. There is no silent English fallback at another language URL.

Review the translation for technical meaning and natural language separately, then inspect its
rendered desktop/mobile layout and font coverage. Every locale must fit the approved English
composition. Adapt wording while preserving the same intent, conditions, and actor roles. Do not add
language-specific CSS, smaller fonts, or alternate layouts. Use an action for `Get started`, not a
section label. Follow the reviewed terminology in
[copy and localization](COPY_AND_LOCALIZATION.md#translation-language-and-review).

Keep commands, flags, rule IDs, and media filenames literal. Existing footage is English. Each
story has localized controls, an accurate language label, and a localized summary. Do not claim a
new language is reviewed because its catalog shape passes the build.

## SEO and destinations

`layouts/Page.astro` owns the marketing document head. The configured site URL owns production
canonicals. Language alternatives and the sitemap derive from registered routes. Error pages have
`noindex` and no misleading homepage canonical. Development and local-preview output are also
`noindex`. The local review and production workflow is documented in
[operations](OPERATIONS.md#deployment-contract).

`content/site.ts` owns documentation destinations by page identity. These paths correspond to the
documentation application. Verify the deployed destinations, source visibility and installer
availability before public onboarding. The same final-state cURL + Bash and Homebrew recipes serve
local and deployed content. Keep product rollout and verification records outside these guides.

The [mandatory design gate](DESIGN.md#mandatory-change-gate) applies to every public change.
Validate emitted HTML and inspect real browser behavior. Static validators do not prove remote
HTTP status, keyboard usability, natural translations, or real-user Core Web Vitals.
