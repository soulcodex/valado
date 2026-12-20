# Website design

Preserve the approved public site and English messaging. [Marketing](marketing-website.md) and
[operations](operations.md) own reference revisions and rollout checks.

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

Read the required detail before changing each affected area:

- Copy, examples or translation: [copy and localization](copy-and-localization.md).
- Markup, navigation or interaction: [HTML](seo.md#semantic-html-and-hierarchy) and
  [accessibility](accessibility.md).
- Routes, metadata or hosting: [SEO](seo.md#seo-and-discovery-standards). Localized changes also
  require [copy and localization](copy-and-localization.md).
- CSS, fonts, artwork, media or hydration: [accessibility](accessibility.md),
  [loading and performance](seo.md#seo-and-discovery-standards), and the brand rules below.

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

## Colors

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

## Typography

| Role | Approved typeface |
| --- | --- |
| Body/UI type | DM Sans |
| Display type | DM Serif Display |

The shared token file [`tokens.css`](../shared/styles/tokens.css) is authoritative for these brand
values. Changes require an explicit design decision. Preserve the existing shadows, organic shapes,
and surface relationships. Relocating styles into modules is not a redesign.

## Layout invariants

English defines the composition for every locale. Preserve the shared layout and type sizes.
Read the [full layout contract](copy-and-localization.md#layout-contract-for-every-language) before
changing localized composition and [responsive checks](accessibility.md) before changing layout.

## Components

Read the affected [component contract](components.md) before changing the hero, story, footer,
installation UI or documentation shell. Preserve the approved artwork and English composition.
