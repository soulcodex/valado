# Go policy resource

Use this resource with the language-independent guidance in `SKILL.md`, and only when the installed
Valado release documents a Go adapter. The v1alpha1 schema and the release's policy reference remain
authoritative. This page maps those contracts to Go evidence and shows one correctly shaped policy.

## Go evidence

- The adapter analyzes direct imports in packages selected from the repository root's `go.mod` or
  `go.work`, including test variants.
- A Go package is one logical source unit. A package at the selected root is `.`, while other
  path selectors match repository-relative package directories.
- Path components own first-party packages. An `imports.exact` component names one exact external
  import path and only classifies targets. It is never a source component.
- Project dependencies resolve to packages matching a declared path component. External
  dependencies need a matching `imports.exact` component.
- Local replacements and workspaces are used only when contained by the selected root.
- Analysis is offline. A local Go toolchain and the selected build context's dependencies must
  already be available. Valado does not download modules or toolchains.

## Policy shape

Adapt these names and paths to the architecture you were given.

```yaml
apiVersion: valado.soulcodex.link/v1alpha1
components:
  domain:
    paths:
      - internal/domain
  application:
    paths:
      - internal/application
  infrastructure:
    paths:
      - internal/infrastructure
  utilities:
    paths:
      - internal/utilities
  postgres-driver:
    imports:
      exact: github.com/jackc/pgx/v5
capabilities:
  domain-utility-functions:
    target: utilities
    go:
      package: example.com/service/internal/utilities
      functions:
        - IsAlphaNumeric
        - Milliseconds
    reason: Domain value normalization uses two shared helpers.
    owner: platform-team
    reference: ARCH-123
rules:
  - id: domain-is-pure
    from: domain
    allow:
      components:
        - same: domain
      capabilities:
        - domain-utility-functions
      kinds:
        - project
        - standard-library
  - id: application-depends-on-domain
    from: application
    allow:
      components:
        - domain
      kinds:
        - project
        - standard-library
  - id: infrastructure-adapts
    from: infrastructure
    allow:
      components:
        - domain
        - application
        - postgres-driver
      kinds:
        - project
        - external
        - standard-library
  - id: utilities-is-pure
    from: utilities
    allow:
      components:
        - same: utilities
      kinds:
        - project
        - standard-library
limits:
  max_findings: 100
```

`same: domain` permits only packages in the source component when `project` is included in `kinds`.
It does not permit platform or other components. `imports.exact` approves only the named pgx v5
import, not its subpackages or transitive dependencies. Standard-library imports are denied unless
`standard-library` is listed. Every path component that owns source needs a rule.

The capability is deliberately narrow: `domain` may call only the two named functions from the
utilities package, not import the utilities package generally, and the utilities target is not also
allowed as a component. Use a capability only when the architecture justifies that exact use. Do
not use one to avoid an intended boundary. Capabilities require an existing path component target,
one exact package selected from it, and exported package-level function names. Types, methods,
variables, constants, wildcards, and imports are not supported members. A source unit that
references any other member of the capability package is denied. Do not also allow the capability
target component through `components` or `"*"`. That shadowing is invalid policy. `config check`
verifies package identity, target membership, and member existence.

## Verify

```sh
valado config check .
valado check .
```

`config check` validates the manifest, adapter compatibility, applicability, and capability
declarations. It reports `pass`, `incomplete`, or `invalid-policy`, never `violation`, and does not
evaluate dependency edges. `check` evaluates direct imports and reports a violation when a verified
edge is denied. Treat a pass as evidence only for the selected build context.

## Explicit limits

- Only direct imports are analyzed. Transitive dependencies are not.
- A nonempty repository without a root `go.mod` or `go.work` returns `root-module-missing` as
  `incomplete`, including a repository whose source is not Go.
- Analysis covers packages selected from the current build context and test variants. A pass does
  not prove every OS, architecture, or build-tag combination.
- cgo imports produce incomplete evidence.
- The adapter does not fetch modules or toolchains, so missing local dependencies remain incomplete.
- A package at the root is `.`, not an implicit allow.
- The empty-repository exception accepts only empty directories, the selected policy file, and root
  Git metadata. Other entries and symlinks fail closed.

## Maintained example

The release's `examples/go` module intentionally violates its primary policy:
`internal/domain/order.go` imports `internal/platform`, while `domain-is-pure` lists only
`same: domain` and the `standard-library` kind, so the platform project dependency is denied.
`valado config check` passes because the policy is valid. `valado check` reports one
`dependency-not-allowed` violation and exits `1`. That expected violation demonstrates the
boundary. It is not a defect to suppress.

Adapt paths, allow targets, and kinds to the developer's stated architecture instead of copying the
example. A policy that happens to pass does not prove coverage of unanalyzed packages, other build
contexts, or transitive dependencies, and it never justifies weakening an intended rule.
