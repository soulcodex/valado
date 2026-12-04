# Website architecture

This document defines the architecture of the Valado website workspace. Local development and
release boundaries belong in the application development guides and
[website operations](OPERATIONS.md).

## Product contract

The approved public website is the fidelity baseline. Preserve its English copy, continuous
storytelling structure, canonical artwork, four videos, and working interactions. Preserve the
language-independent policy-core and whole-architecture positioning. Document actual adapter
support separately. Valado checks declared policy and reports findings. The developer owns
architectural decisions, the agent changes code, and repository settings own merge enforcement.

Installation is an explicit exception to copy preservation. Both applications present cURL + Bash
and Homebrew using the shared installation contract. Both sites offer Go first and optional
TypeScript support through the same language/method selection and command recipes. Public
onboarding requires anonymous installer and package smoke checks.
Public task guides assume `valado` is installed on `PATH`, rather than building the CLI from source.
Do not add Windows instructions until a Windows installation path is supported.

## Applications and ownership

| Boundary | Responsibility | Allowed dependencies |
| --- | --- | --- |
| `website/public/` | Marketing routes, story sections, application layouts, page composition, and local interactions. | Its own modules, shared exports, Astro, and the framework needed by each island. |
| `website/documentation/` | Public product documentation application: Starlight configuration, routes/content, reading layout, search, and documentation-specific overrides. | Its own modules, shared exports, Astro, and Starlight. |
| `website/shared/assets/` | Original mascot, wordmark, approved facial assets, and media used across consumers. | Asset files and provenance metadata. |
| `website/shared/styles/` | Brand tokens, fonts, minimal reset/base styles, and explicitly shared primitives. | Styles and licensed font assets. |
| `website/shared/components/` | UI primitives and reused mascot/media components with explicit inputs. | Shared content/types/styles and their UI framework. |
| `website/shared/i18n/` | Supported locales, shared UI-message types/catalogs, and locale-aware route contracts. | Pure shared utilities/types. |
| `website/shared/browser/` | Reused browser capability adapters, including clipboard access. | Browser APIs and owned capability/result types. |
| `website/shared/lib/` | Pure behavior genuinely reused by both applications. | Other pure owned modules. No browser, Astro, React, or Cloudflare APIs. |
| `website/docs/` | Internal agent guidance for the marketing and documentation applications. | Repository-relative references. Never published as website content. |

Create shared modules when there is an actual shared responsibility or consumer. Keep
page-specific content, types, styles, and behavior in the owning application or feature.
The application roots compose modules. They do not become containers for all UI and behavior.

The website workspace declares Astro and Node types as development dependencies so `shared/` can
resolve component and integration types with pnpm's isolated dependency layout. Each application
also declares its own framework dependencies. Keep their Astro versions aligned.

Dependencies flow from either application to shared modules. Shared modules never import either
application. The applications do not import each other's internals or generated `dist/` output.
Shared artwork, mascot animation, project destinations, and locale registration have consumers in
both apps. Canonical assets have one source owner. Copying the same bytes into deployment artifacts
is a build concern and does not create a second editable source.

Repository contributor guidance remains under root `docs/dev/`. It is not product documentation
and must not be moved into the public Starlight collection. Select public-facing product
references explicitly. Never ingest the repository's entire `docs/` tree into a website build.
Keep website agent guidance in `website/docs/`, separate from both application content trees.

## Responsibility and integration boundaries

Apply SRP to modules, components, functions, and state ownership. A content catalog describes a
story. A section renders it. An island manages its interaction. An adapter talks to an external
capability. Split a unit when independent reasons to change accumulate, not by arbitrary size.

Use Ports and Adapters where application behavior consumes a real external capability. A copy
interaction can depend on a small clipboard capability, with `navigator.clipboard` confined to
its browser adapter. A scheduler-dependent interaction can receive a clock/scheduling capability
when that is needed to own timing deterministically. Keep any port with its consumer and map
external failures into its typed result. Construct and inject concrete adapters at an application
or island entrypoint.

Use framework-native content loading, routing, i18n, and static serving. Do not wrap every
framework component, invent an interface for each utility, mirror a provider SDK, or create
service/repository layers without an actual consumer. The static website requires no application
backend. Add a service when a real workflow or external integration needs one. It must have a
named owner, typed inputs/outputs, and a defined failure contract.

The intended flow is validated source content/configuration -> typed page data -> static Astro
markup -> optional interactive island. A browser adapter can fulfill an island capability without
passing DOM objects, provider responses, or unvalidated strings into pure behavior.

## Types and configuration

Use strict TypeScript. Model locale, page identity, chapter identity, installation method, and
interaction outcomes as explicit types or closed unions. Make invalid combinations
unrepresentable where the distinction affects behavior. An unverified command must not become a
verified installation instruction through a type assertion.

Use structured inputs and explicit output/result types at shared and integration boundaries.
Parse/validate unknown external data once on entry. Map it to owned values. Avoid `any`, broad
string dictionaries, boolean argument clusters, and loosely related positional primitives.
Use branded or validated value types when confusion or validation is a real risk, without
wrapping every display string or CSS value in a class.

Keep deployment destinations and repository links in owned configuration. Keep reusable brand
values in CSS tokens and meaningful timing/interaction values in their feature's named
configuration. Preserve authored copy, SVG geometry, code examples, and third-party identifiers
as data. The detailed rules are in [code style and guides](CODE_STYLE_AND_GUIDES.md).

## Localization

Ship English (`en`, default), Spanish (`es`) and Galician (`gl`) on both applications.
`shared/i18n/locales.ts` owns the supported languages:

| Concern | Contract |
| --- | --- |
| Routes | English has no language prefix. Other registered languages use their code, such as `/es/` and `/gl/`. Keep stable page identities to relate translations. |
| Marketing | Use Astro's built-in i18n routing and typed content catalogs. |
| Documentation | Use Starlight's root locale with `lang: en` and derive other locales from the shared registry. English Markdown stays at the collection root and translations under their locale directories. |
| Selection | Render ordinary language links, preserve the equivalent page and meaningful fragment, and keep the selected language for cross-site documentation links. |
| Default | Serve English at the root. Do not force browser-language redirects that hide the default or make language choices unstable. |
| Coverage | Every published launch page, metadata field, control, accessibility label, and shared message has reviewed content in every registered locale. Missing translations fail the build rather than silently serving English at another language URL. |
| Media | Preserve the approved English videos. Identify their language and supply reviewed summaries/transcripts in each translated locale. Do not claim their baked-in English text is translated. |

Starlight's configuration key `root` is a framework detail. The application-level locale remains
`en`. Keep localized prose separate from behavior and markup while preserving whole sentences
and meaningful rich-text structure. Commands, paths, flags, schema keys, rule IDs, and code remain
literal. Website engineering guidance is internal English documentation and is not part of the
public translation inventory.

Every translation must pass both a technical-meaning review against the unchanged English source and
a separate review for natural language. Record those passes per translation unit, then inspect the
rendered text for truncation and layout defects. [Copy and localization](COPY_AND_LOCALIZATION.md)
owns terminology and tone.

The English composition is the layout contract for every language. Adapt translated wording to
fit its slots while preserving intent, conditions, and actor roles. Do not introduce locale-specific
CSS, smaller fonts, or alternative layouts. Marketing locale types, routes, language choices, and
metadata derive from one locale registry. Adding a language requires a registry entry and a complete
typed catalog, without component or route branches.

## Rendering and SEO

Pre-render page headings, prose, navigation, documentation, installation instructions, and native
media markup. JavaScript enhances interaction. It must not be necessary to discover the product,
read a guide, follow a link, or access native video playback. Hydrate only the islands that need
browser behavior. Browser globals must not run at module import or static-render initialization.

Generate per-page titles/descriptions, correct `lang`, self-referencing canonical URLs, reciprocal
`hreflang` alternatives for real registered-language counterparts, and an English `x-default`.
Localized pages are canonical to themselves. Include the published routes in sitemaps. Omit
unfinished pages and internal engineering guidance from public routes and search indexes. Return
real 404 responses for unknown paths. Do not use an SPA fallback for the static site.

The documentation schema route mirrors the normative schema bytes without rewriting `$id`.
Editor modelines stay pinned to the CLI release's GitHub raw schema URL. A human-facing docs link,
schema identity, editor retrieval and offline CLI validation are separate responsibilities.

Each hostname owns its base URL, canonical URLs, sitemap, and robots policy. Keep generated
hosting URLs out of production canonicals. Preview indexing controls and access controls are
different concerns: `noindex` is not privacy.

## Deployment and recovery

The published Sites build is a design reference. The final marketing and documentation
applications deploy directly to Cloudflare. Do not use Sites as their production hosting path.

Host the two static builds independently on Workers Static Assets. Use one project-local pinned
stable Wrangler toolchain and an owned `wrangler.jsonc` per application. Run the application's
complete validation/build workflow before Wrangler packaging/deployment. Documentation is
assets-only. Marketing adds a narrow video adapter because Static Assets does not serve byte ranges.
Its `ASSETS` binding supplies the original files for `/videos/*`. Full responses stream through.
Single byte-range requests receive explicit partial responses from a Blob of the short bundled
clip. Keep the adapter in `public/cloudflare/`, separate from Astro content and browser code.
Neither application needs SSR, a database or an Astro server adapter.

Use generated Worker types and an isolated TypeScript project for that adapter. Browser types must
not leak into the Worker environment or Worker globals into Astro components. Worker response
caching is disabled so range requests reach the adapter. The static asset binding retains its
native caching. Check byte ranges and Safari playback in the local Worker runtime before launch,
then repeat against production after the approved publication. Reassess the buffering strategy if
the four short clips grow beyond their current size, under 3.5 MB each.

`shared/site.ts` selects local development, local built preview or production origins at build time.
Both applications consume the same target for canonical URLs and cross-site links. The build
integration in `shared/hosting.ts` emits Cloudflare headers. Local builds add `noindex, nofollow`
and block robots. Production builds must not inherit those indexing restrictions. Build for the same
explicit target used at deployment.

`main` is the source of truth for both websites. Cloudflare Workers Builds connects each production
Worker to that branch and owns automatic builds and deployment. Both build roots are `website/`,
where the pinned Node version, pnpm version and workspace lockfile live. Each Worker invokes its
own build-and-HTML-validation command, then the pinned Wrangler production deploy command.
There is no staging environment or GitHub Actions deployment workflow. Website
deployment is independent of library release tags and version alignment.

Merging to `main` is the release decision. Record the exact commit shown
in each Cloudflare build and its resulting deployment ID. Every push to `main` builds
both Workers without watch-path filters. This includes shared files and documentation inputs
outside `website/`. Review changes in local previews. Staging Workers and remote branch previews
are not part of this workflow. Adding another remote environment requires an explicit decision.

Local validation stays proportionate to the change. Shared changes validate both consumers.
Store credentials in Cloudflare's integration settings, outside source. The exact dashboard
settings and activation sequence are in [operations](OPERATIONS.md#workers-builds-setup).

A packaging dry run proves neither DNS nor remote serving. Use local previews before launch,
then verify HTTP/media behavior and certificates for both production hostnames after
the first approved publication. Keep a documented recovery path and retain the current live site
until the replacement is verified. Releasing a known-good build restores site files/configuration.
Any future external data needs its own recovery contract. CLI changes require their own reviewed
decision and validation.

## Framework references

- [Astro internationalization](https://docs.astro.build/en/guides/internationalization/)
- [Starlight internationalization](https://starlight.astro.build/guides/i18n/)
- [Starlight component overrides](https://starlight.astro.build/guides/overriding-components/)
- [Workers Static Assets](https://developers.cloudflare.com/workers/static-assets/)
- [Wrangler project installation](https://developers.cloudflare.com/workers/wrangler/install-and-update/)
