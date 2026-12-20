# Valado repository guidance

Valado is an advisory dependency-boundary CLI with a language-independent policy core and adapter
contract. It checks developer-declared architectural boundaries and reports findings. The CLI is
implemented in Go. Language support is adapter-specific. Do not present the product as only a Go
library.

## Context router

Read this router first. Load the rows matching the task, then follow any narrower router. Do not
preload every referenced guide. Repository contributor guidance stays under `docs/dev/`. Website
agent guidance stays under `website/docs/`. Neither is public website content.

| When the task affects | Read before changing it |
| --- | --- |
| Anything under `website/`, including website engineering guidance | [Website router](website/AGENTS.md). |
| Product behavior or capability claims, including CLI flags, installation, policy, adapters and results | [Code and website alignment](#code-and-website-alignment), the affected CLI contract, and the [website router](website/AGENTS.md). |
| Adapter support, language selection or private facts integration | [Adapter entrypoint](docs/adapters/README.md), then its boundary/support route. |
| Rust collector source, tests, build or profile | [TypeScript collector router](collectors/typescript/AGENTS.md). |
| Go ownership, composition, dependency direction, or cross-layer contracts | [CLI architecture](docs/dev/architecture.md). |
| Go implementation, tests, errors, composition, or required checks | [Go style and guides](docs/dev/code-style-and-guides.md), plus CLI architecture for affected boundaries. |
| Policy syntax or semantics | [Policy reference](website/documentation/src/content/docs/reference/policy.md), the normative schema, and the relevant implementation contract. |
| CLI commands, result envelopes, findings, or exit behavior | [CLI and result reference](website/documentation/src/content/docs/reference/cli.md) and CLI architecture. |
| Managed hook enrollment, receipt compatibility, launcher or staged replay | [Local hooks](docs/dev/local-hooks.md) and [guard contract](docs/dev/policy-guard.md). |
| CI, release publication, or release verification | [CI and release](docs/dev/ci-and-release.md) and [release verification](docs/dev/release-verification.md). |
| Performance budgets, benchmarks, or verifier resource limits | [Performance](docs/dev/performance.md) and the affected CLI contracts. |

## Code and website alignment

Every product change must assess its impact on the marketing and documentation websites. Update
affected claims, commands, examples, reference material and all supported translations in the same
pull request. Record a concrete reason when either website needs no change. The implementation and
normative schema at the declared source revision determine product truth. Preserve the approved
visual identity and layout while correcting copy that no longer matches that truth.

Keep development and released behavior explicit. Resolve `main` to a full commit SHA for each
validation or deployment. Release inputs require an immutable versioned tag, its verified commit SHA
and verified artifact checksums. Never consume floating aliases such as `latest`, retarget a release
tag, or treat a version-shaped tag as proof of immutability. Marketing and documentation describe
the agreed product contract in its steady state. Keep rollout status, pending work and validation
receipts outside durable website content and foundation guides. Verify runtime and acquisition
claims before public onboarding. A website build is not runtime evidence. Deploying a website
does not authorize core changes, release publication or opening Access.

## Filesystem naming

Use lowercase kebab-case for project-owned file and directory names. Preserve language-native
Go, Rust and Python names, tool-discovered names such as `AGENTS.md`, `README.md`, `SKILL.md`,
`DESIGN.md` and `PRODUCT.md`, and established public fixture, media and release paths. Keep
programming symbols in their language's normal casing.

## CLI invariants

- `cmd/di` is the sole composition root.
- Domain code imports no application, adapter, Cobra, YAML, JSON Schema, Go parser, or `go/packages`
  types.
- Application code depends on domain values and the ports it owns, never on a concrete adapter.
- Adapters translate external types at their boundary. Raw external types do not cross inward.
