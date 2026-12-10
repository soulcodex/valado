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
  <img src="docs/assets/galicia-flag.svg"
       alt="Civil flag of Galicia: white field with a blue diagonal band"
       width="30" height="20">
</p>

<p align="center">
  <a href="https://valado.soulcodex.link">Website</a> ·
  <a href="https://docs.valado.soulcodex.link">Documentation</a>
</p>
<!-- markdownlint-enable MD033 -->

Valado checks developer-declared architectural boundaries through declarative
fitness functions. A Go-owned, language-independent policy core evaluates
components and their allowed direct dependencies. Language-specific adapters
translate source into the dependency facts that core checks. Go analysis runs in
process against direct imports in the selected local build context without
network resolution. TypeScript analysis reads static source facts from a
separately prepared native collector built on public Oxc parser and resolver
APIs. Go reports direct imports for each selected package; TypeScript follows
the required source and import closure and reports each required file's direct
imports. Neither adapter invents a transitive A-to-C edge from a chain of direct
dependencies. The [adapter documentation](docs/adapters/README.md) records
support and scope for the release you install.

A run reports `pass`, `violation`, `incomplete`, or `invalid-policy`. Valado
does not enforce policy or modify source. A required CI check or repository
protection supplies enforcement.

<!-- markdownlint-disable MD033 -->
<p align="center">
  <a href="docs/assets/valado-policy-story.mp4">
    <img src="docs/assets/valado-policy-story.gif"
         alt="Valado compares changed policy permissions before the agent repairs Badge."
         width="640">
  </a>
  <br>
  <sub>Illustrated example · <a href="docs/assets/valado-policy-story.mp4">Pause and replay</a></sub>
</p>
<!-- markdownlint-enable MD033 -->

## Install

Install with the version-pinned installer:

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

Or install with Homebrew:

```sh
brew install soulcodex/tap/valado
```

To build from a checkout with Go 1.27.4:

```sh
go install ./cmd/valado
```

Make sure the Go binary directory (`go env GOBIN`, or `$(go env GOPATH)/bin`)
is on your `PATH`. For a checkout-local binary, use
`go build -o bin/valado ./cmd/valado` instead.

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
schema pin. The [adapter documentation](docs/adapters/README.md) and
[TypeScript support](docs/adapters/TYPESCRIPT.md) describe language scope and
selection.

The [Go example](examples/go/README.md) is a runnable repository with one
deliberate violation. The [TypeScript examples](examples/typescript/README.md)
are architectural source examples, including a nested issue-board boundary, and
are not runnable applications. The [change guard](docs/dev/POLICY_GUARD.md) and
[trusted GitHub Action](docs/dev/GITHUB_ACTION.md) guides cover strict
policy-change review and CI checking. The
[packaged policy skill](skills/valado-policy/SKILL.md) routes coding agents
through the same workflow.

## Development

Run `go vet ./...` and `go test ./...`. Concurrency changes also require
`go test -race ./...`. Markdown changes must pass `rumdl check .` and
`rumdl fmt --check .`. See [Go style and guides](docs/dev/CODE_STYLE_AND_GUIDES.md)
and the [CI and release process](docs/dev/CI_AND_RELEASE.md). Native TypeScript
collector work additionally follows the
[native collector build contract](docs/dev/native-collector/BUILD.md) and
[local quality setup](docs/dev/LOCAL_QUALITY_SETUP.md). Ordinary Go work needs
no Rust.

## About the name

In Galician, *valado* is a low wall or fence that encloses or marks out a space
([Real Academia Galega](https://academia.gal/dicionario/-/termo/valado)). The
[Portal das Palabras](https://portaldaspalabras.gal/lexico/palabra-do-dia/valado/)
traces it to Latin *vallātus*, "protection" or "defense".

A declared policy draws a similar line: it states which direct imports each
component may use. Valado reports direct imports that fall outside that line.
It does not infer architecture or enforce the policy.

## License

Valado is licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE)
for the terms and [NOTICE](NOTICE) for the project copyright notice.

[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) identifies the third-party
components in release binaries, records their known copyright attribution, and
describes the generated release notice bundle. The source tree does not vendor
third-party texts. The release build stages the canonical Go LICENSE and PATENTS
pair from the pinned golang.org/x/mod module, verifies their SHA-256 digests, and
generates the other upstream texts per target for inclusion with each binary.
