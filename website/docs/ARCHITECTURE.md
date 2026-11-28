# Website architecture

This document defines the target architecture for the Valado website workspace. It is a design
contract, not a claim that the applications have already been implemented. Local development and
release boundaries belong in the application development guides and
[website operations](OPERATIONS.md).

## Product contract

The approved public website is the fidelity baseline. Preserve its English copy, continuous
storytelling structure, canonical artwork, four videos, and working interactions. Preserve the
language-independent policy-core and whole-architecture positioning. Document actual adapter
support separately. Valado checks declared policy and reports findings. The developer owns
architectural decisions, the agent changes code, and repository settings own merge enforcement.

Installation placeholders are an explicit exception to copy preservation. Remove placeholder
labels and unverified executable instructions together. A planned installer or package is not a
supported installation method until its publication and behavior have been verified.

## Applications and ownership

| Boundary | Responsibility | Allowed dependencies |
| --- | --- | --- |
| `website/public/` | Marketing routes, story sections, application layouts, page composition, and local interactions. | Its own modules, shared exports, Astro, and the framework needed by each island. |
| `website/documentation/` | Public product documentation application: Starlight configuration, routes/content, reading layout, search, and documentation-specific overrides. | Its own modules, shared exports, Astro, and Starlight. |
| `website/shared/assets/` | Original mascot, wordmark, approved facial assets, and media used across consumers. | Asset files and provenance metadata. |
| `website/shared/styles/` | Brand tokens, fonts, minimal reset/base styles, and explicitly shared primitives. | Styles and licensed font assets. |
| `website/shared/components/` | UI primitives and reused mascot/media components with explicit inputs. | Shared content/types/styles and their UI framework. |
| `website/shared/i18n/` | Supported locales, shared UI-message types/catalogs, and locale-aware route contracts. | Pure shared utilities/types. |
| `website/shared/lib/` | Pure behavior genuinely reused by both applications. | Other pure owned modules. No browser, Astro, React, or Cloudflare APIs. |
| `website/docs/` | Internal agent guidance for the marketing and documentation applications. | Repository-relative references. Never published as website content. |

Create shared modules when there is an actual shared responsibility or consumer. Keep
page-specific content, types, styles, and behavior in the owning application or feature.
The application roots compose modules. They do not become containers for all UI and behavior.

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

Ship English (`en`, default) and Spanish (`es`) on both applications:

| Concern | Contract |
| --- | --- |
| Routes | English has no language prefix. Spanish uses `/es/`. Keep stable page identities to relate translations. |
| Marketing | Use Astro's built-in i18n routing and typed content catalogs. |
| Documentation | Use Starlight's root locale with `lang: en` and an `es` locale. English Markdown stays at the collection root and Spanish under `es/`. |
| Selection | Render ordinary language links, preserve the equivalent page and meaningful fragment, and keep the selected language for cross-site documentation links. |
| Default | Serve English at the root. Do not force browser-language redirects that hide the default or make language choices unstable. |
| Coverage | Every published launch page, metadata field, control, accessibility label, and shared message has reviewed EN/ES content. Missing Spanish is a release failure, not silently English content at a Spanish URL. |
| Media | Preserve the approved English videos. Identify their language and supply reviewed Spanish summaries/transcripts. Do not claim their baked-in English text is translated. |

Starlight's configuration key `root` is a framework detail. The application-level locale remains
`en`. Keep localized prose separate from behavior and markup while preserving whole sentences
and meaningful rich-text structure. Commands, paths, flags, schema keys, rule IDs, and code remain
literal. Website engineering guidance is internal English documentation and is not part of the
public translation inventory.

Spanish must pass both a technical-meaning review against the unchanged English source and a
separate natural-language review. Record those passes per translation unit, then inspect the
rendered text for truncation and layout defects. [Design](DESIGN.md) owns terminology and tone.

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

Generate per-page titles/descriptions, correct `lang`, self-referencing canonical URLs,
reciprocal `hreflang` alternatives for real EN/ES counterparts, and an English `x-default`.
Localized pages are canonical to themselves. Include the published routes in sitemaps. Omit
unfinished pages and internal engineering guidance from public routes and search indexes.
Return real 404 responses for unknown paths. Do not use an SPA fallback for the static site.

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
Its `ASSETS` binding streams the original files through Workers Caching for `/videos/*`. Cloudflare
owns range slicing and HTTP cache behavior. Keep the adapter in `public/cloudflare/`, separate from
Astro content and browser code. Neither application needs SSR, a database or an Astro server
adapter.

Use generated Worker types and an isolated TypeScript project for that adapter. Browser types must
not leak into the Worker environment or Worker globals into Astro components. Keep cache entries
scoped to the deployed version and require a remote range/cache check before release.

Marketing-only or public-documentation-only changes validate/deploy their consumer. Shared
changes validate both. Internal guidance edits run documentation checks without deploying a site.
CI path filters include shared dependencies and deployment configuration. Keep production and
non-production targets explicit and prevent preview jobs from writing production destinations.
Store credentials outside source and use the appropriate account-scoped deployment permissions.

A packaging dry run proves neither DNS nor remote serving. Require staged HTTP/media checks,
certificate verification for each exact hostname, and a recovery exercise before cutover.
Retain the current live site until the replacement is verified and approved. Releasing a known
good build restores site files/configuration. Any future external data needs its own recovery
contract. CLI changes require their own reviewed decision and validation.

## Framework references

- [Astro internationalization](https://docs.astro.build/en/guides/internationalization/)
- [Starlight internationalization](https://starlight.astro.build/guides/i18n/)
- [Starlight component overrides](https://starlight.astro.build/guides/overriding-components/)
- [Workers Static Assets](https://developers.cloudflare.com/workers/static-assets/)
- [Wrangler project installation](https://developers.cloudflare.com/workers/wrangler/install-and-update/)
