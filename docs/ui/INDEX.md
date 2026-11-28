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
| [CI and release process](../dev/CI_AND_RELEASE.md) | Maintainers, release owners | Validation jobs, release-please draft/tag flow, signed bundle gates, publish and retry limits. | `.github/workflows/`; `release-please-config.json`; `.release-please-manifest.json`; `.github/release/verify.py`. |
| [Release build and verification](../dev/RELEASE_VERIFICATION.md) | Maintainers, release operators, offline recipients | GoReleaser OSS 2.20.3 release and snapshot packaging for four targets, go-licenses v2.0.1 notice generation, staged and verified Go texts, root-level archive and SHA256SUMS contract, detached signature, verifier gates, trust boundary. | [`.goreleaser.yaml`](../../.goreleaser.yaml); [`go.mod`](../../go.mod); [`LICENSE`](../../LICENSE); [`NOTICE`](../../NOTICE); [`THIRD_PARTY_NOTICES.md`](../../THIRD_PARTY_NOTICES.md); [`scripts/release/stage-go-texts.sh`](../../scripts/release/stage-go-texts.sh); [CI and release process](../dev/CI_AND_RELEASE.md); `.github/release/verify.py`; `release/public.asc`. |

## Evidence

The user-facing examples are exercised with `valado config check`,
`valado check`, `valado explain`, and `valado policy diff` by the CLI black-box
tests and the example smoke checks in
[CI and release process](../dev/CI_AND_RELEASE.md). The runnable repository and
expected outcomes are in [`examples/go/README.md`](../../examples/go/README.md). The schema shape is
checked by `config check` and `policy diff` through the embedded schema and
semantic compiler. Markdown is checked and formatted with the repository's
pinned rumdl configuration.
