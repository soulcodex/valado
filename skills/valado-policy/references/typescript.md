# TypeScript policy resource

Use this resource with the language-independent guidance in `SKILL.md`, and only when the installed
Valado release documents a TypeScript adapter. The v1alpha1 schema and that release's policy
reference remain authoritative. This page maps those contracts to TypeScript evidence and shows one
correctly shaped policy.

## Evidence and ownership

- Each analyzed TypeScript, TSX, declaration, allowed JavaScript or Vue single-file component
  source file is one source unit. Component path selectors match repository-relative logical
  source paths. A resolved project dependency target is the logical source path of the imported
  file. A Vue file keeps one full-file hash and original-file occurrence locations across its
  scripts.
- The adapter reports direct module dependencies as `project`, `external` or `standard-library`.
  Path aliases that resolve into the repository stay project dependencies. An `imports.exact`
  component classifies one exact external import identity and is never a source.
- Static facts come from a private collector through public Oxc parser, semantic and resolver
  APIs. Go keeps policy compilation, applicability, canonical verification, finding identity and
  rendering. Capability evidence remains unavailable for TypeScript. A valid Go capability
  declaration may remain in the full shared manifest when no rule selected by an observed TypeScript
  source references it. The full manifest is still compiled and hashed, and Go package/function
  validation belongs to the separate Go invocation. A capability referenced by a rule selected for
  an observed TypeScript source is `invalid-policy` with `adapter-capability-unavailable`, even
  without a dependency edge.

## Selection

Select the adapter with `--adapter typescript` and repeat `--project <file>` for configuration files
relative to the selected root.

- Omitted projects mean the root `tsconfig.json` and its supported references. If there is no root
  `tsconfig.json`, select a project explicitly.
- Explicit projects replace that default and form one normalized union, not separate per-project
  passes. `policy diff` and `guard` apply the same union to each compared root.
- The manifest has no adapter or project field. Do not add one, and do not infer the adapter from
  source extensions or repository layout.

## Supported profile

The profile is narrower than the TypeScript compiler or a runtime module graph.

- Supported module presets are `node16`, `nodenext` and `bundler`, from the effective `module` and
  `moduleResolution` settings. Other resolution modes and conflicting settings are unsupported, not
  guessed.
- Configuration loading follows the selected projects, resolved references, `extends`, aliases,
  conditions and module target resolution. Invalid, unreadable or unresolved configuration is
  non-pass.
- When a selector's effective value is not exposed, inherit only the selected config's direct value
  or the first declaration in a single non-array chain. Multiple or array ancestry requires an
  explicit value or reports an unsupported profile. `null` clears an inherited value.
- The source set follows `files`, `include` and `exclude` plus imported contained first-party
  targets. Wildcard JavaScript needs `allowJs`. JSON is data only when requested and supported.
  Dependency storage is not analyzed as first-party source.
- Sources inherit their importing context unless a selected or referenced context owns the target.
  Identical overlapping owners collapse once. Conflicting owners are incomplete.
- Supported static forms include static imports, side effects, re-exports, import types, literal
  dynamic imports, literal `require` and `import x = require(...)`, canonical `createRequire`
  loaders, substitution-free templates and value-preserving wrappers, and a literal relative file
  URL import.
- Vue support covers authored inline `<script>` and `<script setup>` blocks, including normal,
  setup and dual-script files in either order. Default JavaScript and explicit `js`, `jsx`, `ts`
  and `tsx` raw script languages are parsed as independent Oxc programs in source order. Unknown or
  dynamic script languages, external script `src`, duplicate or excessive blocks, and malformed,
  unterminated or ambiguous block structure produce located unsupported evidence, not zero-import
  success. Reached cross-block `require`, `createRequire`/loader or `URL` references that depend on
  another script block's bindings produce located unsupported evidence instead of guessed globals
  or merged scopes.
- Vue support claims only authored inline-script imports. Template expressions (including literal
  dynamic imports there), styles and CSS imports, custom blocks, preprocessed content, framework
  auto-imports, virtual or query modules and compiler-generated imports are outside the profile.
  Each script keeps its own scope, and Svelte single-file components are not supported.
- Explicit `.vue` targets resolve directly. Extensionless resolution preserves existing
  TypeScript, JavaScript and enabled JSON priority before trying `.vue`. TSConfig path aliases
  remain project dependencies, imported Vue targets are traversed under their importing context,
  and bundler configuration, virtual modules or framework-specific alias discovery are not
  emulated.
- The file URL form is a direct `import(new URL(target, import.meta.url).href)` with an unshadowed,
  unmodified `URL`. A nonliteral target is excluded computed loading: it adds no edge and does not
  make an otherwise complete check incomplete. A literal target must be a plain existing contained
  `./` or `../` path with no `%`, query, fragment, backslash, control characters or leading/trailing
  whitespace. No extension or path-alias fallback applies, other URL spellings are located
  unsupported, missing or escaping literal targets remain incomplete, and this is not a general URL
  or asset loader.
- A leading triple-slash source-reference directive, or configuration that requires automatic
  ambient source discovery, is an unsupported request that makes the result non-pass. Supported
  imports in the same file are still checked.
- Emitted helper or JSX-runtime imports and implicit default libraries are not authored module
  dependencies and do not by themselves make an otherwise complete check incomplete.
- Compilation-only options such as strict type checking, target lowering and import-extension
  validity are not enforced. This is a static source check, not a compiler typecheck or build.
- Computed or arbitrary dynamic loading is outside the profile. Its presence alone does not
  invalidate an otherwise complete check, but a required supported form that fails to parse or
  resolve does.
- This is not a complete runtime graph, not a source sandbox and not a full Vue or Svelte
  single-file component analyzer.

## Policy shape

Adapt these names, paths and kinds to the architecture you were given.

```yaml
apiVersion: valado.soulcodex.link/v1alpha1
components:
  domain:
    paths:
      - src/domain/**
  application:
    paths:
      - src/application/**
  ui:
    paths:
      - src/ui/**
  react:
    imports:
      exact: react
rules:
  - id: domain-is-pure
    from: domain
    allow:
      kinds:
        - standard-library
  - id: application-depends-on-domain
    from: application
    allow:
      components:
        - domain
      kinds:
        - project
        - standard-library
  - id: ui-composes-features
    from: ui
    allow:
      components:
        - application
        - domain
        - react
      kinds:
        - project
        - external
limits:
  max_findings: 100
```

A path component owns the source files matched by its selectors and must declare the rule for them.
Standard-library imports are denied unless listed. `imports.exact` approves only the named external
identity, not its subpaths or the packages it imports. Do not reuse Go fields such as `go.package`
or `go.functions` for TypeScript evidence. Go capability declarations in a shared manifest are
accepted when no rule selected by an observed TypeScript source references them. TypeScript does
not resolve or enforce capabilities. An active selected reference refuses as `invalid-policy` with
`adapter-capability-unavailable`.

## Verify

```sh
valado config check . --adapter typescript
valado check . --adapter typescript
```

Add `--project <file>` for each selected project when the default is not what you want. A
`config check` validates the manifest, adapter compatibility and applicability. It does not evaluate
dependency edges. A `check` evaluates the selected union. A pass covers the selected projects and
the supported static profile, not unsupported loaders, every build configuration or runtime
behavior. The adapter checks each analyzed file's direct edges and follows the required first-party
import closure. It does not claim a complete runtime graph.

## Maintained example

The release's `examples/typescript` fixture is a non-runnable frontend/backend/shared source example
with one narrow Bundler context. It analyzes five source units and six direct edges.
`frontend/board.ts` line 3 imports `backend/service.ts`, while `frontend-boundary` allows only
`same: frontend` and `shared`, so that project edge is denied.
`valado config check . --adapter typescript` passes because the policy is valid and applicable.
`valado check . --adapter typescript` reports one `dependency-not-allowed` violation and exits `1`
with an untruncated summary.

The candidate `valado-relaxed.yaml` adds only `frontend -> backend`. The check then passes with the
same five units and six edges. To repair under the original policy, copy the fixture, remove the
backend import and its use from the copy, and rerun: the original policy passes with five edges.
Never edit the tracked example to obtain a pass.

The independent nested `examples/typescript/issue-board` fixture is a non-runnable TSX role example
with its own selection and policy. It analyzes eleven source units and sixteen direct edges.
`src/components/ui/Badge.tsx` line 1 imports the board-specific `src/hooks/useBoard.ts`, while
`ui-uses-lib-types` allows only `same: ui`, `lib` and `types`, so that project edge is denied.
Config check passes. Check reports one `dependency-not-allowed` violation and exits `1`. Its relaxed
policy adds only `ui -> hooks` and passes with the same counts. A copied repair that removes the
`useBoard` import and its use passes under the original policy with fifteen edges.

Adapt paths, components and rules to the stated architecture instead of copying the example. Each
finding is one resolved direct dependency of one analyzed source file. The adapter also analyzes
required first-party files reached through the supported import closure, but it does not invent a
transitive A-to-C edge. A pass does not prove unanalyzed files, other project selections,
unsupported loaders or runtime behavior, and it never justifies weakening an intended rule.

## Setup and versions

Installed checking needs a compatible prebuilt collector family for the release. It must live
outside every analyzed root, and a missing, incompatible or subject-owned family is non-pass.
Checking never downloads, builds, installs, repairs or falls back during the operation. Supported
users do not need Rust, Cargo, Node, npm or Oxc setup and do not compile anything during
installation or checking.

Contributor verification is separate: it passes explicit prepared core, collector, lock and source
paths to the opt-in integration suite, which builds nothing and must rebuild those inputs before
use. An ordinary development-identity core uses the same family profile admission and hook receipt
binding, and the route must never be described as a user installation. Presence of
`--adapter typescript` does not prove that the installed release ships an available collector
family. Confirm the release and its installation documentation. Otherwise report that TypeScript
coverage is uncertain and do not claim a pass.
