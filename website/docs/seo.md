# Website semantics and discovery

Read before changing markup, headings, navigation, routes, metadata, indexing or loading behavior.
Apply the [mandatory design gate](DESIGN.md#mandatory-change-gate) and record affected checks.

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

## Standards references

Apply the contracts above using current primary documentation. Check provider/framework behavior
against the pinned implementation versions.

- [Google Search Central SEO starter guide](https://developers.google.com/search/docs/fundamentals/seo-starter-guide)
- [W3C WAI heading hierarchy](https://www.w3.org/WAI/tutorials/page-structure/headings/)
- [Google localized-page relationships](https://developers.google.com/search/docs/specialty/international/localized-versions)
- [Google structured-data policies](https://developers.google.com/search/docs/appearance/structured-data/sd-policies)
- [Core Web Vitals thresholds and field measurement](https://web.dev/articles/defining-core-web-vitals-thresholds)
- [Astro sitemap integration](https://docs.astro.build/en/guides/integrations-guide/sitemap/)
