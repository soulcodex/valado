# Release build and verification

This document explains the local release-packaging boundary for Valado: what it
produces, which trust decisions remain outside it, and what a maintainer, release
operator, or offline recipient can and cannot conclude from it. The packaging
implementation is [`.goreleaser.yaml`](../../.goreleaser.yaml); this document
does not duplicate it.

The packaging configuration is the source of truth for the build,
notice-generation, archive, and checksum behavior. [`go.mod`](../../go.mod)
defines the module and dependency pins. [`LICENSE`](../../LICENSE) and
[`NOTICE`](../../NOTICE) carry the project terms and copyright notice;
[`THIRD_PARTY_NOTICES.md`](../../THIRD_PARTY_NOTICES.md) records third-party
attribution and known gaps. The source tree retains the shared Go texts under
`third_party/licenses/golang/go-1.27.4/`. [`CI_AND_RELEASE.md`](CI_AND_RELEASE.md)
defines the release-please and validation boundary.

## Purpose and consumers

Maintainers use the configuration to produce local snapshot evidence from an
approved checkout. Release operators use this document and the configuration to
prepare a release candidate before the separate signing and publication phase.
Offline recipients use it to understand archive contents, checksum scope, and the
identity checks they must perform independently.

The configuration is local packaging only. It is not a release, does not prove
reproducible bytes, and does not prove compliance.

## Prerequisites and pins

| Requirement | Boundary |
| --- | --- |
| Go 1.27.4 | The module targets this toolchain; the local toolchain must report exactly Go 1.27.4. |
| GoReleaser OSS 2.20.3 | The packaging implementation is written for this release line. The configuration does not enforce the version. |
| go-licenses v2.0.1 | The notice hook is written for this tool. The configuration does not enforce the version. |
| Existing module cache | Packaging is offline; every pinned module must already be available. |
| Owned disposable output | Output is written under `dist`. A nonempty `dist` makes a rerun refuse. |

The Go toolchain and go-licenses are invoked by name, and the operator runs
GoReleaser; all three must be on `PATH`. Verify and record the exact versions
before packaging. The packaging tools are release-only: they are not in
`go.mod`, `vendor/`, images, or release binaries, and they do not ship.

## Snapshot packaging

The intended mode is GoReleaser's local snapshot mode. Snapshot mode does not
upload or publish and does not create a tag or GitHub release. The current
configuration also has no signing or publishing configuration, so this local
flow produces no signature. Snapshot mode on its own is not a signing guarantee.

The build covers four targets:

| Target |
| --- |
| darwin/amd64 |
| darwin/arm64 |
| linux/amd64 |
| linux/arm64 |

The build uses `CGO_ENABLED=0`, `-trimpath`, and offline Go settings. The
configuration produces one `tar.gz` archive per target and a checksum file named
`SHA256SUMS`. Archive names come from GoReleaser's template and the snapshot
version; a snapshot name is not a release name. The release version is fixed only
when the owner creates the tag after the authorization gate.

GoReleaser writes archive entries at the archive root. The archive layout is:

- `valado`, the executable built from `./cmd/valado`;
- `LICENSE` and `NOTICE`;
- `THIRD_PARTY_NOTICES.md`;
- `third_party/licenses/`, containing the per-target generated module license
  and NOTICE files at the paths chosen by the generator;
- `third_party/licenses/go/LICENSE` and `third_party/licenses/go/PATENTS`, the
  shared Go texts mapped from `third_party/licenses/golang/go-1.27.4/`.

There is no wrapping top-level directory in the current configuration. Do not
assume one when inspecting or extracting an archive.

`SHA256SUMS` contains one digest line per final archive. It fixes archive bytes
but does not authenticate who produced them. The configuration produces no
detached signature and no signature-verification step.

## Notice generation

Before each target build, the configuration invokes go-licenses v2.0.1 against
`./cmd/valado` with the project module ignored. The per-target result is written
under `dist/notices/<os>_<arch>/licenses`, with the target's `GOOS` and `GOARCH`
and the same offline settings as the build. GoReleaser stops the build if the
hook exits nonzero.

The hook is generation, not a compliance gate. The configuration does not run
go-licenses' license check and does not enforce the tool version. The generator
can miss the Go standard library, patent grants, copyright notices that appear
only in compiled source headers, embedded third-party material, and other data.
Check the generated output for known major omissions and for the current target
set: the Go standard library `LICENSE`/`PATENTS`, the shared Go pair used for
`golang.org/x/*` patent attribution, the YAML `NOTICE`, and source-header
attribution called out in the supplement. This is a proportionate review of
known risks, not a per-file maintenance obligation or a claim of complete legal
coverage. Do not ignore a generator error, accept partial output, invent a
missing text, or claim the tree is exhaustive.

For third-party texts, the source tree tracks only the shared Go `LICENSE` and
`PATENTS` pair. The per-dependency copies are generated at release time; do not
reintroduce a manually maintained per-file tree. The supplement records the
YAML file-scoped license and NOTICE, known source-header attribution, artwork
provenance, and known gaps.

## Trust boundaries

Source identity, snapshot output, checksums, fingerprints, and signatures answer
different questions.

- **Source identity.** The approved commit and a clean checkout establish the
  intended source. A snapshot from another commit, branch, or dirty tree is not
  that source. Snapshot output can also vary with host, cache, toolchain, and
  archiver.
- **Snapshot output.** A successful snapshot is evidence that the local process
  ran. It is not a release and does not prove reproducible bytes or notice
  compliance.
- **Checksum.** `SHA256SUMS` fixes archive bytes. Anyone can create a checksum
  for any archive, so a checksum alone does not authenticate origin.
- **Independent fingerprint.** The trusted full primary and signing-subkey
  fingerprints must come from the owner-selected independent channel. Do not
  read them from the key file, a release download, this repository, or a
  keyserver response.
- **Signature.** A detached signature over `SHA256SUMS` would connect the
  checksum to a key whose fingerprint was independently verified. Signing and
  recipient signature verification are not implemented by the packaging
  configuration.

The candidate key is `release/public.asc`. Its presence, checksum, or
self-signature does not establish trust, and it must not be used to confirm its
own fingerprint. An independent fingerprint channel has not been selected or
verified here.

The expected chain, once a release exists, is: independently obtained
fingerprints; the matching public key; a detached signature over the exact
checksum file; the checksum fixing each archive; the selected archive digest; and
the extracted binary and notice bundle. Every link must pass.

## Release gate

The mandatory gates are trust and authority:

- the owner has selected an independent fingerprint channel, and the full
  primary and signing-subkey fingerprints are verified through it;
- the owner has separately authorized signing, tagging, release creation, and
  publication, with a defined process for producing and verifying the detached
  signature.

The packaging configuration does not implement signing, detached-signature
generation, recipient signature verification, or publication. This document is
not evidence that any public release exists; use the owner's authorized release
channel for that fact. A local snapshot is not a release.

Existing manual checks for a local snapshot are: confirm the approved source and
clean checkout; confirm the pinned tools and offline module cache; check the
current generated output and archive as described above; and confirm
`SHA256SUMS` covers the produced archives.

The configuration does not add automation beyond those checks; the remaining
reviews are operator responsibilities. That is an accepted limitation of this
local flow, not an additional mandatory gate and not a reason to add a custom
maintenance script. Do not substitute a workaround for a missing trust or
authorization gate.

## Operational cautions

- Use an owned, disposable output directory. GoReleaser refuses a nonempty
  `dist`, and its cleanup option is destructive. Do not clean or overwrite output
  you do not own.
- Do not edit a generated notice tree by hand. Change the source, pin, or
  supplement and regenerate.
- Stop on tool failure, an unexplained license result, or a missing known
  supplement such as the Go texts or YAML NOTICE.
- Stop on any source, checksum, fingerprint, or signature mismatch. Do not use a
  weaker path, a short key ID, an unconditional trust override, or an edited
  checksum.
- Keep private keys, passphrases, vault attachments, recovery certificates, and
  agent exports out of the repository, artifacts, logs, and shell history.
- A successful local snapshot does not authorize publication.

## References

- GoReleaser documentation: <https://goreleaser.com/>
- go-licenses v2.0.1:
  <https://pkg.go.dev/github.com/google/go-licenses/v2@v2.0.1>
- Go toolchains and `GOTOOLCHAIN`: <https://go.dev/doc/toolchain>
- Go build flags, including `-trimpath`, `-buildvcs`, and `-mod`:
  <https://pkg.go.dev/cmd/go#hdr-Compile_packages_and_dependencies>
