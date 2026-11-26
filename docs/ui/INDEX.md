# Documentation index

Static index of the Markdown documents in this repository. All links are
repository-relative; this index does not describe a generated or hosted site.

| Document | Audience | Scope | Source evidence |
| --- | --- | --- | --- |
| [README](../../README.md) | CLI users | Product summary, install, commands, license. | `README.md`; command behavior from `internal/adapters/cli/cobra/command.go`. |
| [Policy reference](../policy-reference.md) | Policy authors | v1alpha1 manifest fields, selectors, rules, contexts, capabilities, exceptions, limits, Go adapter scope. | [`schemas/valado.schema.json`](../../schemas/valado.schema.json); `internal/domain/policy/model.go`; `internal/adapters/manifest/compile.go`. |
| [CLI and result reference](../cli-reference.md) | CLI users, CI and script authors | Root/config resolution, exit status, text and canonical JSON contracts, worked example. | `internal/adapters/cli/cobra/command.go`; `internal/adapters/output/json/render.go`; `internal/adapters/output/text/render.go`. |
| [Go example](../../examples/go/README.md) | CLI users | Offline runnable module with a deliberate violation, explanation, and policy diff. | [`examples/go/valado.yaml`](../../examples/go/valado.yaml); [`examples/go/go.mod`](../../examples/go/go.mod); smoke commands in the document. |
| [Performance benchmark](../dev/PERFORMANCE.md) | Maintainers, release owners | Pinned corpus identity, offline correctness gates, cold/warm measurements, queue and RSS limits. | [`benchmarks/corpus.yaml`](../../benchmarks/corpus.yaml); `internal/application/analysis/verifier.go`; `internal/application/analysis/verify_test.go`. |
| [Architecture](../dev/ARCHITECTURE.md) | Contributors | Ownership, dependency direction, and public result contracts. | [`AGENTS.md`](../../AGENTS.md); package boundaries under `internal/`. |
| [Go style and guides](../dev/CODE_STYLE_AND_GUIDES.md) | Contributors | Go composition, errors, evidence, and required local checks. | [`AGENTS.md`](../../AGENTS.md); `.golangci.yml`; `.rumdl.toml`. |
| [CI and release process](../dev/CI_AND_RELEASE.md) | Maintainers, release owners | Validation jobs, release pull request identity, schema URL updates, release limits. | `.github/workflows/`; `release-please-config.json`; `.release-please-manifest.json`. |

## Evidence commands

The user-facing examples were checked with the built CLI in the isolated
`examples/go` root:

```sh
go build -o bin/valado ./cmd/valado
cd examples/go
GOPROXY=off GOTOOLCHAIN=local ../../bin/valado config check .
GOPROXY=off GOTOOLCHAIN=local ../../bin/valado check .
GOPROXY=off GOTOOLCHAIN=local ../../bin/valado explain f1_23792170f929c9173c8ea2eee39ad23ba48b6b0930f35ffc8e52ba03a53ed68e .
GOPROXY=off GOTOOLCHAIN=local ../../bin/valado policy diff . . \
  --base-config valado.yaml --candidate-config valado-relaxed.yaml
```

The schema shape is checked by `config check` and `policy diff` through the
embedded schema and semantic compiler. Markdown is checked and formatted with
the repository's pinned rumdl configuration.
