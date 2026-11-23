# Valado repository guidance

Valado is an advisory Go dependency-boundary CLI. Route Go changes through the two project guides
before editing:

- Architecture, ownership, and boundaries: `docs/dev/ARCHITECTURE.md`
- Go composition, typed boundaries, errors, and test evidence: `docs/dev/CODE_STYLE_AND_GUIDES.md`

## Local invariants

- `cmd/di` is the sole composition root.
- Domain code imports no application, adapter, Cobra, YAML, JSON Schema, Go parser, or `go/packages`
  types.
- Application code depends on domain values and the ports it owns, never on a concrete adapter.
- Adapters translate external types at their boundary; raw external types do not cross inward.
