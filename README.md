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

The website and documentation are planned at
[valado.soulcodex.link](https://valado.soulcodex.link) and
[docs.valado.soulcodex.link](https://docs.valado.soulcodex.link). Neither
endpoint is verified public yet.

Valado is an advisory dependency-boundary CLI. A language-independent policy
core compiles a declared policy for components and their allowed dependencies.
Language-specific adapters analyze source against that policy. The repository
includes a Go adapter, which analyzes direct imports in the selected local Go
build context without network resolution. It does not analyze transitive
dependencies.

The Go adapter requires a local Go toolchain. A nonempty repository also needs
a root `go.mod` or `go.work`; an empty repository is accepted without one.
Dependencies must already be present locally because analysis does not download
modules.

A run reports `pass`, `violation`, `incomplete`, or `invalid-policy`. Valado
does not enforce policy or modify source.

## About the name

In Galician, *valado* is a low wall or fence that encloses or marks out a space
([Real Academia Galega](https://academia.gal/dicionario/-/termo/valado)). The
[Portal das Palabras](https://portaldaspalabras.gal/lexico/palabra-do-dia/valado/)
traces it to Latin *vallātus*, "protection" or "defense".

A declared policy draws a similar line: it states which direct imports each
component may use. Valado reports direct imports that fall outside that line.
It does not infer architecture or enforce the policy.

## Install

There is no published binary or package yet. From a checkout with Go 1.27.4:

```sh
go install ./cmd/valado
```

Make sure the Go binary directory (`go env GOBIN`, or `$(go env GOPATH)/bin`)
is on your `PATH`. For a checkout-local binary, use
`go build -o bin/valado ./cmd/valado` instead.

The version-tagged installer and Homebrew formula are not published yet. The
installer command below works only after the first release and its assets are
public.

<!-- x-release-please-start-version -->
```sh
curl -fsSL https://raw.githubusercontent.com/soulcodex/valado/v0.1.0/install.sh | bash
```
<!-- x-release-please-end -->

The default installer verifies the selected archive against the release
`SHA256SUMS`, which detects corruption but does not authenticate the publisher.
For signature verification, download and inspect the script, then run
`sh install.sh --strict-signature`. The script and its pinned key are part of
the trust root.

After the tap and release assets are public, install with
`brew install soulcodex/tap/valado`.

Check the installed version with `valado --version`.

## Quick start

Create a starter policy, then validate and check it:

```sh
valado init .
valado config check .
valado check .
```

An empty repository with the starter policy passes both commands. Add components
and rules to `valado.yaml` to describe dependency boundaries.

The [CLI reference](website/documentation/src/content/docs/reference/cli.md)
covers commands, exit status, and the canonical JSON result contract. The
[policy reference](website/documentation/src/content/docs/reference/policy.md)
covers manifest fields, selectors, contexts, capabilities, exceptions, and the
schema pin. The [Go example](examples/go/README.md) is a runnable repository with
one deliberate violation, and the
[documentation index](website/documentation/src/content/docs/index.mdx) links the
guides.

## Development

Run `go vet ./...` and `go test ./...`. Concurrency changes also require
`go test -race ./...`. Markdown changes must pass `rumdl check .` and
`rumdl fmt --check .`. See [Go style and guides](docs/dev/CODE_STYLE_AND_GUIDES.md)
and the [CI and release process](docs/dev/CI_AND_RELEASE.md).

## License

Valado is licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE)
for the terms and [NOTICE](NOTICE) for the project copyright notice.

[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) identifies the third-party
components in release binaries, records their known copyright attribution, and
describes the generated release notice bundle. The source tree does not vendor
third-party texts. The release build stages the canonical Go LICENSE and PATENTS
pair from the pinned golang.org/x/mod module, verifies their SHA-256 digests, and
generates the other upstream texts per target for inclusion with each binary.
