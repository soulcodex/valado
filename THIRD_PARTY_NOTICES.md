# Third-party notices

Valado is licensed under the Apache License, Version 2.0. The Valado copyright
notice is in [`NOTICE`](NOTICE); the project license terms are in
[`LICENSE`](LICENSE). This file records third-party attribution and the known
limits of the release-time notice bundle. The Valado copyright notice does not
apply to the third-party components below; each keeps its own copyright and
license, and the project notice and license do not change those upstream terms.
This is an attribution record, not legal advice.

## Source tree and release packaging

The source tree tracks `LICENSE`, `NOTICE`, this file, and the two canonical Go
texts at `third_party/licenses/golang/go-1.27.4/`. It does not track the
per-dependency copies. Those copies required recurring manual reconciliation,
so release packaging generates them per target instead.

The committed `.goreleaser.yaml` is the authoritative local packaging
configuration. It builds the four targets and emits four target archives plus
`SHA256SUMS`; signing, announcement, and publication are disabled. Per-target
generation writes notices under GoReleaser's `dist` output and runs
`go-licenses/v2@v2.0.1` offline for each actual target closure. It is written
for GoReleaser 2.20.3 and go-licenses v2.0.1; it does not enforce either
binary's version, so the operator must supply those pins on `PATH`. Both tools
are release-only: they are not in `go.mod`, `vendor/`, images, or release
binaries.

The generator covers module-level license and NOTICE files only. It does not
emit the Go runtime and standard library LICENSE and PATENTS, the
`golang.org/x/*` PATENTS files, or copyright notices that appear only in
compiled source headers. The release bundle therefore adds the tracked Go pair
and the curated attribution below. No release archive has been published from
this configuration.

For source attribution, `NOTICE` points to this file. Binary release archives
add the generated dependency texts under `third_party/licenses/` and the
tracked Go pair under `third_party/licenses/go/`. The source checkout keeps only
the two Go texts, not the generated per-dependency copies.

## Components in the release build

The four targets link nine third-party modules, the Go runtime and standard
library, and Go-vendored `golang.org/x/net/dns/dnsmessage`. The exact module
versions are the ones pinned in `go.mod` and recorded in each binary's build
information; this supplement does not duplicate them.

| Component | License | Release bundle |
| --- | --- | --- |
| `github.com/gowebpki/jcs` | Apache-2.0 | Generated module LICENSE |
| `github.com/santhosh-tekuri/jsonschema/v6` | Apache-2.0 | Generated module LICENSE |
| `github.com/spf13/cobra` | Apache-2.0 | Generated module LICENSE |
| `github.com/spf13/pflag` | BSD-3-Clause | Generated module LICENSE |
| `go.yaml.in/yaml/v3` | MIT and Apache-2.0, file-scoped | Generated module LICENSE and NOTICE |
| `golang.org/x/mod`, `x/sync`, `x/text`, `x/tools` | BSD-3-Clause | Generated module LICENSE; PATENTS from the shared Go pair |
| Go runtime, standard library, and vendored `x/net/dns/dnsmessage` | BSD-3-Clause | Tracked Go LICENSE and PATENTS |

For the current pinned versions, every `golang.org/x/*` LICENSE and PATENTS
file is byte-identical to the tracked Go pair. The shared pair is therefore the
canonical copy in each archive; the generated per-target module LICENSE copies
remain for direct attribution.

The Go source tree vendors `golang.org/x/net/dns/dnsmessage`; it is not the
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
  `Copyright (c) 2012 The Go Authors`; compiled headers also carry 2009, 2010,
  and 2012 Go Authors notices.
- yaml/v3: MIT files carry 2006-2010 and 2006-2011 Kirill Simonov; Apache-2.0
  files carry 2011-2019 Canonical Ltd; the NOTICE carries 2011-2016 Canonical
  Ltd.
- x/mod, x/sync, x/text, x/tools, and Go: the LICENSE carries `Copyright 2009
  The Go Authors`; compiled source headers carry later years.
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
contains the full MIT text; the repository `LICENSE` contains the Apache-2.0
terms. The generated YAML NOTICE supplies the upstream attribution notice.

## Release boundaries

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
- Artwork: the mascot and wordmark were generated with ChatGPT for the project
  owner, with no image inputs the owner lacked permission to use, and are
  included under Apache-2.0 to the extent the owner can grant those rights.
  `README.md` records the same statement. No originality, copyrightability,
  exclusivity, or non-infringement guarantee is made.

## Scope

This file does not assert that every obligation in every jurisdiction is
satisfied or that Valado is non-infringing. Report or correct a missing notice
before publishing.
