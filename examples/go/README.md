# Go example

This module is a small repository with one deliberate dependency-boundary
violation. It has no external module dependencies, so analysis after the Valado
binary is built does not use the network.

```text
examples/go
├── go.mod
├── valado.yaml                  # primary policy
├── valado-relaxed.yaml          # candidate policy for `policy diff`
└── internal
    ├── domain                   # imports platform, which the primary policy denies
    ├── infrastructure           # imports domain, which the primary policy allows
    └── platform                 # imports the standard library
```

## Run

From the repository root, build the CLI:

```sh
go build -o bin/valado ./cmd/valado
```

Then run the example with an explicit root:

```sh
cd examples/go
../../bin/valado config check .
../../bin/valado check .
```

`config check` passes. `check` reports one `dependency-not-allowed` violation
and exits `1`. The violation is intentional: `internal/domain/order.go` imports
`internal/platform`, while the `domain-is-pure` rule allows only `same: domain`
and standard-library imports.

Explain the reported finding by copying its `f1_...` ID:

```sh
../../bin/valado explain f1_23792170f929c9173c8ea2eee39ad23ba48b6b0930f35ffc8e52ba03a53ed68e .
```

The explanation reports `decision: denied`, the `domain-is-pure` rule, source
`internal/domain`, and target `internal/platform`.

The candidate policy allows `domain` to use `platform`:

```sh
../../bin/valado check . --config valado-relaxed.yaml
../../bin/valado policy diff . . --base-config valado.yaml \
  --candidate-config valado-relaxed.yaml
```

The relaxed check passes. The diff completes with `equivalent: false` and two
changes: the added `platform` allow target and the added `project` kind. The
diff exits `0` because both policies validated and the comparison completed.

All example outputs use repository-relative paths and no host-specific state. See the
[CLI and result reference](../../website/documentation/src/content/docs/reference/cli.md) for the
full field contract and exact output fixtures.

## Offline check

The example module has an empty dependency graph. After the Valado binary exists,
the documented commands can run with network-backed Go settings disabled:

```sh
cd examples/go
GOPROXY=off GOTOOLCHAIN=local go test ./...
GOPROXY=off GOTOOLCHAIN=local ../../bin/valado check .
```
