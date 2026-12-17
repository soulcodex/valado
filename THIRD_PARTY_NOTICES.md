# Third-party notices

Valado is licensed under the Apache License, Version 2.0. The Valado copyright
notice is in [`NOTICE`](NOTICE). The project license terms are in
[`LICENSE`](LICENSE). This file records third-party attribution and the known
limits of the release-time notice bundle. The Valado copyright notice does not
apply to the third-party components below. Each keeps its own copyright and
license, and the project notice and license do not change those upstream terms.
This is an attribution record, not legal advice.

## Source tree and release packaging

The source tree tracks `LICENSE`, `NOTICE`, and this file. It does not track any
third-party license texts. The per-dependency copies required recurring manual
reconciliation, so release packaging generates them per target. The shared Go
texts are staged from the `golang.org/x/mod` module selected by `go.mod` at
release time.

The committed `.goreleaser.yaml` is the authoritative local packaging
configuration. It builds the four targets and emits four target archives plus
`SHA256SUMS`. Signing, announcement, and publication are disabled. Per-target
generation writes notices under GoReleaser's `dist` output and runs
`go-licenses/v2@v2.0.1` offline for each actual target closure. It is written
for GoReleaser 2.20.3 and go-licenses v2.0.1. It does not enforce either
binary's version, so the operator must supply those pins on `PATH`. Both tools
are release-only: they are not in `go.mod`, `vendor/`, images, or release
binaries.

The generator covers module-level license and NOTICE files only. It does not
emit the Go runtime and standard library LICENSE and PATENTS, the
`golang.org/x/*` PATENTS files, or copyright notices that appear only in
compiled source headers. The release bundle therefore adds the staged Go pair
and the curated attribution below. No release archive has been published from
this configuration.

Before GoReleaser runs, the release workflow captures the `golang.org/x/mod`
module metadata selected through `go.mod` and the Go 1.27.4 identity. The
data-only `.github/support/release/stage_go_texts.py` copies `LICENSE` and
`PATENTS` only after checking their exact SHA-256 digests. The release verifier
checks the same digests inside every archive. `go.mod` owns module version
selection, and the pinned content digests own text admission. A missing module,
a different toolchain, or changed bytes stops the build.

For source attribution, `NOTICE` points to this file. Binary release archives
add the generated dependency texts under `third_party/licenses/` and the staged
Go pair under `third_party/licenses/go/`. The source checkout keeps no
third-party texts. Release packaging stages the shared pair and generates the
per-dependency copies.

## TypeScript family

The TypeScript collector archive is packaged separately from the core Go archives.
The source tree does not track its supplier texts either. Release packaging
traverses the frozen offline Cargo resolve graph from the private collector
root, includes normal and build/proc-macro inputs, excludes dev-only edges, and
stages every supplied top-level license, COPYING, NOTICE, COPYRIGHT, PATENTS,
and UNLICENSE text from each reached trusted cache package.

A reached package with no real text fails closed unless an explicit reviewed
omission mapping names its exact package version, declared license, repository,
supplied bytes, and digest. The current pinned Oxc VCS texts
`oxc-LICENSE`, `oxc-resolver-LICENSE`, and
`nodejs-built-in-modules-LICENSE` are prepared as external release data, not
tracked files. The archive also includes the pinned
Rust `1.100.1` standard-library `COPYRIGHT-library.html` and supplied license
bundle from the `rust-docs` component, plus the root `LICENSE`, `NOTICE`, and
this file. `third_party/notices.json` records package identity, declared license
expression, reached roles and features, archive text paths, and digests.

This is a closed attribution inventory of supplied texts. It does not choose an
SPDX OR branch, synthesize missing copyright text, scan source code for
licensing, claim that every build-only package is linked, or claim complete
legal coverage. A changed supplier, commit, or text requires a new reviewed
release input.

## Components in the release build

The four targets link nine third-party modules, the Go runtime and standard
library, and Go-vendored `golang.org/x/net/dns/dnsmessage`. The exact module
versions are the ones pinned in `go.mod` and recorded in each binary's build
information. This supplement does not duplicate them.

| Component | License | Release bundle |
| --- | --- | --- |
| `github.com/gowebpki/jcs` | Apache-2.0 | Generated module LICENSE |
| `github.com/santhosh-tekuri/jsonschema/v6` | Apache-2.0 | Generated module LICENSE |
| `github.com/spf13/cobra` | Apache-2.0 | Generated module LICENSE |
| `github.com/spf13/pflag` | BSD-3-Clause | Generated module LICENSE |
| `go.yaml.in/yaml/v3` | MIT and Apache-2.0, file-scoped | Generated module LICENSE and NOTICE |
| `golang.org/x/mod`, `x/sync`, `x/text`, `x/tools` | BSD-3-Clause | Generated module LICENSE. PATENTS from the shared Go pair |
| Go runtime, standard library, and vendored `x/net/dns/dnsmessage` | BSD-3-Clause | Staged Go LICENSE and PATENTS |

For the currently resolved module graph, every `golang.org/x/*` LICENSE and
PATENTS file is byte-identical to the shared Go texts staged from
`golang.org/x/mod`. The staged pair is therefore the canonical copy in each
archive. The generated per-target module LICENSE copies remain for direct
attribution.

The Go source tree vendors `golang.org/x/net/dns/dnsmessage`. It is not the
separate `golang.org/x/net` module version present in the module graph.

## Known copyright attribution

The generated module files carry the copyright lines present in each module's
LICENSE or NOTICE. Some attribution appears only in compiled source headers and
is not emitted by the generator. The bundle must preserve the following known
attribution:

- jcs: `Copyright 2021-2026 Bret Jordan & Benedikt Thoma, All rights reserved.`
  and `Copyright 2006-2019 WebPKI.org (http://webpki.org).`
- cobra: `Copyright 2013-2023 The Cobra Authors`.
- pflag: the LICENSE carries `Copyright (c) 2012 Alex Ogier` and
  `Copyright (c) 2012 The Go Authors`. Compiled headers also carry 2009, 2010,
  and 2012 Go Authors notices.
- yaml/v3: MIT files carry 2006-2010 and 2006-2011 Kirill Simonov. Apache-2.0
  files carry 2011-2019 Canonical Ltd. The NOTICE carries 2011-2016 Canonical
  Ltd.
- x/mod, x/sync, x/text, x/tools, and Go: the LICENSE carries `Copyright 2009
  The Go Authors`. Compiled source headers carry later years.
- jsonschema/v6: no separate copyright line appears in the pinned module's
  LICENSE or compiled Go sources.

### go.yaml.in/yaml/v3 file scope

The module is not offered as a choice between MIT and Apache-2.0. Its LICENSE
assigns specific files to each:

- MIT: `apic.go`, `emitterc.go`, `parserc.go`, `readerc.go`, `scannerc.go`,
  `writerc.go`, `yamlh.go`, and `yamlprivateh.go`.
- Apache-2.0: `decode.go`, `encode.go`, `resolve.go`, `sorter.go`, and
  `yaml.go`.

All thirteen files are compiled into Valado. The generated module LICENSE
contains the full MIT text. The repository `LICENSE` contains the Apache-2.0
terms. The generated YAML NOTICE supplies the upstream attribution notice.

## Release boundaries

- The `valado-typescript` family is built and admitted per target. Local
  evidence for one host does not qualify the other declared targets, their
  runner images, linkage, or strip properties. Those remain release-readiness
  gates.
- `github.com/inconshreveable/mousetrap` is a Windows-only Cobra dependency. It
  is in the module graph but not in the four target closures or release
  binaries.
- `github.com/yuin/goldmark` is acquired separately for the benchmark corpus. It
  is not vendored, linked, or included in release artifacts.
- `golangci-lint` is an external GPL-3.0 development and CI tool. It is not in
  the module graph, vendor tree, images, or release artifacts.
- The demonstration GIF has not been supplied. Review its rights, fonts, music,
  recordings, and embedded third-party material when it is added.
- An SBOM, vulnerability reports, and a contribution policy are optional
  practices, not conditions of the Apache-2.0, MIT, or BSD licenses.

## Provenance

- Source: Git history shows one author. The owner reports no known external
  human contributors and no copied third-party project source other than the
  dependencies above. These are owner-provided facts, not an independent audit
  or warranty of title.

## Scope

This file does not assert that every obligation in every jurisdiction is
satisfied or that Valado is non-infringing. Report or correct a missing notice
before publishing.
