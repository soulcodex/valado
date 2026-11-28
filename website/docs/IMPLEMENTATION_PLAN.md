# Website implementation plan

Status: guidance committed as `287ee88`. The Astro marketing application is implemented locally and
ready for visual review. English and Spanish routes, static content, native browser enhancements,
and generated metadata are present. Builds, type checks, and emitted-HTML validation have passed.
The documentation application is deferred until the marketing website is reviewed. Cloudflare
configuration and production cutover have not started. Sites remains the published design reference
and is not the final production hosting path.

The current slice is the marketing application plus its shared foundations. Keep public
documentation content and `docs/ui/` retirement for the later documentation slice. Documentation
CTA paths are proposed destinations until that application exists and is verified. Do not publish
the marketing candidate while its external destinations or production prerequisites are unresolved.

This is an ephemeral execution document. Delete it when the repository implementation is
complete, repair every reference to it, and retain steady-state architecture, style, design, and
operating guidance. Publishing the Sites reference does not complete this plan.

## Outcome and scope

Build an Astro marketing application and an Astro + Starlight documentation application in one
root-level `website/` workspace. Both produce static HTML, share the approved Valado identity,
and launch in English and Spanish. English is the default. Deploy each application independently
to Cloudflare Workers Static Assets using project-local, pinned stable Wrangler. Do not use
Sites, Cloudflare Pages, or an SSR backend as the final production deployment target.

The approved site is the visual, interaction, story, and English-copy baseline. This is a
framework and content-structure migration, not another redesign. Preserve the four existing
45-second videos. Preserve the language-independent policy core, developer-defined rules, and
whole-architecture positioning. Document actual adapter support separately. Do not present the
product as only a Go library or imply that unimplemented adapters already exist.

Preserve English verbatim except for authorized installation-placeholder removal, necessary
locale controls, and corrected destinations. Other English rewrites require a separate decision.
Valado reports findings. The developer owns architectural decisions, the agent changes code,
and repository protection/required-check settings determine merge enforcement.

This plan does not implement installers, a Homebrew tap, new adapters, a backend, or new videos.
It does not change CLI commands, policy semantics, or repository contributor guidance. The
foundation contracts are in [architecture](ARCHITECTURE.md),
[code style and guides](CODE_STYLE_AND_GUIDES.md), and [design](DESIGN.md).

## Approved baseline and current evidence

Checked on 2026-11-28:

| Item | Recorded state |
| --- | --- |
| Published design reference | <https://valado-architectural-boundaries.adaptablering6.chatgpt.site> |
| Sites history | Saved Version 5 replaced live Version 4. Available tools cannot delete or renumber saved history. The requested replacement did not change its stored number. |
| Exact reference revision | `1a2fe16ba572d9e52c68f13d750d3188eefd0c4a` |
| Reference source | `/Users/soulcodex/Documents/Codex/2026-11-26/referenced-chatgpt-conversation-this-is-an/work/valado-website-v5/.sites-checkout` |
| Reference implementation | React/TypeScript + Vite. Source material for migration, not the target application structure. |
| Reference publication | Sites deployment `appgdep_6b0af20ae47c8191ab00cf00ed71f174` succeeded on 2026-11-28. This does not verify Cloudflare account access, DNS, or future Astro builds. |
| Repository worktree | `/Users/soulcodex/Code/Personal/.worktrees/valado/website-foundations`, branch `docs/website-foundations`. Foundation guidance committed as `287ee88`. Marketing implementation follows that commit. |
| Existing content | `docs/ui/INDEX.md` is a repository index, not an implemented website. Root `docs/dev/` is internal CLI contributor guidance. |

The reference build and TypeScript checks passed. Its normalized rendered English text matched
the former Version 4 at 5,318 characters. Canonical PNGs, the facial rig, and all four videos
remained byte-identical. Lossless WebP delivery images decoded to identical RGBA pixels and
reduced the three image payloads from 4,411,032 to 2,226,320 bytes. Keep original assets as
canonical sources. Delivery derivatives do not authorize changing the artwork.

Reference QA found no horizontal overflow or sticker collisions at 320, 375, 390, 430, 768,
1024, 1280, and 1440 CSS px. Keyboard menu entry, Escape/focus restoration, chapter focus,
installation tabs/copy, quick-start copy, four video starts, replay, and playback coordination
were checked. Preserve these improvements. Keep the complete CI-notice frame, readable closing
copy, and 152 px desktop/132 px mobile header wordmark widths.

These are reference checks, not migration acceptance. Browser QA used Chromium. Native 200%
zoom and reduced-motion preference emulation were not exercised. A 640 px reflow check and
retained fallback code are not substitutes. The Sites reference has no Spanish pages.
Playback checks do not establish that every command shown in a video was executed live.

The local Astro candidate has EN/ES desktop and mobile previews. Its latest checks cover all eight
widths above with no horizontal overflow, sticker collisions, or mascot-face occlusion. Spanish
headings match the English line counts at 390 px and 1440 px. Both languages use the same styles.
Spanish wording was reviewed for meaning and natural language, then shortened to fit those slots.
Adding a temporary third locale required only registry and catalog inputs in an isolated build.
The fixture reused English text for routing validation and is not a shipped French translation.

Local evidence also covers generated metadata, fragment links, real preview-server 404 status,
keyboard navigation, quick-start copy, four video starts, replay, playback coordination, and
useful content/native media with application scripts blocked. Native 200% zoom, preference-level
reduced-motion emulation, repeatable performance lab reports, Cloudflare packaging/deployment,
and remote destination checks remain outstanding. Do not treat this local review as launch approval.

Reference deliverables are retained under:

```text
/Users/soulcodex/Documents/Codex/2026-11-26/referenced-chatgpt-conversation-this-is-an/outputs/
```

Use `valado-website-v5-source.zip`, `valado-website-v5-site.tar.gz`,
`valado-website-v5-desktop.png`, `valado-website-v5-mobile.png`, and
`valado-website-v5-qa.json`. Recheck this revision against the approved reference before
implementation. Capture a complete copy/asset inventory, including accessibility and metadata.

## Installation and destination clarification

The repository was private and had no published release at the last check. The reference's
shell installer and Homebrew tap are unverified placeholders. The user explicitly authorized
publishing this exact Sites build with its existing placeholder notice. This design-reference
exception does not verify those commands or authorize them for the final production websites.

For the Astro/Starlight release:

- Recheck release/install availability. Include a method only after its public source, literal
  command, supported environment, and smoke-check result have been verified.
- Remove unverified commands, dependent availability claims, copy buttons, preview labels, and
  placeholder notices together. Removing only the notice would misrepresent availability.
- Preserve the installation component's design for verified methods. If none are ready, omit the
  unsupported installation block and repair its navigation/anchors. Do not add filler, fake
  URLs, release dates, or a new installer as part of this migration.
- The README's checkout-local Go instructions do not establish a public shell installer or
  Homebrew package. Verify source access before offering them to public visitors.
- Route each capability CTA to its matching documentation page. The reference's documentation
  destination, `https://valado.soulcodex.link`, is provisional. Verify GitHub links and anonymous
  access before production review.

Keep executable syntax and schema identifiers literal in both languages. Changed examples must
come from the actual CLI contract or an exercised repository example.

## Deployment tooling decision

The earlier registry check resolved `cf@latest` to `1.0.0-rc.6` on 2026-11-28. Cloudflare's
[CLI documentation](https://developers.cloudflare.com/cf/) identified 1.0 as a release candidate
with stable project/deployment command surfaces. Its
[release announcement](https://developers.cloudflare.com/changelog/post/2026-11-17-release-candidate/)
asked users to try the candidate before 1.0. This dated evidence did not establish general
availability or prove this site's deployment/recovery. It did not establish that `cf` was
incapable of production deployment.

Use the user's authorized fallback: stable Wrangler, installed locally and pinned in the workspace
lockfile. Keep Workers Static Assets as the hosting product. Each application owns
`wrangler.jsonc`. Do not also introduce `cloudflare.config.ts`. Build with Astro first, then
deploy those static files with Wrangler. Cloudflare documents the
[static-assets path](https://developers.cloudflare.com/workers/static-assets/get-started/) and
[project-local Wrangler](https://developers.cloudflare.com/workers/wrangler/install-and-update/).

Recheck compatible stable framework, Node, and Wrangler versions when scaffolding and record
exact pins. Do not install `latest` in CI or switch automatically when `cf` changes. A future
toolchain switch needs current official release/support evidence and a staged deploy/recovery
exercise. The Sites workflow is not the final production pipeline.

## Intended workspace and ownership

| Location | Owner |
| --- | --- |
| `website/public/` | Marketing Astro application: localized routes, story sections, layouts, content, and interactive islands. |
| `website/documentation/` | Public Starlight application, with product content under `src/content/docs/`. |
| `website/docs/` | Internal agent guidance for both applications and this temporary plan. Never public product content. |
| `website/shared/` | Canonical assets, tokens, reused UI, localization contracts, and genuinely shared pure logic. |
| `website/AGENTS.md` | Table-based website context router, reached through the root router. |

Root `docs/dev/` remains internal CLI contributor guidance. Neither internal guidance tree is a
public content source, search input, sitemap input, or EN/ES translation inventory.

Use one npm workspace and lockfile under `website/`, continuing the reference's package-manager
choice. Each application owns its package and Astro/Wrangler configuration. Configure `static/`
as each application's static-file directory so the marketing application's name `public/` is not
confused with Astro's default asset-directory convention. Do not track built `dist/` output.

Move canonical website artwork to one shared source owner and update README/repository consumers
if paths change. Preserve original bytes and attribution. Generated copies in deployment
artifacts are allowed. A second independently editable source is not.

Apply the foundation contracts concretely:

| Responsibility | Implementation boundary |
| --- | --- |
| Static story and copy | Astro sections/layouts with typed, complete localized content. Useful HTML without JS. |
| Menu, mascot, videos, tabs/copy, chapter activity | Small owned islands or native enhancements. Preserve focus, lifecycle cleanup, and playback coordination. Do not hydrate the entire page solely to reuse `App.tsx`. |
| Real browser capabilities | Consumer-owned typed ports/results and browser adapters at island composition. No speculative service layer. |
| Locale/page/chapter identity, links, installation availability | Explicit types and owned configuration. Avoid repeated magic strings and ambiguous primitive arguments. |
| Styles | Mobile-first scoped Astro styles/CSS Modules, shared brand tokens, and documented Starlight overrides. Do not migrate the prototype's monolithic stylesheet unchanged. |

Dependencies flow from either application to shared modules. Neither application imports the
other's internals. Extract shared components for real consumers. Use framework-native content
loading, routing, i18n, and static serving.

## Public documentation and route inventory

Publish a focused journey: introduction -> available installation -> first declared boundary ->
findings/repair -> policy-change review -> workflow integration -> reference. Separate task
guides and concepts from exhaustive command/schema reference.

| Source | Migration treatment |
| --- | --- |
| `docs/cli-reference.md`, `docs/policy-reference.md` | Curate as public reference pages. Move to one canonical Starlight content owner and update repository consumers/relative links. Do not retain parallel editable copies. |
| `schemas/valado.schema.json` | Keep the normative schema at its existing owner. Link or emit an exact build copy with provenance. Do not hand-maintain another schema. |
| `examples/go/` | Keep the runnable example at its existing owner. Reference/embed selected material and verify links/commands against that revision. |
| README/product summaries and new guides | Preserve existing marketing English. Write necessary public documentation from verified contracts. State actual adapter scope. |
| `docs/dev/`, root/website `AGENTS.md`, `website/docs/` | Remain internal. Never glob into the public collection. |
| `docs/ui/INDEX.md` | Retire after replacing its public navigation role and updating README plus every incoming internal link. |

Before moving content, record each launch page's identity, source owner, EN/ES routes, incoming
links, target product revision, and translation status. Keep one editable source per topic.
Adapt repository-relative schema/example links for hosted pages, including when GitHub is private.
Retain command/flag spellings. Do not invent CLI validation or label simulations as live runs.

Proposed production addresses require hostname/account verification and the user's domain
decision before configuration:

| Application | English default | Spanish |
| --- | --- | --- |
| Marketing | `https://valado.soulcodex.link/` | `https://valado.soulcodex.link/es/` |
| Documentation | `https://docs.valado.soulcodex.link/` | `https://docs.valado.soulcodex.link/es/` |

Each hostname owns its canonical base URL, sitemap, robots policy, and real 404 behavior. Keep
generated hosting URLs out of production canonicals. English is unprefixed. Spanish uses `/es/`.
Language selection preserves the equivalent page and meaningful fragment, including cross-site
links. Missing Spanish must not silently render English at a Spanish URL. Do not force browser
language redirects. Choose stable documentation slugs before wiring capability CTAs.

## SEO, semantic HTML, and copy workstream

Treat discoverability and content quality as implementation work from the first representative page,
not a final metadata patch. The durable requirements and per-change gate live in
[DESIGN.md](DESIGN.md#mandatory-change-gate), including
[HTML hierarchy](DESIGN.md#semantic-html-and-hierarchy),
[copy review](DESIGN.md#copy-meaning-and-editorial-review), and
[SEO standards](DESIGN.md#seo-and-discovery-standards). They remain mandatory after this plan is
deleted. The goal is accurate discovery and a clear path from the architectural problem to adoption.
No ranking, traffic, or rich-result outcome is promised.

| Work | Implementation and evidence | Stage |
| --- | --- | --- |
| Page purpose and information architecture | Extend the route inventory with reader question, marketing/guide/reference purpose, topic, parent/breadcrumb, incoming links, metadata owner, and EN/ES counterpart. Identify gaps, duplicate intent, and orphaned pages without adding thin keyword pages. | Inventory, before content migration. |
| Metadata ownership | Define typed page metadata with an owning Astro layout or Starlight frontmatter/configuration. Emit one title/description/canonical set, correct document language, localized social previews, and stable production URLs. Prefer native framework output. Inspect for duplication after overrides. | Representative pages, then every route. |
| HTML semantics | Inspect emitted page/heading outlines: one primary h1 by project convention, meaningful h2/h3 nesting, landmarks, logical DOM order, native links/buttons, unique IDs, lists, code, table headers, media labels, and form/control associations where used. Validate HTML and manually inspect keyboard/accessibility behavior. | Representative templates, then all affected components/pages. |
| Copy double-check | Record technical sources/revisions. Review meaning, actor roles, conditions, adapter scope, command integrity, and enforcement claims. Separately review grammar, terminology, heading/CTA intent, and natural wording in EN/ES. Include metadata and accessible text. Preserve approved English. Escalate proposed rewrites. | Each content unit, then rendered desktop/mobile review. |
| Crawlability and localization | Verify useful HTML and crawlable links without JS. Check HTTPS, hostnames, trailing slashes, self-canonicals, reciprocal language links, robots rules, and generated sitemaps. Verify real statuses and direct redirects for moved public URLs. Never publish internal guidance. | Static output checks, repeated on staging. |
| Structured data and previews | Evaluate suitable JSON-LD for actual page/entity facts and breadcrumbs. Validate any emitted markup and search-feature requirements. Do not invent required facts or add unsupported schema solely for a score. Check social images/URLs without altering canonical artwork. | Representative pages and metadata review. |
| Media and performance | Verify responsive delivery dimensions, image fidelity/alt text, principal-image priority, deferred video loading, font behavior, minimal hydration, stable layout, and readable non-video explanations. Establish measured asset/JS budgets and repeatable mobile/desktop lab baselines. | Representative pages, full migration, and relevant changes. |
| Automated and manual release checks | Select maintained HTML, accessibility, link, and performance validators. Pin them and document owning package/CI commands. Check every emitted route's metadata/link/locale/indexing contract. Manually inspect representative templates in EN/ES. Keep findings with source, scope, severity, resolution, and actual evidence. | Scaffold validation setup, then candidate review. |
| Remote readiness | Check actual HTTP responses, sitemap/robots delivery, canonical hostnames, redirects, unknown routes, assets/certificates, and environment indexing policy. Ensure staging exclusions do not reach production. Review concrete full-page desktop/mobile EN/ES results before cutover. | Cloudflare staging and approved production verification. |
| Post-launch discovery | With authorized access, inspect Search Console URLs/sitemaps and indexing exclusions, then assess field performance when enough data exists. Record unavailable data honestly. Keep follow-up ownership in steady-state operating guidance. | After final deployment. Not a fabricated pre-launch pass. |

Use the current primary references listed in [DESIGN.md](DESIGN.md#standards-references).
Performance targets are LCP <= 2.5 s, INP <= 200 ms, and CLS <= 0.1 at the 75th percentile for
mobile and desktop separately when field data exists. Before launch, use recorded lab settings
and exercised interactions to catch regressions. Do not claim field INP or Core Web Vitals
success from a Lighthouse score. Set implementation budgets from measured representative pages
and document any accepted tradeoff. No arbitrary keyword density, character quota, or aggregate
SEO score overrides correctness, usability, or the approved design.

## Decisions and prerequisites before release

Resolve these at the named stage. Do not guess or ask the user to repeat settled requirements:

| Item | Resolution needed | When/owner |
| --- | --- | --- |
| Production hostnames | Confirm proposed names and inspect existing records without overwriting unrelated services. | User confirms names. Implementer verifies before Cloudflare provisioning. |
| Installer/repository availability | Establish which public artifacts and anonymous links exist. Omit unsupported methods. The Sites notice does not settle this. | Product/release availability. Verify before final installation content. |
| Public content inventory | Record launch coverage, canonical owners, and affected consumers. Keep contributor guidance internal. | Implementer before content moves. Ask only about substantive scope gaps. |
| Spanish and media accessibility | Use the glossary, review every unit twice, and supply reviewed Spanish summaries/transcripts for unchanged English videos. | Implementer records semantic, language, and rendered reviews before handoff. |
| Toolchain pins and asset limits | Select compatible stable versions and check output against current provider file/count limits. | Implementer verifies official sources at scaffold/package time. |
| Account and preview audience | Verify account/zone access and separate staging targets. `noindex` does not make a preview private. | Implementer verifies access. User chooses audience before staging. |
| Sites-reference indexing and old URLs | Decide whether the published design reference remains indexable after cutover and map any actual moved public URLs. Production canonicals must point to the final domains. Do not change Sites indexing or remove it as a side effect. | User decides reference role. Implementer inventories controlled URLs before cutover. |
| Cutover and recovery | Verify both sites, certificates, cross-site links, retained build, and recovery procedure. | Implementer demonstrates staging. User reviews desktop/mobile EN/ES before production publication. |

## Ordered implementation

1. **Freeze reference and inventory.** Recheck the approved revision. Extract English copy,
   including metadata/accessibility messages. Hash media and decoded delivery images. Capture
   representative desktop/mobile scenes. Preserve chapter order: premise -> rule, violation and
   repair -> code repair versus rule relaxation -> instructions/hooks/required CI. Inventory
   documentation consumers and installation exceptions. Stop for a decision on material
   divergence between the approved reference and available source.
   Include page purpose, metadata/heading outlines, link discovery, indexing intent, and copy
   claim sources in the SEO/content inventory.
2. **Prove the workspace.** Pin tooling and add owned packages/configurations, shared assets and
   tokens, and one representative hero, guide, and reference page. Prove static HTML, Starlight
   theming, EN/ES routes, component consumers, and dependency direction before full migration.
   Document build/typecheck and content-validation commands in package scripts. Do not claim
   they already exist.
   Add native metadata/sitemap ownership and semantic HTML validation to these representative
   pages. Establish accessibility and repeatable performance baselines before scaling.
3. **Migrate marketing.** Preserve English, orbit, tilted stickers, eyes/mouth, typography,
   spacing, buttons, four videos, and footer grouping. Preserve focus and media behavior.
   Keep text/native video markup accessible without JS and make browser initialization safe
   for static rendering. Honor reduced motion before animation starts. Pause offscreen work.
   Render a useful copyright year in HTML and retain calendar-year updates without SSR.
4. **Curate public documentation.** Move only selected public references, create task guides
   from verified CLI/schema/example behavior, update consumers, and retire `docs/ui/`. Keep
   internal guidance separate. Configure native Starlight navigation/search and narrow brand
   overrides. Ordinary navigation/content remains available if search JS is absent.
5. **Complete localization and destinations.** Keep the English composition fixed for all locales.
   Adapt translated wording without losing intent or technical conditions. Do not add per-language
   CSS, typography, or layout variants. Keep English stable and add complete typed EN/ES
   catalogs and documentation through built-in Astro/Starlight i18n. Review meaning and natural
   Spanish separately against recorded source revisions, then inspect rendered pages. Include
   controls, metadata, accessible names, feedback, and video summaries/transcripts. Wire
   locale-preserving CTAs and verified installation methods. Omit unsupported availability.
   Complete the factual/semantic and editorial passes for both languages, including metadata,
   headings, notices, accessible names, and destination-specific CTA intent.
6. **Validate the candidate.** Build/typecheck both applications. Check locale/key/route coverage,
   links, commands, provenance, and dependency boundaries. Compare English with the approved
   exceptions. Verify emitted HTML without JS, language attributes, self-canonicals, reciprocal
   alternate-language links, sitemaps, and real 404 responses. Review full EN/ES pages at required
   widths, native text zoom, keyboard navigation, and reduced motion. Run pinned Wrangler's
   packaging dry run.
   Complete the SEO workstream's HTML, structured-data, social-preview, link/indexing, and
   performance checks. Retain reports and manually reviewed outlines rather than only scores.
7. **Stage on Cloudflare and review.** Configure independent jobs with app/shared path ownership.
   Guidance-only changes do not deploy either site. Separate production targets/credentials
   from staging. Deploy both builds to the chosen non-production targets. Check actual HTTP,
   status, media, cache, certificate, and localized cross-site behavior. Demonstrate recovery.
   Show desktop/mobile previews of both applications in EN/ES before production publication.
   Local builds, dry runs, and Sites publication do not establish Cloudflare readiness.
8. **Cut over and close the plan.** After review, publish approved artifacts to verified
   production destinations, update README/CTA links, and retain a known-good build. Keep the
   Sites reference available unless separately asked to remove it. Do not deploy the final
   applications there. Move durable operating facts to steady-state guidance. Delete this file,
   repair router/guide links, verify no dangling plan references, and invalidate the temporary
   implementation memory.
   Hand over indexing/sitemap and field-performance follow-up with actual access/data limits.

## Acceptance evidence

| Area | Required evidence |
| --- | --- |
| Fidelity | Full English comparison with approved exceptions. Matching original media hashes/decoded pixels. Desktop/mobile comparisons including the mascot face and stickers. |
| Architecture | Owned Astro sections/islands, typed integration boundaries with real consumers, shared imports without reverse/cross-app dependencies, and no speculative service layer. |
| Documentation | One canonical public source per topic, verified schema/example links, updated repository consumers, and no internal guidance in public routes/search/sitemaps. |
| Localization | Launch-page/message parity. Source-revision-linked semantic/language reviews. Rendered EN/ES review. Accurate video language labels. Locale-preserving navigation. |
| Responsive design | Full EN/ES pages at 320, 375, 390, 430, 768, 1024, and 1440 CSS px plus intermediate sizes, landscape, native 200% text zoom, keyboard, and reduced motion. No mascot occlusion or page overflow. |
| Interactions | Menu Tab/Escape/focus, chapter anchors/activity, verified install tabs/copy feedback, video controls/replay/coordination, no-JS content/native media, and footer year. |
| CSS | Shared tokens, component-owned mobile-first styles, documented Starlight overrides, and no monolithic prototype stylesheet or accumulating breakpoint patches. |
| Installation | Public source/artifact and smoke-check evidence per command. No fake commands, preview notices, or unsupported availability claims in final applications. |
| Semantic HTML | Valid emitted markup, reviewed heading/landmark outline, unique fragment IDs, appropriate native elements, logical reading/focus order, and manual accessibility/no-JS evidence. |
| Copy correctness | Recorded factual/semantic and editorial passes in EN/ES for visible, accessible, and metadata text. Verified product claims. Approved English preserved except authorized changes. |
| SEO and discovery | Complete route/intent/metadata inventory. Crawlable links and no orphaned launch pages. Localized metadata/social previews. Self-canonicals, reciprocal language alternatives, correct robots/sitemap/status/redirect behavior, and validated truthful structured data where applicable. |
| Performance | Repeatable mobile/desktop lab reports and measured asset/JS budgets for representative templates/locales. No unexplained regression. Distinguish lab evidence, field targets, and unavailable real-user data. |
| Ongoing change gate | Website router requires DESIGN.md impact review and affected checks for every public website change. Shared changes cover both consumers/locales. Durable rules survive plan deletion. |
| Delivery | Pinned stable Wrangler, independent Workers Static Assets builds, staged smoke/recovery checks, verified domains/certificates, and reviewed previews before cutover. Final hosting is not Sites. |
| Completion | Durable operating guidance retained. Plan deleted. Router/guide links repaired. Obsolete `docs/ui/` retired safely. Temporary implementation memory invalidated. |

Record exact revisions, checks, outputs, review status, and material limits during implementation.
Updating this plan does not establish translation approval, Astro fidelity, passing builds,
Cloudflare access, or production readiness.
