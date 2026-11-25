# Valado

Valado is an advisory Go dependency-boundary CLI. It compiles a declared
dependency policy, analyzes direct Go dependencies without network resolution,
and reports `pass`, `violation`, `incomplete`, or `invalid-policy`. It reports;
it does not enforce policy or modify source.

The v1 product has a language-independent policy core and a Go adapter. It
analyzes direct imports in the selected local Go build context, not transitive
dependencies.

![Valado mascot](docs/assets/valado-pet.png)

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

An empty repository with the starter policy passes both commands. Add components
and rules to `valado.yaml` to describe dependency boundaries. The
[policy reference](docs/policy-reference.md) covers the manifest fields,
selectors, contexts, capabilities, exceptions, and the exact schema pin.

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
`--format json`; `text` is the default. `policy diff` also accepts
`--base-config` and `--candidate-config`.

JSON is the machine contract: RFC 8785 canonical JSON, one trailing newline.
Text is for people and is not a stable interface. Exit `0` means the command
completed successfully: a policy pass, a completed policy comparison, or a
created starter file. Exit `1` means a completed non-pass policy result; exit
`2` means invalid invocation or a CLI-level failure. See the
[CLI and result reference](docs/cli-reference.md) for root resolution, result
fields, and exact tested output.

## Documentation

- [Policy reference](docs/policy-reference.md)
- [CLI and result reference](docs/cli-reference.md)
- [Go example](examples/go/README.md)
- [Documentation index](docs/ui/INDEX.md)
- [Architecture](docs/dev/ARCHITECTURE.md) and
  [Go style and guides](docs/dev/CODE_STYLE_AND_GUIDES.md) for contributors
- [CI and release process](docs/dev/CI_AND_RELEASE.md) for validation and
  version pull requests

## License

Valado is licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE).

The `docs/assets/valado-pet.png` asset is part of this repository and is licensed
under the same Apache-2.0 terms.
