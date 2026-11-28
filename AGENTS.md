# Valado repository guidance

Valado checks developer-declared architectural boundaries and reports findings. The CLI is
implemented in Go. Language support is adapter-specific. Preserve the language-independent policy
core and do not present the product as only a Go library.

## Context router

Read this router first. Load the rows matching the task, then follow any narrower router. Do not
preload every referenced guide. Repository contributor guidance stays under `docs/dev/`. Website
agent guidance stays under `website/docs/`. Neither is public website content.

| When the task affects | Read before changing it |
| --- | --- |
| Anything under `website/`, including website engineering guidance | [Website router](website/AGENTS.md). |
| Go ownership, composition, dependency direction, or cross-layer contracts | [CLI architecture](docs/dev/ARCHITECTURE.md). |
| Go implementation, tests, errors, composition, or required checks | [Go style and guides](docs/dev/CODE_STYLE_AND_GUIDES.md), plus CLI architecture for affected boundaries. |
| Policy syntax or semantics | [Policy reference](website/documentation/src/content/docs/reference/policy.md), the normative schema, and the relevant implementation contract. |
| CLI commands, result envelopes, findings, or exit behavior | [CLI and result reference](website/documentation/src/content/docs/reference/cli.md) and CLI architecture. |
| CI, release publication, or release verification | [CI and release](docs/dev/CI_AND_RELEASE.md) and [release verification](docs/dev/RELEASE_VERIFICATION.md). |
| Performance budgets, benchmarks, or verifier resource limits | [Performance](docs/dev/PERFORMANCE.md) and the affected CLI contracts. |

## CLI invariants

- `cmd/di` is the sole composition root.
- Domain code imports no application, adapter, Cobra, YAML, JSON Schema, Go parser, or `go/packages`
  types.
- Application code depends on domain values and the ports it owns, never on a concrete adapter.
- Adapters translate external types at their boundary. Raw external types do not cross inward.
