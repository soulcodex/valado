# internal

Read `docs/dev/ARCHITECTURE.md` and `docs/dev/CODE_STYLE_AND_GUIDES.md` before changing an adapter,
use case, port, or domain contract.

## Local invariants

- `internal/domain`: domain packages import no application, adapter, Cobra, YAML, JSON Schema, Go
  parser, or `go/packages` types. Policy and analysis values that cross a boundary are defined here.
- `internal/application`: application packages depend on domain values and the small ports they own.
  They never import a concrete adapter or an external representation that an adapter must translate.
- `internal/adapters`: each adapter translates external types at its boundary and exposes only typed
  domain or port values inward. Cobra, YAML, JSON Schema, `go/packages`, and other third-party types
  stay inside the adapter.
