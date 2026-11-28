<!-- markdownlint-disable MD033 -->
<h1 align="center">
  <img src="docs/assets/valado-pet.png"
       alt="Hedgehog mascot holding a small dependency diagram"
       width="160">
  <img src="docs/assets/valado-name.png"
       alt="Valado wordmark in brown lettering with green accents"
       width="360">
</h1>

<p align="center">
  <a href="go.mod"><img
    src="https://img.shields.io/badge/Go-1.27.4-00ADD8"
    alt="Go 1.27.4"></a>
  <a href="LICENSE"><img
    src="https://img.shields.io/badge/License-Apache--2.0-blue"
    alt="License: Apache-2.0"></a>
  <a href="https://academia.gal/dicionario/-/termo/valado"><img
    src="https://img.shields.io/badge/Galicia-Galego-2E7D32"
    alt="Galicia | Galego"></a>
</p>
<!-- markdownlint-enable MD033 -->

Valado is an advisory Go dependency-boundary CLI. It compiles a declared
dependency policy, analyzes direct Go dependencies without network resolution,
and reports `pass`, `violation`, `incomplete`, or `invalid-policy`. It reports
results. It does not enforce policy or modify source.

The v1 product has a language-independent policy core and a Go adapter. It
analyzes direct imports in the selected local Go build context, not transitive
dependencies.

## About the name

In Galician, *valado* is a low wall or fence that encloses or marks out a space
([Real Academia Galega](https://academia.gal/dicionario/-/termo/valado)). The
[Portal das Palabras](https://portaldaspalabras.gal/lexico/palabra-do-dia/valado/)
traces it to Latin *vallātus*, "protection" or "defense".

A declared policy draws a similar line: it states which direct imports each
component may use. Valado reports direct imports that fall outside that line.
It does not infer architecture or enforce the policy.

## Install

Install with Go 1.27.4:

```sh
go install ./cmd/valado
```

Make sure the Go binary directory (`go env GOBIN`, or `$(go env GOPATH)/bin`)
is on your `PATH`. For a checkout-local binary, use
`go build -o bin/valado ./cmd/valado` instead.

## Quick start

Create a starter policy in a repository, then validate and check it:

```sh
valado init .
valado config check .
valado check .
```

An empty repository with the starter policy passes both commands. Add components and rules to
`valado.yaml` to describe dependency boundaries. The
[policy reference](website/documentation/src/content/docs/reference/policy.md) covers the manifest
fields, selectors, contexts, capabilities, exceptions, and the exact schema pin.

For a complete runnable repository with a deliberate violation, see the
[Go example](examples/go/README.md).

## Commands

| Command | Purpose |
| --- | --- |
| `valado init [root] [--config <file>]` | Create a starter policy without overwriting an existing path. |
| `valado config check [root] [--config <file>]` | Validate the policy and adapter applicability without judging ordinary edges. |
| `valado check [root] [--config <file>]` | Evaluate direct dependency permissions. |
| `valado explain <finding-id> [root] [--config <file>]` | Replay the full analysis and explain one stable finding. |
| `valado policy diff <base-root> <candidate-root>` | Compare two validated semantic policies. |

`config check`, `check`, `explain`, and `policy diff` accept `--format text` or
`--format json`. `text` is the default. `policy diff` also accepts
`--base-config` and `--candidate-config`.

JSON is the machine contract: RFC 8785 canonical JSON, one trailing newline. Text is for people and
is not a stable interface. Exit `0` means the command completed successfully: a policy pass, a
completed policy comparison, or a created starter file. Exit `1` means a completed non-pass policy
result. Exit `2` means invalid invocation or a CLI-level failure. See the
[CLI and result reference](website/documentation/src/content/docs/reference/cli.md) for root
resolution, result fields, and exact tested output.

## Documentation

- [Policy reference](website/documentation/src/content/docs/reference/policy.md)
- [CLI and result reference](website/documentation/src/content/docs/reference/cli.md)
- [Go example](examples/go/README.md)
- [Documentation index](website/documentation/src/content/docs/index.mdx)
- [Architecture](docs/dev/ARCHITECTURE.md) and
  [Go style and guides](docs/dev/CODE_STYLE_AND_GUIDES.md) for contributors
- [CI and release process](docs/dev/CI_AND_RELEASE.md) for validation and
  version pull requests

## License

Valado is licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE)
for the terms and [NOTICE](NOTICE) for the project copyright notice.

[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) identifies the third-party
components in release binaries, records their known copyright attribution, and
describes the generated release notice bundle. The source tree tracks the
canonical Go LICENSE and PATENTS pair. The other upstream texts are generated
per target by the local GoReleaser configuration and included with each binary.

The mascot (`docs/assets/valado-pet.png`) and wordmark
(`docs/assets/valado-name.png`) were generated with ChatGPT for the project
owner and are included under the same Apache-2.0 terms, to the extent the owner
can grant those rights. No exclusivity or copyright guarantee is made.
