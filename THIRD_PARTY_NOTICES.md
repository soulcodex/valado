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
data-only `ci/release/stage_go_texts.py` requires that exact toolchain and module
identity, preserves the captured absolute module directory, and copies regular
non-symlink, nonempty `LICENSE` and `PATENTS` files before writing destination
output. It does not pin their content digests. The release verifier requires one
regular, nonempty copy of the pair inside every archive, and the normal release
checksum and signature authenticate the distributed bytes. A missing module,
different toolchain, or missing, empty or symlinked text stops the build.

For source attribution, `NOTICE` points to this file. Binary release archives
add the generated dependency texts under `third_party/licenses/` and the staged
Go pair under `third_party/licenses/go/`. The source checkout keeps no
third-party texts. Release packaging stages the shared pair and generates the
per-dependency copies.

## TypeScript family

The TypeScript collector archive is packaged separately from the core Go archives.
The source tree does not track its generated Rust notice text either. Release
preparation runs target-scoped `cargo-about` 0.9.3 with
`collectors/typescript/about.toml` and `about.hbs` against the locked collector
graph. The configuration includes normal and build dependencies, excludes
dev-only edges, ignores the private root, and uses version-independent git
clarifications for missing Oxc-family, resolver and Node built-in module license
texts. Ordinary accepted licenses produce cargo-about's standard license texts.
The generated Markdown is captured as `third_party/notices.md`; generator
warnings at `-L warn` stop preparation.

The packager consumes that prepared Markdown and the selected Rust `1.100.1`
standard-library `COPYRIGHT-library.html` plus supplied license bundle from the
`rust-docs` component, together with the root `LICENSE`, `NOTICE`, and this file.
It verifies the selected channel manifest, `rust-docs` declaration and source
cohort without fetching or executing inputs. New archives carry the
`valado-typescript-build/v2` record whose `noticeSHA256` binds the generated
Markdown. The verifier requires the exact generated-notice and standard-library
member layout, while read-only validation also accepts published build-v1
archives with `third_party/notices.json` and their original per-file hashes.

This is a generated attribution record, not legal sufficiency or exhaustiveness
evidence. The generator selects accepted license alternatives according to the
configured preference order. It does not synthesize missing copyright text, scan
source code for licensing, or claim that every build-only package is linked.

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

### TypeScript collector Rust attribution

The generated `third_party/notices.md` contains cargo-about's selected license
texts. These copyright and authorship attributions come from separate
`COPYING`/`COPYRIGHT` files in the locked collector cache and are preserved here
because they are not part of those selected license texts:

- `siphasher`: `Copyright 2012-2016 The Rust Project Developers.` and
  `Copyright 2016-2026 Frank Denis.`
- `utf8_iter` and `utf_types`: `Copyright Mozilla Foundation`.
- `rustix`:
  ``Copyrights in the `rustix` project are retained by their contributors.``
  Some files include code derived from Rust's `libstd`; see source comments for
  details.
- `linux-raw-sys`:
  ``Copyrights in the `linux-raw-sys` project are retained by their contributors.``
  Some files include code derived from Rust's `libstd`; see source comments for
  details.
- `utf8_iter`'s `Utf8CharIndices` is adapted from the Rust standard library
  `CharIndices` at revision `ab32548539ec38a939c1b58599249f3b54130026`; see
  <https://thanks.rust-lang.org> for Rust authorship information.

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
