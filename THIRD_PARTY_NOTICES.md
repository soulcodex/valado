# Third-party notices

Valado is licensed under the Apache License, Version 2.0. The Valado copyright
notice is in `NOTICE`; the project license terms are in `LICENSE`.

This file records the third-party components compiled into the v0.1.0 build
targets: `darwin/amd64`, `darwin/arm64`, `linux/amd64`, and `linux/arm64`.
Upstream license, NOTICE, and patent-grant files are copied verbatim under
`third_party/licenses/`. Those copies, not this summary, are the authoritative
texts shipped with Valado.

## Project notice and upstream ownership

`Copyright 2026 soulcodex` applies to Valado's original source, documentation,
and artwork to the extent the owner can grant those rights. It does not apply to
the components below. Each component keeps its own copyright notice and license.
Nothing in `NOTICE` or the Valado license changes those upstream terms.

## Components in the release binaries

| Component | Version | License | Copied files |
| --- | --- | --- | --- |
| `github.com/gowebpki/jcs` | v1.0.2 | Apache-2.0 | [`LICENSE`](third_party/licenses/github.com/gowebpki/jcs/LICENSE) |
| `github.com/santhosh-tekuri/jsonschema/v6` | v6.0.3 | Apache-2.0 | [`LICENSE`](third_party/licenses/github.com/santhosh-tekuri/jsonschema/v6/LICENSE) |
| `github.com/spf13/cobra` | v1.10.2 | Apache-2.0 | [`LICENSE.txt`](third_party/licenses/github.com/spf13/cobra/LICENSE.txt) |
| `github.com/spf13/pflag` | v1.0.9 | BSD-3-Clause | [`LICENSE`](third_party/licenses/github.com/spf13/pflag/LICENSE) |
| `go.yaml.in/yaml/v3` | v3.0.6 | MIT and Apache-2.0, file-scoped | [`LICENSE`](third_party/licenses/go.yaml.in/yaml/v3/LICENSE), [`NOTICE`](third_party/licenses/go.yaml.in/yaml/v3/NOTICE) |
| `golang.org/x/mod` | v0.43.0 | BSD-3-Clause with Go patent grant | [`LICENSE`](third_party/licenses/golang.org/x/mod/LICENSE), [`PATENTS`](third_party/licenses/golang.org/x/mod/PATENTS) |
| `golang.org/x/sync` | v0.25.0 | BSD-3-Clause with Go patent grant | [`LICENSE`](third_party/licenses/golang.org/x/sync/LICENSE), [`PATENTS`](third_party/licenses/golang.org/x/sync/PATENTS) |
| `golang.org/x/text` | v0.44.0 | BSD-3-Clause with Go patent grant | [`LICENSE`](third_party/licenses/golang.org/x/text/LICENSE), [`PATENTS`](third_party/licenses/golang.org/x/text/PATENTS) |
| `golang.org/x/tools` | v0.53.0 | BSD-3-Clause with Go patent grant | [`LICENSE`](third_party/licenses/golang.org/x/tools/LICENSE), [`PATENTS`](third_party/licenses/golang.org/x/tools/PATENTS) |
| Go runtime and standard library | 1.27.4 | BSD-3-Clause with Go patent grant | [`LICENSE`](third_party/licenses/golang/go-1.27.4/LICENSE), [`PATENTS`](third_party/licenses/golang/go-1.27.4/PATENTS) |
| Go-vendored `golang.org/x/net/dns/dnsmessage` | Go 1.27.4 source tree | BSD-3-Clause with Go patent grant | Same [`LICENSE`](third_party/licenses/golang/go-1.27.4/LICENSE) and [`PATENTS`](third_party/licenses/golang/go-1.27.4/PATENTS) |

The Go source tree vendors `golang.org/x/net/dns/dnsmessage`; it is not the
separate `golang.org/x/net` module version present in the module graph. The
vendored `LICENSE` and `PATENTS` are byte-identical to the Go distribution
files copied above.

Upstream copyright notices preserved by these copies include:

- jcs: Copyright 2021-2026 Bret Jordan & Benedikt Thoma; Copyright 2006-2019
  WebPKI.org, from the compiled source headers.
- jsonschema/v6: no separate copyright line is stated in the pinned module's
  LICENSE or compiled Go sources.
- cobra: Copyright 2013-2023 The Cobra Authors, from the compiled source
  headers.
- pflag: Copyright (c) 2012 Alex Ogier and Copyright (c) 2012 The Go Authors in
  the LICENSE; compiled source headers also carry 2009-2012 Go Authors notices.
- yaml/v3: Copyright (c) 2006-2010 and 2006-2011 Kirill Simonov for the MIT
  files and Copyright (c) 2011-2019 Canonical Ltd for the Apache-2.0 files. The
  NOTICE states Copyright 2011-2016 Canonical Ltd.
- x/mod, x/sync, x/text, x/tools, and Go: Copyright 2009 The Go Authors in the
  LICENSE, with later years in compiled source headers.

### go.yaml.in/yaml/v3 file scope

The YAML module is not offered as a choice between MIT and Apache-2.0. Its
LICENSE assigns specific files to each license:

- MIT: `apic.go`, `emitterc.go`, `parserc.go`, `readerc.go`, `scannerc.go`,
  `writerc.go`, `yamlh.go`, and `yamlprivateh.go`.
- Apache-2.0: `decode.go`, `encode.go`, `resolve.go`, `sorter.go`, and `yaml.go`.

All thirteen files are compiled into Valado. The full MIT text is in the copied
module LICENSE. The complete numbered Apache-2.0 terms are in the repository
root `LICENSE`, which is the copy of that license included with Valado. The
upstream NOTICE is copied separately because Apache-2.0 section 4(d) requires
its attribution notices to accompany the distribution.

### Embedded JSON Schema meta-schemas

The jsonschema/v6 package embeds its pinned `metaschemas/` tree. The module
distribution contains no separate license or NOTICE file for those files; its
Apache-2.0 LICENSE is the only license text in the pinned module. That exact
LICENSE is copied above.

## Verification basis

At base commit `bd2808336ea2e01c6701c7705196de25e59161b1`, offline
`go list -deps` for all four targets reported these nine Go modules, plus the Go
runtime, standard library, and vendored `x/net/dns/dnsmessage`. Four
`CGO_ENABLED=0` builds produced `go version -m` output listing the same nine
modules at the same versions. Offline `go mod verify` reported all modules
verified.

The build checks used `GOTOOLCHAIN=local`, `GOPROXY=off`,
`GOFLAGS=-mod=readonly`, and `GOWORK=off`. Repeat them before publishing a
release built from a later commit.

## Copy verification

Each file below was copied from the pinned source and compared byte-for-byte
with `cmp`; each SHA-256 equals its source. The module sources are the Go module
cache files `<module>@<version>/<file>` for the versions in the table. The Go
files come from the Go 1.27.4 distribution's `LICENSE` and `PATENTS`. Upstream
Apache-2.0 license copies may include the canonical appendix placeholders
`[yyyy]` and `[name of copyright owner]`; those are part of the upstream text,
not Valado ownership claims. The project `LICENSE` contains no placeholders.

| Copied file | SHA-256 |
| --- | --- |
| `third_party/licenses/github.com/gowebpki/jcs/LICENSE` | `cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30` |
| `third_party/licenses/github.com/santhosh-tekuri/jsonschema/v6/LICENSE` | `c8858a5a76440bbca484e134cf7df46385d090dd18b2c58e650f939258802e5b` |
| `third_party/licenses/github.com/spf13/cobra/LICENSE.txt` | `5e3400b93bbb099e83e52bab885e7441750673c21f97988ca3f1240639b63283` |
| `third_party/licenses/github.com/spf13/pflag/LICENSE` | `b8514c577c1c4b46cee454d5a882b15fa411e72c5bd7f801f241591789fce61a` |
| `third_party/licenses/go.yaml.in/yaml/v3/LICENSE` | `d18f6323b71b0b768bb5e9616e36da390fbd39369a81807cca352de4e4e6aa0b` |
| `third_party/licenses/go.yaml.in/yaml/v3/NOTICE` | `f6c2dd3a67b576eafb89b80200b8b1627230bf3821a0c14cb99a22ac19107d00` |
| `third_party/licenses/golang.org/x/mod/LICENSE` | `911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad` |
| `third_party/licenses/golang.org/x/mod/PATENTS` | `96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc` |
| `third_party/licenses/golang.org/x/sync/LICENSE` | `911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad` |
| `third_party/licenses/golang.org/x/sync/PATENTS` | `96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc` |
| `third_party/licenses/golang.org/x/text/LICENSE` | `911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad` |
| `third_party/licenses/golang.org/x/text/PATENTS` | `96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc` |
| `third_party/licenses/golang.org/x/tools/LICENSE` | `911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad` |
| `third_party/licenses/golang.org/x/tools/PATENTS` | `96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc` |
| `third_party/licenses/golang/go-1.27.4/LICENSE` | `911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad` |
| `third_party/licenses/golang/go-1.27.4/PATENTS` | `96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc` |

## Packaging

A source distribution that includes this repository already contains `LICENSE`,
`NOTICE`, `THIRD_PARTY_NOTICES.md`, and `third_party/licenses/`.

Every binary archive must include the same four items next to the binary at a
path recipients can read. The binary embeds dependency code but not these
files. No release archive has been published from this slice; the release
procedure must add these artifacts before publication.

## Not in the release artifacts

- `github.com/inconshreveable/mousetrap` v1.1.0 is a Windows-only Cobra
  dependency in the module graph. It is not in the four target closures and is
  not linked into the release binaries.
- `github.com/yuin/goldmark` v2.1.16 is acquired separately for the benchmark
  corpus. It is not vendored, linked, or included in release artifacts.
- `golangci-lint` v2.15.0 is an external GPL-3.0 development and CI tool. It is
  not linked into Valado or included in its module, vendor tree, or artifacts.
- The demonstration GIF has not been supplied and is not included.
- An SBOM, vulnerability scan reports, and a separate contribution policy are
  not present. They are optional practices, not Apache-2.0, MIT, or BSD
  conditions.

## Provenance

- Source: the Git history at the base commit has one author. The owner reports
  no known external human contributors and no copied third-party project source
  other than the dependencies listed above. These are owner-provided facts and
  Git evidence, not an independent audit or a warranty of title.
- Artwork: the mascot and wordmark were generated with ChatGPT for the project
  owner, with no image inputs the owner lacked permission to use, and are
  included under Apache-2.0 to the extent the owner can grant those rights.
  `README.md` records the same statement. No originality, copyrightability, or
  non-infringement guarantee is made.
- Demo: no demonstration asset has been supplied. Its fonts, music, recordings,
  and other third-party material must be reviewed separately when provided.

## Scope

This file is an attribution record, not legal advice. It does not assert that
every obligation in every jurisdiction is satisfied or that Valado is
non-infringing. Correct or report a missing notice before publishing.
