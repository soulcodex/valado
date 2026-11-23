# internal/domain

Read `docs/dev/ARCHITECTURE.md` and `docs/dev/CODE_STYLE_AND_GUIDES.md` before changing a domain
contract.

Local invariant: domain packages import no application, adapter, Cobra, YAML, JSON Schema, Go
parser, or `go/packages` types. Policy and analysis values that cross a boundary are defined here.
