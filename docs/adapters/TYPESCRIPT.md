# TypeScript support

The TypeScript adapter supplies static source facts to Valado's language-independent policy core.
Go keeps policy compilation, applicability, canonical verification, finding identity and result
rendering. Use this page with the installed release's policy and CLI references; the selector does
not by itself prove that a release ships a compatible native collector.

## Evidence and ownership

- Each analyzed TypeScript, TSX, declaration or allowed JavaScript source file is one source unit.
  Component `paths` selectors match repository-relative logical source paths; a project dependency
  target is the resolved logical source path of the imported file.
- The adapter reports direct module dependencies as `project`, `external` or `standard-library`
  edges. A path alias that resolves into the repository remains a project edge and needs the same
  permission as a relative import.
- The private native collector uses public Oxc parser, semantic and resolver APIs. It does not
  evaluate policy. Go admits its protocol and profile identity, validates the complete bounded
  evidence, and rechecks observed inputs before completing canonical records.
- Capability evidence is unavailable for this adapter. A policy that declares capabilities is
  invalid for TypeScript checking; do not add capability blocks to a TypeScript policy.

## Selection

`--adapter typescript` selects the adapter for `check`, `config check`, `explain`, `policy diff`,
`guard` and `hooks setup`. Repeatable `--project <file>` selects configuration files relative to the
selected root.

- Omitted projects use the root `tsconfig.json` and its supported project references. If the root
  has no `tsconfig.json`, select a project explicitly.
- Explicit projects replace that default and form one normalized union. They are not checked as
  separate per-project passes.
- `policy diff` and `guard` apply the same union independently to the base and candidate roots.
- Projects must stay repository-relative and contained. Guard's Go-only context flags are rejected
  in this mode.

Selection is a command input; the policy manifest has no adapter or project field. Do not add fields
that the schema does not define.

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
  contained first-party targets. Wildcard JavaScript sources require effective `allowJs`; JSON is
  data only when requested and supported. Dependency storage is not walked as first-party source.
- Sources inherit their importing context unless a selected or referenced context owns the target.
  Overlapping owners with identical relevant source and resolver settings collapse once;
  conflicting owners are incomplete, not an arbitrary first or last choice.
- Supported static forms include static imports, side effects, re-exports, TypeScript import types
  and literal dynamic imports; literal `require` and `import x = require(...)`; canonical
  `createRequire` loaders with semantic binding; substitution-free templates and value-preserving
  wrappers; and a literal relative file URL import.
- The file URL form is exactly a direct `import(new URL(relativeLiteral, import.meta.url).href)`
  with an unshadowed, unmodified `URL` reference. The target must be a plain existing contained `./`
  or `../` file path with no `%`, query, fragment, backslash, control characters or leading/trailing
  whitespace. It is not sent through extension aliases or path aliases, and other URL spellings are
  located unsupported. This is not a general URL or asset loader.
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
- This is not a complete runtime graph, not an operating-system source sandbox and not a Vue or
  Svelte single-file-component analyzer.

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
`config check` validates the manifest, adapter compatibility and applicability; it does not evaluate
dependency edges. A `check` evaluates the selected union. A pass covers the selected projects and
the supported static profile, not every build configuration, unsupported loader or transitive
dependency.

## Setup and versions

Installed checking selects one version-matched native collector family from the core executable's
installation route. The family carries its own profile metadata and must live outside every analyzed
repository root. A missing, incompatible or subject-owned family is a non-pass result. Checking
never downloads, builds, installs, repairs or falls back to another collector during the operation.

Supported users acquire the compatible prebuilt collector family with their release and do not
install Rust, Cargo, Node, npm or Oxc, or compile anything during installation or checking.
Availability is defined by the release's installation instructions; do not infer it from this page
or from the presence of `--adapter typescript`.

Contributor verification passes explicit prepared core, collector, lock and source paths to the
opt-in integration suite, which builds nothing, and must rebuild those inputs before use. An
ordinary development-identity core uses the same family profile admission and hook receipt binding
as an installed core. See the [collector build and integration
contract](../dev/COLLECTORS.md) and [local quality setup](../dev/LOCAL_QUALITY_SETUP.md).

Treat every result as advisory evidence. Valado does not modify source, enforce policy or configure
repository protection.
