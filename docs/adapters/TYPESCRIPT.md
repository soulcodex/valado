# TypeScript support

The TypeScript adapter supplies static source facts to Valado's language-independent policy core.
Go keeps policy compilation, applicability, canonical verification, finding identity and result
rendering. Use this page with the installed release's policy and CLI references. The selector does
not by itself prove that a release ships a compatible TypeScript collector.

## Evidence and ownership

- Each analyzed TypeScript, TSX, declaration, allowed JavaScript or Vue single-file component
  source file is one source unit. Component `paths` selectors match repository-relative logical
  source paths. A project dependency target is the resolved logical source path of the imported
  file. A Vue file keeps one full-file hash and original-file occurrence locations across its
  scripts.
- The adapter reports direct module dependencies as `project`, `external` or `standard-library`
  edges. A path alias that resolves into the repository remains a project edge and needs the same
  permission as a relative import.
- Capability resolution is unavailable for this adapter. A shared manifest may declare Go
  capabilities that no rule applying to observed TypeScript source units references, such as
  capabilities referenced only by Go source rules. Those declarations are dormant for TypeScript
  and remain unverified by it. A rule applying to an observed TypeScript source unit that
  references a capability is `invalid-policy` with `adapter-capability-unavailable`, even without
  a matching dependency edge. TypeScript does not enforce declared capabilities.

Collector protocol, admission and input recheck boundaries are owned by
[adapter ownership](ARCHITECTURE.md#private-typescript-component).

## Selection

`--adapter typescript` selects TypeScript for `check`, `config check`, `explain`, `policy diff`,
`guard` and `hooks setup`. See [adapter selection](README.md#select-an-adapter) for shared selection
rules. If the root has no `tsconfig.json`, select a project explicitly. Explicit projects must stay
repository-relative and contained, and Guard's Go-only context flags are rejected in this mode. The
policy manifest has no adapter or project field.

## Supported source profile

The supported profile is deliberately narrower than the TypeScript compiler or a runtime module
graph.

- Configuration is loaded through the selected projects with their resolved references, `extends`,
  path aliases, conditions and module target resolution. Unreadable or invalid configuration,
  unresolved ancestry and missing, cut or cyclic references are non-pass.
- When the configuration reader does not expose a selector's effective value, inheritance is
  bounded: use the selected config's direct value or the first declaration in a single non-array
  chain. A needed selector inherited only through multiple or array ancestry requires an explicit
  value or reports an unsupported profile. `null` clears an inherited value.
- Supported module presets are `node16`, `nodenext` and `bundler`, selected by the effective
  `module` and `moduleResolution` settings and the documented spellings. Other resolution modes,
  conflicting combinations and unknown overrides are unsupported, not guessed.
- The source set follows the selected `files`, `include` and `exclude` patterns plus imported
  contained first-party targets. Wildcard JavaScript sources require effective `allowJs`. JSON is
  data only when requested and supported. Dependency storage is not walked as first-party source.
- Sources inherit their importing context unless a selected or referenced context owns the target.
  Overlapping owners with identical relevant source and resolver settings collapse once.
  Conflicting owners are incomplete, not an arbitrary first or last choice.
- Supported static forms include static imports, side effects, re-exports, TypeScript import types,
  literal dynamic imports, literal `require` and `import x = require(...)`, canonical
  `createRequire` loaders with semantic binding, substitution-free templates and value-preserving
  wrappers, and a literal relative file URL import.
- Vue support covers authored inline `<script>` and `<script setup>` blocks, including normal,
  setup and dual-script files in either order. Default JavaScript and explicit `js`, `jsx`, `ts`
  and `tsx` raw script languages are parsed as independent Oxc programs in source order. Valado
  recognizes only the top-level structural envelope and supported script attributes. Unknown or
  dynamic script languages, external script `src`, duplicate or excessive blocks, and malformed,
  unterminated or ambiguous block structure produce located unsupported evidence, not zero-import
  success. Reached cross-block `require`, `createRequire`/loader or `URL` references that depend on
  another script block's bindings produce located unsupported evidence instead of guessed globals
  or merged scopes.
- Vue support claims only authored inline-script imports. Template expressions (including literal
  dynamic imports there), styles and CSS imports, custom blocks, preprocessed content, framework
  auto-imports, virtual or query modules and compiler-generated imports are outside the profile.
  Svelte single-file components are not supported.
- Explicit `.vue` targets resolve directly. Extensionless resolution preserves existing
  TypeScript, JavaScript and enabled JSON priority before trying `.vue`. TSConfig path aliases
  remain project dependencies, imported Vue targets are traversed under their importing context,
  and bundler configuration, virtual modules or framework-specific alias discovery are not
  emulated.
- The file URL form is a direct `import(new URL(target, import.meta.url).href)` with an unshadowed,
  unmodified `URL` reference. A nonliteral target is excluded computed loading: it adds no edge and
  does not make an otherwise complete check incomplete. A literal target must be a plain existing
  contained `./` or `../` file path with no `%`, query, fragment, backslash, control characters or
  leading/trailing whitespace. It is not sent through extension aliases or path aliases. Other URL
  spellings are located unsupported, and a missing or escaping literal target remains incomplete.
  This is not a general URL or asset loader.
- A leading triple-slash source-reference directive, or configuration that requires automatic
  ambient source discovery, is an unsupported request, not an ordinary import: report located
  unsupported evidence or an unsupported profile and treat the result as non-pass. Supported
  imports elsewhere in the same file are still checked.
- Emitted helper or JSX-runtime imports and implicit default libraries are not authored module
  dependencies. Their absence from the facts does not by itself make an otherwise complete check
  incomplete.
- Compilation-only options such as strict type checking, target lowering and import-extension
  validity are not enforced. This is a static source check, not a compiler typecheck or build.
- Computed or arbitrary dynamic module loading is outside the profile. Its presence alone does not
  invalidate an otherwise complete static check, but a required supported form that fails to parse
  or resolve does.
- This is not a complete runtime graph, not an operating-system source sandbox and not a full Vue
  or Svelte single-file-component analyzer.

## Policy shape

Adapt names, paths and kinds to the architecture you were given.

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

`imports.exact` components classify one exact external import identity and are never source
components. Standard-library imports are denied unless `standard-library` is listed. Every path
component that owns source needs a rule. Do not reuse Go fields such as `go.package` or
`go.functions`, and do not add an `analysis.adapter` field.

## Verify

```sh
valado config check . --adapter typescript
valado check . --adapter typescript
```

Add `--project <file>` for each selected project when the default is not what you want. A
`config check` validates the manifest, adapter compatibility and applicability. It does not evaluate
dependency edges. A `check` evaluates the selected union. A pass covers the selected projects and
the supported static profile, not every build configuration, unsupported loader or transitive
dependency.

## Setup and versions

Installed checking selects the collector family from the core executable's installation route:
Homebrew `libexec` or `$XDG_DATA_HOME/valado/tools/typescript/oxc-static` (falling back to
`$HOME/.local/share`). The family lives outside every analyzed repository root, carries stable
profile kind `oxc-static`, and must match the released core identity and collector `buildID` from
the same release cohort. Older profile directories such as `oxc-static-v2` are left untouched and
are not discovered, migrated or repaired. A missing, incompatible or subject-owned family is a
non-pass result. Checking never downloads, builds, installs, repairs or falls back to another
collector during the operation.

Supported users acquire the compatible prebuilt collector family with their release and do not
install Rust, Cargo, Node, npm or Oxc, or compile anything during installation or checking.
Availability is defined by the release's installation instructions. Do not infer it from this page
or from the presence of `--adapter typescript`.

Contributor preparation and prepared-suite checks are in the
[collector build and integration contract](../dev/COLLECTORS.md) and
[local quality setup](../dev/LOCAL_QUALITY_SETUP.md).

Treat every result as advisory evidence. Valado does not modify source, enforce policy or configure
repository protection.
