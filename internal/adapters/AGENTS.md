# internal/adapters

Read `docs/dev/ARCHITECTURE.md` and `docs/dev/CODE_STYLE_AND_GUIDES.md` before changing an adapter.

Local invariant: each adapter translates external types at its boundary and exposes only typed domain or port values inward. Cobra, YAML, JSON Schema, `go/packages`, and other third-party types stay inside the adapter.
