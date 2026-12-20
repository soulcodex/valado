# Website context router

Use this router for changes under `website/`, after the repository root `AGENTS.md`. Read the
matching context before editing. Follow relevant cross-references without loading every guide.
Website guidance does not replace the CLI's architecture or Go contributor rules.

| When the task affects | Required context |
| --- | --- |
| Product positioning, reader intent, or capability claims | [Product contract](docs/PRODUCT.md). |
| Any website ownership, dependency, content, or behavior decision | [Architecture](docs/architecture.md). |
| Every public website implementation or content change | [Mandatory design/SEO/copy gate](docs/DESIGN.md#mandatory-change-gate). Run the affected checks before completion. |
| Documentation application, public content, search, or documentation localization | [Documentation development](docs/documentation-website.md), plus the affected foundation guide. |
| Marketing application, local commands, asset ownership, or adding a language | [Marketing development](docs/marketing-website.md), plus the affected foundation guide. |
| Components, TypeScript, state, services, ports/adapters, types, constants, CSS organization, or tests | [Code style and guides](docs/code-style-and-guides.md). |
| Brand identity, typography, or artwork | [Design](docs/DESIGN.md). |
| Hero, story, footer, onboarding UI, or documentation shell | [Component contracts](docs/components.md), plus [design](docs/DESIGN.md). |
| Responsive layout, interaction, keyboard access, animation, or media | [Accessibility and responsive checks](docs/accessibility.md), plus the affected component rules in [design](docs/DESIGN.md#components). |
| Public copy, examples, claims, or editorial review | [Copy meaning and review](docs/copy-and-localization.md#copy-meaning-and-editorial-review). |
| Locale content, routing, translation, or localized metadata | [Localization contract](docs/architecture.md#localization), [review checks](docs/code-style-and-guides.md#installation-and-localization-checks), and [copy and localization](docs/copy-and-localization.md). |
| Privacy notice, legal identity/contact, tracking claims, cookies, retention or privacy links | [Privacy ownership and publication gate](docs/privacy.md), plus design and localization checks. |
| Semantic HTML, heading structure, SEO, URLs, metadata, indexing, discovery, or loading performance | [Semantics and SEO](docs/seo.md) and [rendering contract](docs/architecture.md#rendering-and-seo). |
| Astro/Starlight setup, public documentation, rollout sequence, or acceptance evidence | [Documentation development](docs/documentation-website.md), [marketing development](docs/marketing-website.md), and [operations](docs/operations.md). |
| Hosting, DNS, CI, deployment tooling, or recovery | [Deployment contract](docs/architecture.md#deployment-and-recovery) and [operations](docs/operations.md#deployment-contract). Verify current official provider docs. |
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
