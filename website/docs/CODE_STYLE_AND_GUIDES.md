# Website code style and guides

Use [architecture](ARCHITECTURE.md) for ownership, [design](DESIGN.md) for appearance, and
[copy and localization](COPY_AND_LOCALIZATION.md) for public wording.
These rules apply to the website workspace, not the Go CLI implementation.

## Responsibilities and dependencies

- Keep one reason to change per module/component/function. Separate source content, presentation,
  state transitions, and external effects when their responsibilities differ.
- Keep feature-specific code and styles beside their consumer. Extract shared code when it has a
  real shared owner. Avoid catch-all service and utility files.
- Keep pure behavior free of DOM, framework lifecycle, provider SDK, and Cloudflare dependencies.
  Put browser/provider access behind a consumer-owned capability when that boundary is useful.
- Inject concrete adapters at the island/application entrypoint. Avoid service locators, global
  mutable dependencies, and a dependency-injection framework for this static site.
- Use Astro/Starlight capabilities directly where they own the concern. An abstraction must
  protect a real boundary, not reproduce a framework API or anticipate an unspecified future.
- Limit authored TypeScript, JavaScript and Astro files to 300 physical lines, counting comments
  and blank lines. Extract cohesive components or browser behavior by responsibility. Do not
  minify source, disable the rule or move an oversized component into an unowned shared file.

## Lint and type checks

`eslint.config.mjs` owns the workspace's ESLint flat configuration. Use type-aware recommended
TypeScript rules and the Astro recommended rules. Treat warnings as failures. Generated output,
installed dependencies and generated Worker declarations are excluded, not authored source.
`max-lines` enforces the 300-line source limit for both sites and shared components.

From `website/`, run `pnpm lint` for the whole workspace, `pnpm typecheck:shared` for standalone
shared modules, or `pnpm check` for both applications' complete static checks. Each application's
`pnpm check` and `pnpm build` include linting and shared type checking. The production build
commands inherit the same gates. Use `pnpm format:check` for Prettier's separate formatting check.

The root `tsconfig.json` gives shared modules their own strict project and Astro image/Node types.
Application projects own framework aliases and generated page types. Keep the Worker adapter's
runtime declarations in its isolated project. Generate them before type-aware linting through the
provided scripts. Lint commands first run `astro sync` so generated framework types are available
in a fresh checkout. Do not rely on leftover packages or build output to make diagnostics pass.

## Types and public contracts

- Enable strict TypeScript. Prefer `unknown` plus boundary validation to `any` or unchecked casts.
- Give exported functions, adapters, and shared components clear input/output types. Use named
  structured inputs when positional values are easy to confuse.
- Use closed unions for finite concepts such as locale and interaction state. Use exhaustive
  handling for variants. Do not distribute spelling-sensitive conditions across components.
- Represent success and meaningful failure states explicitly. A clipboard operation returning
  `copied`, `unavailable`, or `failed` is more useful than an ambiguous boolean.
- Use validated values for URLs, command availability, or identifiers when they carry invariants.
  Keep parsing/construction at the boundary. A type assertion does not establish validity.
- Keep framework/provider DTOs out of pure behavior. Convert them into the consumer's result
  shape and make optional data meaningful. Do not require fields that are valid only for a
  different variant.
- Avoid primitive obsession where it hides a distinction. A locale is derived from the supported
  locale registry, not arbitrary `string`. A chapter reference has a chapter identity, not a
  hand-built URL. Preserve ordinary strings/numbers where no additional invariant exists.

## Constants and content

Own site destinations, supported locales, page/chapter IDs, installation methods, and interaction
timings in typed configuration or data. Reference those values rather than repeating magic
strings or numbers across event handlers and components. Name units in timing/size values, and
keep one authoritative definition for each repeated behavior.

Use semantic CSS custom properties for brand, spacing, type, layers, and shared motion values.
Feature-local geometry belongs with that feature. Do not replace every literal with an unrelated
global constant: authored text, SVG coordinates, unique local layout values, and protocol-defined
identifiers remain appropriate data. Preserve exact command and schema spellings.

Localized catalogs contain complete messages. Derive message keys from the English source and check
every translated catalog against the same shape. Model rich messages explicitly. Avoid sentence
fragments joined in code, unchecked dictionary indexing, and HTML strings assembled through
translation. Keep all user-visible and accessible messages in the translation inventory.

## Components and browser behavior

- Use Astro components for static layout/content and React islands for stateful interactions that
  benefit from React. Render meaningful static HTML before hydration.
- Component inputs describe what the component needs. Prefer explicit variants to several
  independent booleans that produce invalid combinations.
- A stateful island owns its state and lifecycle. Shared pure functions own deterministic
  calculations. Do not move state into a singleton to share markup.
- Access `window`, `document`, media queries, clipboard, and observers only at the browser
  boundary. Browser-dependent initializers must be safe for static rendering and hydration.
- Clean up event listeners, timers, observers, animation frames, and pending interaction work.
  Honor reduced motion before starting animation and pause nonessential offscreen work.
- Keep native links/buttons/video controls and semantic markup functional. Scope media
  coordination to an explicitly owned capability instead of querying unrelated document state.
- Display owned, localized failure messages. Do not expose raw provider errors or make a failed
  enhancement prevent access to the underlying content.

## CSS ownership

Start with the smallest viewport. Use Astro's scoped component styles and CSS Modules for React
components. Keep component styles beside the component. Shared files own tokens, fonts, a small
reset/base layer, and reused primitives. A section owns its layout and container/media queries.

Use a documented cascade order for reset, tokens/base, shared UI, and application overrides.
Starlight-specific global overrides live in a dedicated documentation-application stylesheet with a
narrow documented selector scope. Shared CSS must not reach into page internals. Avoid global
element rules with unintended cross-application effects, high-specificity selectors, routine
`!important`, repeated breakpoint patches, and a single stylesheet containing the whole site.

Prefer logical spacing properties, Grid/Flexbox, intrinsic sizing, `minmax(0, 1fr)`, and local
container queries where they serve the layout. Define breakpoints from content behavior and
centralize repeated breakpoint definitions through the chosen CSS toolchain. Do not force media
query values through unsupported CSS custom-property substitution.

Preserve the approved mascot composition while moving its rules into one owned component.
Positioning inside its bounded illustration stage is legitimate. Viewport-wide absolute
positioning or generic card replacements are not a responsiveness strategy.

## Installation and localization checks

Keep cURL + Bash and Homebrew commands in `shared/installation.ts`. The shared installation panel
has real consumers in both applications. Translate explanations, controls and feedback while keeping
executable syntax literal. Preserve this intended onboarding in local previews. Require public
artifacts and anonymous smoke-check evidence before public onboarding, without claiming a local
preview proves installer availability. Public guides use the installed `valado` command on `PATH`.
Do not implement installers, release the library, or add Windows commands during website work.

Describe the agreed product contract. Keep rollout assumptions and validation receipts in external
execution evidence. Website lint, type, HTML, accessibility, localization and access-control checks
remain mandatory independently of product runtime verification.

Preserve English copy outside the authorized exceptions. For each translated page/message:

1. Check technical meaning, conditions, roles, and claims against its English source.
2. Review the target language independently for natural wording, grammar, accents, punctuation, and
   glossary consistency. Re-read the final result after corrections.
3. Check the rendered desktop/mobile text, controls, metadata, and accessible names. Record the
   review status against the source revision. An English change invalidates the affected review.

Do not report these passes complete until they have actually been performed. Use the terminology
and media-language rules in [copy and localization](COPY_AND_LOCALIZATION.md).

## Proportionate validation

| Change | Required checks |
| --- | --- |
| Markdown/guidance only | Repository-pinned rumdl formatting/lint, changed relative links, router targets, and diff review. |
| Pure logic or boundary contract | Typecheck plus focused behavioral tests for meaningful outcomes and invalid input. |
| Content or localization | English-copy comparison, locale/key/route coverage, command integrity, link checks, and rendered review in every affected locale. |
| Component, CSS, or interaction | Application ESLint, build/typecheck and formatting. Affected viewport/language screenshots. Keyboard, reduced-motion, and no-JS checks where applicable. |
| Shared code/styles | Both applications' affected checks and visual consumers. |
| Hosting/configuration | Builds, pinned Wrangler schema/help checks, dry run, non-production HTTP/status/asset checks, and recovery evidence before production. |

Use the workspace's pinned scripts when they exist. The owning development guide documents
them before they become required commands. Do not claim nonexistent scripts or unexecuted builds
passed. Do not write tests that only repeat markup or implementation constants. Report meaningful
warnings and validation limits.

For documentation-only edits, rumdl must match the repository's pinned `0.3.5`. Format/check only
the changed paths so unrelated user work is preserved. Future CLI changes require re-verifying
the owning repository guidance rather than copying website rules into Go code.
