# Website context router

Use this router for changes under `website/`, after the repository root `AGENTS.md`. Read the
matching context before editing. Follow relevant cross-references without loading every guide.
Website guidance does not replace the CLI's architecture or Go contributor rules.

| When the task affects | Required context |
| --- | --- |
| Product positioning, reader intent, or capability claims | [Product contract](docs/PRODUCT.md). |
| Any website ownership, dependency, content, or behavior decision | [Architecture](docs/ARCHITECTURE.md). |
| Every public website implementation or content change | [Mandatory design/SEO/copy gate](docs/DESIGN.md#mandatory-change-gate). Run the affected checks before completion. |
| Documentation application, public content, search, or documentation localization | [Documentation development](docs/DOCUMENTATION_WEBSITE.md), plus the affected foundation guide. |
| Marketing application, local commands, asset ownership, or adding a language | [Marketing development](docs/MARKETING_WEBSITE.md), plus the affected foundation guide. |
| Components, TypeScript, state, services, ports/adapters, types, constants, CSS organization, or tests | [Code style and guides](docs/CODE_STYLE_AND_GUIDES.md). |
| Layout, mobile behavior, typography, artwork, animation, media, accessibility, or public copy | [Design](docs/DESIGN.md). |
| Locale content, routing, translation, or localized metadata | [Localization contract](docs/ARCHITECTURE.md#localization), [review checks](docs/CODE_STYLE_AND_GUIDES.md#installation-and-localization-checks), and [translation terminology](docs/DESIGN.md#translation-language-and-review). |
| Privacy notice, legal identity/contact, tracking claims, cookies, retention or privacy links | [Privacy ownership and publication gate](docs/PRIVACY.md), plus design and localization checks. |
| Semantic HTML, heading structure, copy meaning, SEO, URLs, metadata, indexing, or discovery | [HTML hierarchy](docs/DESIGN.md#semantic-html-and-hierarchy), [copy review](docs/DESIGN.md#copy-meaning-and-editorial-review), [SEO standards](docs/DESIGN.md#seo-and-discovery-standards), and [rendering contract](docs/ARCHITECTURE.md#rendering-and-seo). |
| Astro/Starlight setup, public documentation, rollout sequence, or acceptance evidence | [Documentation development](docs/DOCUMENTATION_WEBSITE.md), [marketing development](docs/MARKETING_WEBSITE.md), and [operations](docs/OPERATIONS.md). |
| Hosting, DNS, CI, deployment tooling, or recovery | [Deployment contract](docs/ARCHITECTURE.md#deployment-and-recovery) and [operations](docs/OPERATIONS.md#deployment-contract). Verify current official provider docs. |
| Website agent instructions or these foundational guides | This router and the affected guide. Keep the root router and document links consistent. |

## Invariants

- The approved public site is the visual, interaction, story, and English-copy baseline.
- Semantic HTML, SEO, accessibility, and factual/editorial copy review are mandatory for every
  public website change. Assess impact, run affected checks in every registered locale, and record
  actual evidence.
- Preserve canonical mascot/wordmark/video assets and the approved facial animation.
- English is default. Spanish uses `/es/` and Galician uses `/gl/`. Review every translation for
  technical meaning and natural language, then inspect it in the rendered layout.
- Preserve English copy except for authorized installation updates, verified product-alignment
  corrections, and necessary locale-control or destination changes. Review corresponding localized
  changes together. Keep cURL + Bash and Homebrew onboarding in both local application previews.
  Public onboarding requires verified public installers. Guides assume `valado` is installed on
  `PATH`. Describe the agreed final product. Keep temporal rollout and validation records outside
  website content and foundation guides.
- Use mobile-first, component-owned CSS and shared brand tokens. Preserve the floating-sticker
  hero and unobstructed mascot face at all widths and in every registered locale.
- Apply SRP and useful Ports and Adapters boundaries, explicit types, and owned configuration.
  Introduce services/interfaces only for real responsibilities and consumers.
- Keep authored TypeScript, JavaScript and Astro files at or below 300 physical lines, including
  comments and blank lines. Split by responsibility. Do not compress code or disable the limit.
  ESLint and shared TypeScript checks are required for both applications and run before builds.
- Production deployment uses pinned stable Wrangler with Workers Static Assets. A switch to `cf`
  requires a separate evidence-based decision. Do not create both toolchains' configurations.
- Cloudflare Workers Builds owns automatic website deployment from `main`. Merging is the ongoing
  release decision after initial activation. Review changes through local previews. Do not add
  staging Workers, remote branch previews or a GitHub Actions deployment pipeline. Preparing
  settings does not authorize the first production deploy.
- `website/docs/` contains internal agent guidance for both applications. Public product
  documentation belongs to the separate `website/documentation/` application. Repository
  contributor guides stay under root `docs/dev/`. Do not move or publish them as website content.
- Follow the owning development guide and operations release gate. Documentation edits alone do not
  authorize migration, dependencies, DNS changes, deployment, or publication. Preserve unrelated
  user changes and report only checks actually executed.
