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
  <a href="https://valado.soulcodex.link">Website</a> 🌐 ·
  <a href="https://docs.valado.soulcodex.link">Documentation</a> 📚
</p>
<!-- markdownlint-enable MD033 -->

Valado checks developer-declared architectural boundaries through declarative
fitness functions. It reports direct dependencies that cross a declared boundary
and leaves enforcement to your CI or repository protection.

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
curl -fsSL https://raw.githubusercontent.com/soulcodex/valado/v0.2.4/install.sh | bash
```
<!-- x-release-please-end -->

Or install with Homebrew:

```sh
brew install soulcodex/tap/valado
```

The installer checks the selected archive against the release `SHA256SUMS`, which
detects corruption but does not authenticate the publisher. For signature
verification, download and inspect the script, then run
`sh install.sh --strict-signature`. The script and pinned key are the trust root.
Source-checkout builds are in [CONTRIBUTING.md](CONTRIBUTING.md).

## Quick start

Create a starter policy, then validate and check it:

```sh
valado init .
valado config check .
valado check .
```

An empty repository passes both commands after `init`. Add components and rules to `valado.yaml`.

## Documentation

- [CLI reference](website/documentation/src/content/docs/reference/cli.md) and
  [policy reference](website/documentation/src/content/docs/reference/policy.md).
- [Adapters](docs/adapters/README.md), [examples](examples/go/README.md) and
  [contributing](CONTRIBUTING.md).

## About the name

In Galician, *valado* is a low wall or fence that encloses or marks out a space
([Real Academia Galega](https://academia.gal/dicionario/-/termo/valado)).
[Portal das Palabras](https://portaldaspalabras.gal/lexico/palabra-do-dia/valado/)
traces it to Latin *vallātus*, "protection" or "defense".

## License

Valado is licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE)
for the terms, [NOTICE](NOTICE) for the copyright notice, and
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) for third-party attribution.
