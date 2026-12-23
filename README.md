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
  <img src="docs/assets/go.svg"
       alt="" height="16"> Go ·
  <img src="docs/assets/typescript.svg"
       alt="" height="16"> JavaScript / TypeScript ·
  <img src="docs/assets/python.svg"
       alt="" height="16"> Python ⏳
</p>

<p align="center">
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

## Get started

<!-- markdownlint-disable MD033 -->
<details>
<summary>1. Install Valado</summary>
<!-- markdownlint-enable MD033 -->

### Go

Install with cURL + Bash:

<!-- x-release-please-start-version -->
```sh
curl -fsSL https://raw.githubusercontent.com/soulcodex/valado/v0.3.2/install.sh | bash
```
<!-- x-release-please-end -->

Or install with Homebrew:

```sh
brew install soulcodex/tap/valado
```

### JavaScript / TypeScript with Vue scripts

Install with cURL + Bash (requires `gpg`):

<!-- x-release-please-start-version -->
```sh
curl -fsSL https://raw.githubusercontent.com/soulcodex/valado/v0.3.2/install.sh | bash -s -- --adapter typescript
```
<!-- x-release-please-end -->

Or install with Homebrew:

```sh
brew install soulcodex/tap/valado-typescript
```

</details>

<!-- markdownlint-disable MD033 -->
<details>
<summary>2. Set up your agent</summary>
<!-- markdownlint-enable MD033 -->

The optional `valado-policy` [skill](skills/valado-policy/SKILL.md) is authoring guidance that
helps your coding agent create and review policy and interpret findings. It does not install Valado
or an analysis adapter. The setup steps above install those. You own the architectural intent. See
the [agent setup guide](website/documentation/src/content/docs/guides/agent-skill.mdx) for details.

Run this command from your project. It requires Node.js 22.20+ with `npx` and installs at project
scope by default. Select or confirm your agent if prompted:

<!-- x-release-please-start-version -->
```sh
npx skills add soulcodex/valado@v0.3.2 --skill valado-policy
```
<!-- x-release-please-end -->

Confirm that `valado-policy` appears among your agent's skills in that project.

</details>

<!-- markdownlint-disable MD033 -->
<details>
<summary>3. Draft and review your first policy</summary>
<!-- markdownlint-enable MD033 -->

With the optional skill from step 2, ask your coding agent to draft the policy:

```text
Use the valado-policy skill to draft an initial valado.yaml. Inspect this
repository and confirm the intended architectural boundaries with me before
writing policy. Run valado config check . and valado check . with the adapter
and required options for this project. Report findings and any incomplete
analysis. Do not weaken policy to make a check pass.
```

Review proposed policy changes as architectural decisions.

To start manually, run `valado init .`, then edit `valado.yaml` to declare your
components and rules before validating and checking. Go is the default adapter.
Validate and check with the adapter for your project. For Go:

```sh
valado config check .
valado check .
```

For TypeScript:

```sh
valado config check . --adapter typescript
valado check . --adapter typescript
```

The TypeScript checks use the root `tsconfig.json` by default. Use repeatable
`--project` for other supported configurations. See
[TypeScript support](docs/adapters/TYPESCRIPT.md) for profile and context details.

</details>

The installer checks the selected archive against the release `SHA256SUMS`, which
detects corruption but does not authenticate the publisher. For signature
verification, download and inspect the script, then run
`sh install.sh --strict-signature`. The script and pinned key are the trust root.
Source-checkout builds are in [CONTRIBUTING.md](CONTRIBUTING.md).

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
