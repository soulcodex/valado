# Website design and content

The current approved public site defines the target design and English messaging. A framework
migration must preserve that baseline. The captured revision and rollout checks are owned by
[marketing development](MARKETING_WEBSITE.md) and [website operations](OPERATIONS.md).

## Mandatory change gate

SEO, semantic HTML, accessibility, and copy correctness are mandatory design requirements for
both public applications. Assess their impact on every website change. Before marking a public
content or implementation change complete, run the affected checks below and record the routes,
locales, source revision, results, and any validation limits in the review evidence. A visual
approval, successful build, or aggregate audit score does not replace these checks.

Check affected pages in every registered locale. Shared layouts, components, styles, and metadata
changes require review of both consuming applications. A narrow change needs proportionate checks.
It does not require rerunning every audit. Mark an item not applicable only with a concrete reason.
Internal guidance-only changes require documentation checks, not a claim that website SEO was
validated.

| Changed area | Mandatory review |
| --- | --- |
| Copy, examples, or translation | Factual/semantic and editorial passes. English preservation. Parity with the English source. Visible text, metadata, and accessible-name consistency. |
| Markup, components, navigation, or interactions | Emitted HTML and heading outline, native semantics, keyboard/accessibility behavior, links, and useful content without JS. |
| Routes, metadata, localization, or hosting | Status/redirects, crawlability, canonical/hreflang consistency, robots/sitemap coverage, and production-versus-preview policy. |
| CSS, fonts, images, video, or hydration | Mobile/desktop readability, media accessibility, layout stability, loading/interaction performance, and reduced motion. |

Fix affected release-blocking defects before publication: misleading claims, missing required
translation, inaccessible essential controls, invalid content structure that changes meaning,
broken public navigation, accidental indexing exclusion, or conflicting canonical/locale URLs.
Record other findings with their impact and disposition. Do not describe missing evidence as a
passing check. Recheck the affected contract after a correction.

## Visual identity

Use the original Valado mascot and wordmark bytes. Reuse the approved facial base and eye/mouth
rig. Do not redraw, recolor, crop away features, distort proportions, or substitute an unrelated
mascot. Preserve the flat illustration, thick brown outlines, white sticker borders, warm
surfaces, green accents, and existing background treatment. Do not invent a new texture asset.

| Token | Approved value |
| --- | --- |
| Ink | `#3d281c` |
| Cream | `#f7f2e5` |
| Paper | `#fffdf5` |
| Green | `#9eb968` |
| Dark green | `#4f6732` |
| Sage | `#e4eacb` |
| Muted text | `#695641` |
| Dividers | `#d3c7ae` |
| Body/UI type | DM Sans |
| Display type | DM Serif Display |

The implementation's shared token file is authoritative once extracted. Changes to these brand
values require an explicit design decision. Preserve the existing shadows, organic shapes, and
surface relationships. Relocating styles into modules is not a redesign.

## Hero, story, and footer

- Retain the desktop wordmark/headline beside the hedgehog within its organic green orbit.
- Keep tilted floating stickers at upper left, upper right, and lower left. Keep "You declare"
  close to the quills, with visual proximity comparable to the other stickers.
- Leave the mascot's eyes and mouth unobstructed at every width and in every registered locale. Keep
  the approved eye/mouth animation as well as breathing/micro-reactions when motion is allowed.
- Preserve the header wordmark's original ratio and width: 152 CSS px on desktop and 132 CSS px
  on mobile. Preserve the header's baseline proportions.
- Keep the GitHub button's official Octocat and the approved button/sticker treatment.
- Preserve the problem-first, continuous story, capability CTAs, section order, and four
  45-second videos. Maintain their intentional playback and readable surrounding explanation.
- Keep the CI enforcement notice readable: Valado reports. Required-check and bypass settings
  determine whether the workflow blocks merging. Do not turn it back into fine print.
- Preserve the mobile footer's clear centered brand, navigation, and copyright groups.
  Copyright remains soulcodex with the current year. Render a useful year in static HTML and
  maintain the calendar-year behavior without introducing a backend.

English copy is preserved verbatim except for authorized installation updates and verified
product-alignment corrections under the root repository guidance.
Move it into content catalogs without rewriting headlines, terminology, CTAs, or paragraph
structure. Necessary language-selection labels and corrected production destinations are
functional additions. Update affected localized wording together when product behavior changes.
Further editorial changes require a separate decision.

## Layout contract for every language

The approved English layout is the fixed composition for every locale. Preserve component widths,
typography, spacing, artwork, and responsive structure. Translate into the existing content slots.
Do not add language-specific CSS, smaller type, or different grid/mascot arrangements to make a
translation fit. On desktop, the hero has one line for the agent action and one green line for the
architectural outcome. Keep those two message units independently editable in each catalog.

Adapt wording for natural, concise language while retaining the same intent, technical conditions,
and actor roles. Review headline line counts, label wrapping, button size, paragraph measure, and
sticker/face clearance against the English composition at the same viewport. A translation that
breaks these bounds needs editorial revision before acceptance. Do not truncate text or remove a
qualification to pass. If equivalent wording cannot fit, bring the concrete copy decision to the
developer instead of introducing a special layout for that language.

## Mobile-first layout and accessibility

Design the base CSS for narrow viewports and enhance it for larger containers. Maintain readable
gutters, type size, line height, and content measure. Preserve the approved desktop composition
through responsive layout rules rather than applying desktop coordinates to a smaller canvas.

Translated wording may be adapted to fit the layout when it preserves the same meaning, technical
conditions, and actor roles. Prefer concise, natural wording in the target language over literal
English sentence structure. Review each adaptation for semantic equivalence and rendered fit. Longer
text must still wrap naturally within the shared English composition. Revise wording instead of
changing layout or type size for a locale. Do not rewrite approved English, omit qualifications, or
shrink translations into unreadable type. Do not force headings or chips onto a single line on small
screens. Keep body paragraphs start-aligned and avoid full justification, awkward isolated words,
and excessively long lines.

Use semantic landmarks/headings, visible focus, a working skip link, accessible controls, and
keyboard-operable navigation, tabs, language links, and media. Controls should provide at least
44 by 44 CSS px interaction areas where feasible without overlapping neighboring targets.
Do not communicate a finding or selection through color alone.
Keep every language-menu option visible within the viewport, including menus anchored in the
mobile navigation footer.

Verify 320, 375, 390, 768, 1024, and 1440 CSS px widths plus intermediate sizes where layouts
change. Include mobile landscape, increased text size/200% zoom, long translated labels, and
keyboard focus. Check clipping, horizontal overflow, sticky-header anchors, button wrapping,
mascot occlusion, video controls, and footer distribution. Allow local code blocks to scroll
without making the page scroll horizontally.

Use screenshots at the same viewport/scale for baseline comparison. Review every affected locale
through the entire page, not just the hero. Check mascot/sticker positions and facial frames
closely when a change affects their stage.

## Motion and media

Preserve the approved motion character and story continuity. Keep reading content available
immediately and avoid animation that hides essential text until JavaScript runs. Respect
`prefers-reduced-motion`, keep a complete still mascot, and remove nonessential scroll/motion
effects in that mode. Pause nonessential offscreen animation and clean up its lifecycle.

Provide deliberate video play/pause/replay and native controls as a usable baseline. Coordinate
playback so multiple stories do not compete. Keep poster frames and avoid preloading every MP4 on
initial load. Preserve the approved video files and do not change their runtime or baked-in English
text during localization. Identify the footage as English and provide reviewed summaries/transcripts
in each translated locale. Localize any surrounding controls and captions that are actually
supplied.

## Semantic HTML and hierarchy

Inspect generated HTML as well as the hydrated page. Choose elements for meaning, then style
them. Visual size, animation, or a component name does not establish document structure.

- Give every page one descriptive primary `h1` as a project convention. Use `h2` for its main
  sections and `h3` for their subsections. Do not skip levels when opening a nested subsection.
  Returning to a higher-level section is valid. Do not choose a heading rank for its font size
  or add extra headings solely to repeat keywords. Starlight titles must not duplicate a
  Markdown page's primary heading.
- Use one primary `main`, a page header/footer, and named navigation landmarks when there is
  more than one navigation region. Use `section` for a meaningful group with a heading and
  `article` for independently meaningful content where appropriate. Keep generic layout wrappers
  generic. Do not turn every visual card into a landmark.
- Preserve logical DOM/reading/focus order when CSS repositions content. Use unique, stable
  heading/fragment IDs and a working skip link. Do not render duplicate desktop/mobile content
  that creates repeated IDs or competing accessible controls.
- Use real `a href` links for navigation and native buttons for actions. Keep accessible names
  aligned with visible labels and destinations. Do not nest interactive elements, replace links
  with click-only containers, or add ARIA that overrides correct native behavior.
- Use lists for ordered/unordered sequences, `dl` for term/value relationships, and `pre`/`code`
  for examples. Data tables need associated headers and an appropriate caption or accessible
  name. Never use tables for layout. Associate form labels and status feedback with controls.
- Give informative images contextual alt text and decorative images empty alt text. Hide
  decorative icons from assistive technology. Keep video labels, native controls, captions or
  transcripts appropriate to the actual content, and the media-language distinction accurate.
  Do not make the video or mascot illustration the only source of product explanation.
- Validate emitted HTML and inspect the heading/landmark outline and accessibility tree.
  Automated HTML/accessibility checks complement manual keyboard, reading-order, and no-JS
  review. They do not establish factual correctness or natural wording.

## Copy meaning and editorial review

Review changed public copy twice, in every affected locale: first for factual and semantic
correctness, then for clarity and natural language. This includes headings, body text, CTAs,
examples, image alternatives, control labels, notices, metadata, and social previews. Record the
authoritative source and revision for technical claims. Recheck the final rendered result after
corrections.

The semantic pass checks who acts, what is checked, scope, conditions, and expected outcome.
Preserve distinctions between policy validation and dependency analysis, code repair and policy
relaxation, an advisory finding and repository enforcement, a language-independent policy core
and an implemented adapter, and a simulation/recorded illustration and live CLI execution.
Installation, schema, commands, result/exit semantics, and support claims need actual product or
release evidence. Do not imply that Valado edits code, infers architecture, or independently
prevents every merge. Keep important limitations readable beside the relevant claim.

Documentation explains durable concepts and contracts. Describe architectural intent, the shared
policy model and each adapter's responsibility. Put concrete language inputs and limits in the
owning adapter reference. Avoid repeating temporary adapter counts or release-status wording in
introductions and concepts. Exact commands and support claims require implementation evidence before
public onboarding. Describe the agreed product contract rather than its rollout stages. Keep
deferred checks in external execution evidence. A website build does not execute documented
commands.

Write for consumers. Explain what to do, why a decision matters and what result to expect.
Keep setup guides short. Put task-relevant limits in the owning reference. Omit implementation
languages, subprocess protocols, registration internals and build-tool details unless readers
must act on them. Do not copy engineering handoffs into public documentation.

The editorial pass checks intent, grammar, terminology, concise sentences, paragraph composition,
and whether each heading and CTA accurately describes its content or destination. Eliminate
ambiguity, contradictory promises, keyword repetition, unsupported superlatives, and generic filler.
Use direct sentences and full stops to separate ideas. Preserve the approved marketing English
wording during review. Report proposed editorial changes for a separate decision rather than
silently rewriting it for SEO. Every translation must preserve the same meaning and pass the
additional review contract below.

## SEO and discovery standards

Design pages around a real reader question and a distinct purpose: the marketing page explains
the problem and value. Documentation explains concepts, tasks, and exact reference behavior.
Keep headings and links useful to people. Do not add thin landing pages, hidden keywords, fake
FAQs, arbitrary word counts, or repeated terms to chase a search score.

| Area | Mandatory contract |
| --- | --- |
| Rendered content | Deliver meaningful headings, prose, navigation, links, and native media markup in static HTML. Reading and crawling must not depend on hydration, scroll effects, or playing a video. |
| Page metadata | Supply a unique, accurate localized title and description per page, correct document language/encoding/viewport, and consistent social-preview metadata/assets. Treat search snippets as influenced, not guaranteed. Avoid rigid character quotas and obsolete meta-keyword fields. |
| Metadata ownership | Use the owning Astro layout or Starlight configuration/frontmatter. Shared helpers may derive typed values. Do not add competing plugins or overrides that emit duplicate titles, canonicals, or language alternatives. Inspect final output. |
| URLs and navigation | Keep stable descriptive paths, working fragments, ordinary crawlable links, meaningful anchors, and locale-preserving cross-site CTAs. No orphaned launch pages. Use breadcrumbs where they reflect the documentation hierarchy. Do not split the approved one-page story into artificial keyword routes. |
| Status and redirects | Indexable pages return `200`. Unknown routes return real `404`. Use direct permanent redirects for intentionally moved public URLs. Avoid loops, chains, soft 404s, and redirecting every missing page to the homepage. Keep HTTPS, hostname, and trailing-slash policies consistent. |
| Canonical and locale URLs | Use the verified production hostname and a self-canonical per localized page. Link actual registered-language counterparts reciprocally, including self-references and English `x-default`. Do not canonicalize a translated page to English or advertise missing/redirected translations. |
| Robots and sitemaps | Production content must not inherit local-preview `noindex` or accidental crawl blocks. Generate hostname-specific sitemaps from actual canonical, indexable routes. Exclude redirects, 404s, search/filter pages, internal guidance, drafts, and fragment-only sections. Keep modification dates truthful and make the sitemap discoverable. Robots rules and `noindex` are not access controls. |
| Structured data | Add JSON-LD only for a suitable page/entity with verified, visible facts. Validate syntax, vocabulary, and any applicable search-feature rules. Do not invent ratings, prices, releases, author credentials, or organization facts, and do not promise rich-result eligibility. |
| Images and video | Preserve canonical artwork and decoded delivery fidelity. Reserve dimensions/aspect ratios, use suitable responsive image sizes, and keep meaningful text outside images. Do not lazy-load the principal above-the-fold image or eagerly download every video. Use truthful media metadata and contextual captions/transcripts. |
| Performance | Hydrate only required islands, minimize blocking work, load fonts deliberately, preserve stable layout, and coordinate/pause media. Measure representative marketing and documentation pages in affected locales with repeatable mobile/desktop lab settings. Record asset/JS budgets from the proven implementation and investigate regressions against them. |

Core Web Vitals targets are LCP <= 2.5 s, INP <= 200 ms, and CLS <= 0.1 at the 75th percentile,
evaluated separately for mobile and desktop when sufficient real-user data exists. Lab reports
and scripted interactions help find regressions. They do not prove field INP or a real-user
Core Web Vitals pass. Record the environment and distinguish measured results from targets or
unavailable data. Do not make an unavailable field dataset a pre-launch requirement.

Validate all emitted public routes for metadata, links, locale relationships, and indexing policy.
Inspect representative templates and changed interactive regions with maintained HTML,
accessibility, and performance tools plus manual review. Check remote HTTP responses after the
approved production launch. Source configuration alone does not prove deployed behavior. Search
Console URL inspection, indexing, sitemap, and field-performance follow-up belong after deployment
when authorized account access exists. Crawlability, valid markup, and high audit scores do not
guarantee indexing, rankings, or rich results.

## Translation language and review

Use clear professional language, consistent second-person singular where direct address is
needed, and natural developer vocabulary. Preserve the English claims, conditions, and role
boundaries. Avoid literal calques, exaggerated capability claims, and suggesting universal
language support where only specific adapters exist.

| English concept | Spanish term | Galician term |
| --- | --- | --- |
| Architectural boundaries | Límites arquitectónicos | Límites arquitectónicos |
| Architectural policy | Política arquitectónica | Política arquitectónica |
| Developer-defined rules | Reglas definidas por el desarrollador | Regras definidas polo desenvolvedor |
| Coding agent | Agente de programación | Axente de programación |
| Finding | Hallazgo | Achado |
| Policy violation | Incumplimiento de la política | Incumprimento da política |
| Repair the code | Corregir el código | Corrixir o código |
| Relax the rules | Flexibilizar las reglas | Flexibilizar as regras |
| Required CI check | Comprobación obligatoria en CI | Comprobación obrigatoria en CI |
| Local Git hook | Hook local de Git | Hook local de Git |
| Semantic policy diff | Comparación semántica de políticas | Comparación semántica de políticas |
| Get started (action) | Empieza | Comeza |
| Get started with Valado | Empieza con Valado | Comeza con Valado |

Keep Valado, GitHub, Homebrew, CLI identifiers, flags, file paths, code, and schema keys literal.
Adapt sentence structure and punctuation naturally while keeping the technical meaning. Translate
titles, descriptions, accessibility text, empty/error states, and language-control labels as well
as visible paragraphs. Language choices use the native names in the shared locale registry.

Use normative Galician, not a word-for-word conversion of Spanish. Distinguish the interface
idioma from a programming linguaxe. Use ficheiro, compoñente, código fonte and contexto de
compilación consistently. Keep skill as the installer ecosystem's term. Review native Starlight
strings too and override wording that does not meet the same editorial standard. Preserve English
videos with Galician summaries and an accurate media-language label.

Review each translation twice: once against the English source for meaning and once as
target-language prose for naturalness and correctness. Record the source and review status. Finally
review the text in its rendered context, including mobile layout. A glossary is a consistency
aid. It does not establish that the full site's translations have been reviewed.

## Installation integrity

Preserve the approved installation section: a clear introduction, GitHub link, tabbed dark terminal,
copy action, and onward link before the first-policy CTA. Stack the columns on mobile. Keep the
terminal, tabs and feedback usable at narrow widths without horizontal page overflow. Switching
methods must preserve terminal height and the positions of its controls and following content.
Size from the tallest method at the current width rather than a fixed pixel height per language.
Copy feedback reuses the footer caption area. Do not reserve an empty row below the controls.

Both applications show cURL + Bash and Homebrew from one shared method contract. Present installed
CLI onboarding, not source-building instructions. Keep release preparation out of the installation
copy. Before public onboarding, execute smoke checks against the actual public artifacts. Report
their results in execution evidence rather than adding temporal notices to the website.

Go is the first language tab and the default. Use compact icon-only language tabs with accessible
language names. Python is disabled and grayscale, without a badge, status copy, commands or
selectable panel. Keyboard navigation skips disabled options. Separate language selection from
cURL + Bash and Homebrew with a thin brown divider. Do not insert adapter descriptions between
the two tab groups. Method selection persists across language changes.
Installation and quick-start language selection stay consistent within each page. Keyboard arrows,
Home and End stay within their own tab group. Reserve panel height across all variants at the
current width. Without JavaScript, expose each recipe with a readable language/method label.

Translate explanations, controls and feedback. Keep executable syntax literal and copied commands
on one valid shell line even when they wrap visually. Public task guides assume the `valado`
command is installed on `PATH`. Windows instructions require a supported Windows installation path.
Adding installers, publishing packages and releasing the CLI remain separate product work.

## Documentation appearance

Use the same brand assets, fonts, tokens, surfaces, borders, and reusable UI primitives in the
documentation shell. Keep the reading layout clear, with usable search, sidebar, heading links,
and mobile navigation. Starlight's starter appearance must not replace the approved identity.
Scope documentation overrides to `website/documentation/` and preserve the framework's
accessibility behavior when replacing components.

## Standards references

Apply the contracts above using current primary documentation. Check provider/framework behavior
against the pinned implementation versions.

- [Google Search Central SEO starter guide](https://developers.google.com/search/docs/fundamentals/seo-starter-guide)
- [W3C WAI heading hierarchy](https://www.w3.org/WAI/tutorials/page-structure/headings/)
- [Google localized-page relationships](https://developers.google.com/search/docs/specialty/international/localized-versions)
- [Google structured-data policies](https://developers.google.com/search/docs/appearance/structured-data/sd-policies)
- [Core Web Vitals thresholds and field measurement](https://web.dev/articles/defining-core-web-vitals-thresholds)
- [Astro sitemap integration](https://docs.astro.build/en/guides/integrations-guide/sitemap/)
