# Valado Go style and guides

These rules are specific to Valado. Use ordinary Go style for everything they do not cover.

## Errors and context

- Domain and application failures MUST be classified explicitly. The composition or CLI adapter maps
  them to a policy state or invocation exit. Inner packages MUST NOT call `os.Exit`, print user
  output, or decide a process status.
- Errors MUST be wrapped once with `%w` and context that names the failed operation. Callers that
  branch MUST use `errors.Is` or `errors.As`.
- User-facing error text MUST remain safe for text and JSON output: no absolute local paths,
  environment values, raw parser dumps, or accepted-edge traces.
- Functions that perform I/O, process execution, or analysis MUST accept `context.Context` as their
  first parameter and propagate cancellation and deadlines. They MUST NOT detach from the caller's
  context or launch unbounded work.

## Globals and initialization

- Production packages MUST NOT use mutable package-level state for configuration, clients, caches,
  counters, or test seams. State MUST be owned by a constructed value and passed explicitly.
- Package-level constants and immutable lookup tables MAY be used.
- `init` MUST NOT perform I/O, construct clients, read the environment, register global state, or
  set policy defaults. Prefer an explicit constructor invoked by `cmd/di`.

## Imports and ownership

- Use explicit layer-and-responsibility aliases when a short import name hides its owner or purpose.
  Examples include `applicationpolicy`, `applicationanalysis`, `domainpolicy` and `domainanalysis`.
  Prefer these to generic qualifiers such as `port` or `applicationport`.
- Apply naming corrections to the files in the current change. Keep repository-wide import migration
  and automated lint enforcement separate.
- Organize packages by role and responsibility. A shared architectural label such as `port` does not
  justify grouping unrelated contracts. Import aliases do not replace cohesive package boundaries.

## Interfaces

- An interface belongs to the package that consumes it. Application packages own their ports.
  Adapter packages own their concrete implementations.
- Interfaces MUST stay small and contain only methods the consumer calls.
- Do NOT define an interface for a single implementation, to mirror a third-party API, or as a
  test-only seam. Test through the public boundary or a real local fixture instead.

## Evidence and tests

- For every behavior change, first make the smallest public-boundary test or fixture fail for the
  intended reason, then implement to green, then refactor while it remains green. Commit the
  behavior and its evidence together.
- Each functional slice MUST record a compact contract/evidence matrix: observable boundary,
  invariant or use case, credible mutation, evidence layer, and red case.
- Prefer evidence at the observable boundary: CLI JSON/text result and exit status, policy fixture
  acceptance or rejection, verified analysis stream, and emitted analysis records. Formatting,
  config parsing, and schema-byte shape are static gates, not behavioral proof.
- After writing or materially changing a test, compare its assertions with the subject's actual
  responsibility. Name the protected rule or credible consumer/safety regression, the realistic
  change that would break that rule, and why this layer provides distinct protection. Improve or
  remove self-derived expectations, source-shape checks, private choreography and duplicate coverage
  that survive loss of the behavior they claim to protect. Controlled mutation is useful when risk
  or uncertainty warrants it, not a mandatory programme or per-test comment/receipt requirement.
- Tests MUST be deterministic and hermetic. Go analysis evidence MUST use contained local modules
  and MUST NOT require network resolution or undeclared host state.
- Do NOT add mocks, ports, wrappers, build tags, or exported hooks solely to test an implementation
  detail. Test-only abstractions MUST NOT ship.
- A test MUST be changed only when its contract changes or is retired, and only after replacement
  evidence proves the new contract. Do not update goldens blindly or keep obsolete assertions green.

## File size

Go source and test files MUST stay at or below 300 physical lines, including comments and blank
lines. `.golangci.yml` enforces this through `revive`'s `file-length-limit` rule with no exceptions.
Split by responsibility. Do not compress code, disable the rule or add exceptions for new or
growing files.

## Required checks

Once Go code exists, a functional slice MUST pass its focused package tests and the shared
`scripts/check-go.sh` entry point. That script runs tracked Go formatting, CLI build, vet,
GolangCI-Lint config verify/run, production deadcode, tests, race tests and the example smoke
checks. Production deadcode covers darwin and linux amd64/arm64 and MUST report no unreachable
production functions. Concurrency, cancellation, and bounded-queue changes MUST also pass race
tests. These checks complement behavioral evidence. They do not replace it. Use the direct commands
and pinned tool versions in [local quality setup](LOCAL_QUALITY_SETUP.md).

The pinned deadcode binary is installed with `go install` into ignored local tool state by
`scripts/setup.sh --install` and is not shipped.

GolangCI-Lint is an externally installed development and CI binary under the approved GPL-3.0
boundary. It MUST remain outside `go.mod`, `go.sum`, Go tool directives, `vendor/`, the repository,
containers, and release artifacts.

The Markdown linter and formatter is externally installed rumdl, a required local/CI prerequisite.
Its required version, formatting flow and direct check commands are in
[local quality setup](LOCAL_QUALITY_SETUP.md#required-tools) and
[direct commands](LOCAL_QUALITY_SETUP.md#direct-commands). Format authored Markdown locally, then
verify the committed result with those direct commands.
