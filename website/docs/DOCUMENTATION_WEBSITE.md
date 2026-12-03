# Documentation website

## Direction contract

**Thesis:** precise instructions and rationale for declaring boundaries once and checking changes.
The content distinguishes architectural intent, policy evaluation and language-specific evidence.

**Visual identity:** use the existing Valado artwork, shared warm colors and fonts. Native Starlight
navigation and search serve reading. Keep the mascot on the introduction, without decorative motion
competing with instructions.

**Reading path:** overview, installation, first check, first policy, findings and repair, policy
comparison, workflow integration, concepts, adapter scope, then exact CLI and manifest references.

**First viewport:** the same wordmark header, a compact sidebar, a clear serif page title, and a
readable article. The introduction pairs the purpose with the canonical hedgehog and a direct guide
link.

**Form:** Starlight documentation inside the approved visual system. `seed: none (pinned)` by the
user's request to keep the same visual identity and i18n approach. English defines every locale's
layout.

**Finish:** desktop/mobile previews in every registered locale, exercised examples and navigation,
static output validation, and recorded limitations before publication.

## Local commands

Run from `website/` with the pinned Node and pnpm versions:

```sh
pnpm install --frozen-lockfile
pnpm dev:docs
pnpm --filter @valado/documentation preview
pnpm lint
pnpm check
pnpm build
pnpm validate:html
pnpm format:check
```

The documentation development server uses port `4331`. The built preview uses `4332`.
`pnpm dev` starts marketing. `pnpm build` validates and builds both applications.
Build output and Pagefind indexes stay ignored. Search works in the built preview.
Both application builds run ESLint with zero warnings and check shared TypeScript before Astro.
The shared ESLint configuration enforces the 300-line authored source limit. Use
`pnpm --filter @valado/documentation lint` for documentation and shared source only.
`pnpm build` selects local built-preview links. `pnpm build:production` selects production origins
through `shared/site.ts`. Preview does not rewrite an existing build's
links. See [environment selection](OPERATIONS.md#deployment-contract).
Cloudflare Workers Builds uses `pnpm cloudflare:build:docs` from the website workspace and deploys
on pushes to `main` after initial activation. The build command does not publish. Follow the
[Workers Builds settings](OPERATIONS.md#workers-builds-setup).
Keep Starlight's platform detection and keyboard handling: the desktop header shows `⌘ + K` on macOS
and `Ctrl + K` on Windows/Linux. Theme the native shortcut badge and retain the compact mobile
search control.

## Content and source ownership

Public content lives under `documentation/src/content/docs/`. English is at its root. Other
languages use their registered prefix. Internal guidance remains here and is not a public
collection.

The CLI and policy references moved from root `docs/` to this collection. Root README, agent
routing, example links and release version-update targets point to their new owners. `docs/ui/`
has been retired. Repository contributor guidance stays under root `docs/dev/`.

`ExamplePolicy.astro` renders the existing example YAML by import. The schema endpoint emits the
normative `schemas/valado.schema.json` bytes. Do not maintain another editable example or schema.
Use small instructional excerpts for the architectural decision being explained. Do not import
nonexistent fixture files or fabricate exact CLI output. Full source-backed examples use their
canonical fixture owner. Execution receipts and rollout status belong outside website guidance.

Installation offers cURL + Bash and Homebrew through the shared installation component and method
contract. Task guides assume `valado` is installed on `PATH` and confirm it with `valado --version`.
Verify the version flag against the released CLI before public onboarding without adding its
implementation to website work. The repository
fixture is optional worked-example material, not the default installation path. Preserve intended
commands consistently in local and deployed content. Public artifact and
installer smoke checks gate public onboarding.

The optional agent-skill guide uses the shared command contract and copy component. Its localized
pages explain website onboarding and link to existing policy and workflow guides. Skill structure,
instructions, supported-language details and version alignment remain owned by the skill and release
work streams. Use pnpm for website tooling and preserve the supplied customer-facing npx
installation command.

Use task guides for commands, expected outcomes and reasons. Use the reference for full semantics.
Explain the policy model and adapter contract without repeating release-status snapshots. Keep
concrete language behavior in the owning adapter reference. Do not invent adapters, commands or
support dates. Never promise unchanged paths, imports or capabilities across implementations.

## Add or review a language

1. Register it in `shared/i18n/locales.ts` once for both applications.
2. Add the marketing catalog as described in [marketing development](MARKETING_WEBSITE.md).
3. Add `documentation/src/content/shell/<code>.ts` satisfying `DocumentationCopy`.
4. Add the equivalent public pages under `documentation/src/content/docs/<code>/`. Translate
   frontmatter, headings and prose. Keep commands, schema keys, identifiers and section IDs literal.
5. Add any native Starlight UI overrides in `documentation/src/content/i18n/<code>.json`.
   Starlight supplies its built-in language strings. The current override names the search control.

Routes, menus, language links and metadata derive from native Starlight and the shared registry.
No component or route branch is needed. A missing shell catalog fails configuration. A missing
public translation fails the build instead of silently serving English at that language URL.

Headings carry explicit `{#section-id}` identities. MDX escapes the braces. The owned rehype plugin
removes the notation and sets the native heading ID before Astro extracts headings. Keep IDs the
same across translations so language switching preserves meaningful fragments and TOC links.

Review technical meaning and natural language separately, then inspect the shared English layout.
Shorten equivalent wording when necessary. Do not fork CSS or reduce type size per language. Do not
translate code output. The single global 404 page renders recovery messages and destinations from
the locale registry and documentation catalogs. Adding a language must not require another hardcoded
404 link.

## Rendering and checks

Starlight owns routing, sidebar, TOC, search, title/description, canonical and language
alternatives. The route middleware rejects fallback content, supplies brand icons/social artwork,
and excludes error/development pages from indexing. The schema download has one nonlocalized route.

Use native static HTML, local scrolling code blocks, and framework navigation. The visual theme is
scoped to the documentation app. Shared changes also need marketing checks. Do not replace
Starlight's native accessibility behavior solely for decoration.

The HTML validator retains structural/content validation. Its local configuration excludes these
framework conventions from lint failures:

| Rule | Reason and accompanying review |
| --- | --- |
| `void-style` | Both HTML void syntaxes are valid. Starlight emits self-closing metadata. |
| `valid-id` | Starlight's `_top` is a valid HTML5 ID. Duplicate IDs and broken fragments are checked. |
| `no-inline-style` | Framework styles and native highlighted code use inline values. |
| `no-implicit-button-type` | Native framework controls are outside forms. Check their real keyboard behavior. |
| `unique-landmark` | Responsive desktop/mobile TOCs share names. Inspect the visible accessibility tree for competing navigation. |

Expressive Code is disabled because its generated line wrappers failed structural validation.
Native Astro/Shiki markup keeps code selectable and valid without a client runtime. Do not disable
content-model validation to hide malformed code blocks.

Publication and remaining remote checks are in [website operations](OPERATIONS.md).
