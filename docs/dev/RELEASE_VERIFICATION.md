# Release build and verification

This document explains the release-packaging boundary for Valado: what it
produces, which trust decisions remain outside it, and what a maintainer,
release operator, or offline recipient can and cannot conclude from it. The
packaging implementation is [`.goreleaser.yaml`](../../.goreleaser.yaml); the
release orchestration is in
[`.github/workflows/release-please.yml`](../../.github/workflows/release-please.yml).
The CI and retry procedure is in [CI_AND_RELEASE.md](CI_AND_RELEASE.md).

[`go.mod`](../../go.mod) defines the module and dependency pins.
[`LICENSE`](../../LICENSE) and [`NOTICE`](../../NOTICE) carry the project terms
and copyright notice; [`THIRD_PARTY_NOTICES.md`](../../THIRD_PARTY_NOTICES.md)
records third-party attribution and known gaps. The source tree does not track
third-party texts. The release build stages the shared Go pair from the pinned
`golang.org/x/mod` module and verifies its digests.
[`release/public.asc`](../../release/public.asc) is the public signing
certificate.

## Purpose and consumers

Maintainers use the configuration to produce local snapshot evidence from an
approved checkout. Release operators use the workflow and this document to
produce and publish a signed release. Offline recipients use them to understand
archive contents, checksum scope, signature scope, and the identity checks they
must perform independently.

The configuration is not a release by itself, does not prove reproducible
bytes, and does not prove compliance.

## Prerequisites and pins

| Requirement | Boundary |
| --- | --- |
| Go 1.27.4 | The module targets this toolchain; the local toolchain must report exactly Go 1.27.4. |
| GoReleaser OSS 2.20.3 | The packaging and signing implementation is written for this release line. |
| go-licenses v2.0.1 | The notice hook is written for this tool. |
| GnuPG | Release signing and recipient verification use the host `gpg`. |
| Existing module cache | Packaging is offline. Every pinned module must already be available. The release job runs `go mod download` before the offline hooks. The shared Go texts are read from the cached `golang.org/x/mod` module. |
| Owned disposable output | Output is written under `dist`. A nonempty `dist` makes a rerun refuse unless cleaned. |

The release workflow pins and verifies Go, GoReleaser, and go-licenses. The
local configuration does not enforce the tool versions. The packaging tools are
release-only: they are not in `go.mod`, `vendor/`, images, or released
binaries, and they do not ship.

## Snapshot packaging

A local snapshot must skip signing because the repository now contains a
signing configuration:

```sh
goreleaser release --snapshot --skip=sign --clean
```

Snapshot mode does not upload, publish, create a tag, or create a GitHub
release. It produces the four archives and `SHA256SUMS` but no `SHA256SUMS.sig`.
A local unsigned snapshot is not a publishable bundle and does not satisfy the
signed bundle gate. The `snapshot` verifier checks the same archive layout and
notice digests without requiring or fabricating a signature. Do not add a
default skip or a second packaging configuration to make snapshots appear
signed.

Stage the four archives and `SHA256SUMS` into a clean directory, then verify the
unsigned result:

```sh
python3 .github/release/verify.py snapshot --bundle ./snapshot-bundle
```

The build covers four targets:

| Target |
| --- |
| darwin/amd64 |
| darwin/arm64 |
| linux/amd64 |
| linux/arm64 |

The build uses `CGO_ENABLED=0`, `-trimpath`, and offline Go settings. The
configuration produces one `tar.gz` archive per target and a checksum file named
`SHA256SUMS`. Archive names use GoReleaser's project, version, OS, and
architecture templates. A snapshot name is not a release name. The release
version is fixed by the tag created by the release workflow.

GoReleaser writes archive entries at the archive root. The archive layout is:

- `valado`, the executable built from `./cmd/valado`;
- `LICENSE` and `NOTICE`;
- `THIRD_PARTY_NOTICES.md`;
- `third_party/licenses/`, containing the per-target generated module license
  and NOTICE files at the paths chosen by the generator;
- `third_party/licenses/go/LICENSE` and `third_party/licenses/go/PATENTS`, the
  shared Go texts staged from the pinned `golang.org/x/mod` module under
  `dist/go-texts/<os>_<arch>/`.

There is no wrapping top-level directory in the current configuration. Do not
assume one when inspecting or extracting an archive.

## Release bundle and signing

The release build is:

```sh
GORELEASER_CURRENT_TAG=vX.Y.Z goreleaser release --skip=publish
```

It signs the checksum manifest with the intended signing subkey and produces a
bundle of exactly six files:

| File | Meaning |
| --- | --- |
| `valado_<version>_darwin_amd64.tar.gz` | macOS amd64 archive |
| `valado_<version>_darwin_arm64.tar.gz` | macOS arm64 archive |
| `valado_<version>_linux_amd64.tar.gz` | Linux amd64 archive |
| `valado_<version>_linux_arm64.tar.gz` | Linux arm64 archive |
| `SHA256SUMS` | One SHA-256 entry for each of the four archives |
| `SHA256SUMS.sig` | Detached OpenPGP signature over `SHA256SUMS` |

The signing command uses the full signing-subkey fingerprint with `!` so GnuPG
cannot select a different key. The pinned import action seeds the isolated GPG
agent; the passphrase is not passed as a sign argument or placed in the
GoReleaser environment. The exact private key, passphrase, and environment
behavior have not been exercised by a real authorized release run in this
checkout.

The workflow verifies the bundle before retaining it as one immutable Actions
artifact. The publish job downloads that exact artifact ID and verifies it
again before uploading. It verifies exactly the same six names, uploaded state,
and non-null SHA-256 GitHub asset digest against the local files after upload,
and again after publication. The bundle gate also opens every archive and
requires exactly one `third_party/licenses/go/LICENSE` and
`third_party/licenses/go/PATENTS` with the pinned SHA-256 digests. The verifier
never uploads, deletes, or publishes.

`SHA256SUMS` fixes archive bytes but does not authenticate who produced them.
The detached signature connects the checksum file to the expected signing
subkey bound to the independently trusted primary key.

## Trust boundaries

Source identity, artifact identity, checksums, fingerprints, and signatures
answer different questions.

- **Source identity.** The approved commit and a clean checkout establish the
  intended source. The action's `sha` output is create-release response
  `target_commitish`, not an independently resolved merge commit. Before any
  downstream build or sign, the workflow requires that output to equal this
  main-push run's `github.sha`; it then requires the remote tag to peel to that
  same SHA and `HEAD` to equal it. A normal push from merging the version pull
  request has its event SHA at the release commit. If release-please processes
  an older release pull request after a newer push, or the output or tag
  differs, the workflow stops after draft/tag creation and requires manual
  investigation; queued or delayed release processing can therefore require
  recovery. The workflow does not create a GPG-signed tag or sign the source
  commit.
- **Tag visibility.** The release-please draft flow creates the tag before the
  release is published. The tag is public during build, signing, upload, and
  failure states. A tag does not prove that a complete or valid release exists.
- **Snapshot output.** A successful snapshot is evidence that the local process
  ran. It is not a release and does not prove reproducible bytes or notice
  compliance.
- **Checksum.** `SHA256SUMS` fixes archive bytes. Anyone can create a checksum
  for any archive, so a checksum alone does not authenticate origin.
- **Independent primary fingerprint.** The trusted full primary fingerprint must
  come from the owner-selected independent channel. The expected signing subkey
  is accepted when its binding to that primary is cryptographically valid; an
  independently sourced subkey fingerprint is additional assurance, not a
  requirement. Do not read the primary fingerprint from the key file, a release
  download, this repository, or a keyserver response as the sole source.
- **Signature.** The detached signature over `SHA256SUMS` connects the checksum
  to the expected signing subkey bound to the independently trusted primary
  key. It does not cover the tag object, the source commit, or the GitHub
  release metadata.

The release automation uses these expected public values:

| Value | Fingerprint |
| --- | --- |
| Primary key | `1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB` |
| Signing subkey | `F9CD055DC254F2154F47AF4FA23DAFF82D91392D` |

The repository public key digest is
`030ce2568ab391b652e61ccc98f1acf6851d3c6df14e59ba219afc58b2bdf48b`. The
owner confirmed that the primary fingerprint matches an independently trusted
record. An isolated public-only GPG check verified the signing subkey's binding
to that primary. A separately sourced subkey fingerprint is additional
assurance, not a requirement. The signing-key gate checks the stored fingerprint
variables, the public key digest and binding, and the imported secret subkey.
The bundle gate checks the public key digest and binding plus the signature
status `VALIDSIG`. These are automation checks; they do not replace the
recipient's independent primary-fingerprint channel.

## Recipient verification

Create an isolated temporary GnuPG home, import only the public certificate,
and verify the identity and detached signature:

```sh
export GNUPGHOME="$(mktemp -d /tmp/valado-verify.XXXXXX)"
gpg --batch --import release/public.asc
gpg --batch --with-colons --check-sigs 1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB
gpg --batch --verify SHA256SUMS.sig SHA256SUMS
sha256sum --check SHA256SUMS
```

The expected chain is: an independently obtained full primary fingerprint; the
matching public key; a cryptographically valid binding of the expected signing
subkey to that primary; a detached signature over the exact checksum file; the
checksum fixing each archive; the selected archive digest; and the extracted
binary and notice bundle. Every link must pass. A signature may be valid even
when the signer is not the identity you intended, so compare the full primary
fingerprint and the bound subkey fingerprint.

The release verifier can also check a downloaded bundle without contacting
GitHub:

```sh
python3 .github/release/verify.py bundle \
  --bundle ./release-bundle \
  --tag vX.Y.Z \
  --sha <released-commit-sha>
```

It rejects extra or missing files, duplicate or malformed manifest entries,
tampered archives, a wrong tag form, a bad signature, or a signature from the
wrong subkey or primary. It also rejects a missing, duplicated, or modified
shared Go text in any archive. It does not create signatures or modify the
bundle.

## Release gates and recovery

The release workflow builds and publishes only after the release output SHA
equals this push's event SHA and the remote tag peels to that same SHA. Missing,
duplicated, already published, or otherwise unclear release identity stops
before upload. It then publishes only after the empty-draft gate, one direct
upload without `--clobber`, the exact six-asset digest gate, and the
tag/SHA/release-identity checks pass. It publishes the numeric draft release ID,
and a final read verifies the published state.

A failed upload normally leaves a draft. A failed or timed-out publish request
may have published it. Inspect the release before retrying. Retry only the
failed publish job, and only after the owner has manually inspected the draft
and, when separately authorized, cleared all draft assets. The retained
artifact ID and release ID must still be available. Do not rerun all jobs as the
recovery path, and do not rebuild or re-sign a partial upload. The empty-draft
gate makes a retry fail closed if assets remain or the release is already
published.

GitHub operations are not transactional. Upload can partially succeed, and an
upload or publish request can time out after the remote state changed. Inspect
the release before retrying. There is no automatic rollback. Deleting or
reusing a public tag is a separate owner decision. The workflow requests 30 days
of artifact retention; if the retained bundle is missing or expired, stop.

GitHub requires workflow-modification authorization when a release target
commit's `.github/workflows/` tree differs from the default branch. The release
workflow uses `GITHUB_TOKEN`, which cannot receive that authorization. Avoid
workflow commits on `main` between draft/tag creation and publication.

## Notice generation

Before each target build, the configuration invokes go-licenses v2.0.1 against
`./cmd/valado` with the project module ignored. The per-target result is written
under `dist/notices/<os>_<arch>/licenses`, with the target's `GOOS` and `GOARCH`
and the same offline settings as the build. GoReleaser stops the build if the
hook exits nonzero.

A second per-target hook runs `scripts/release/stage-go-texts.sh`. The script
resolves `golang.org/x/mod` with `go list`, requires exactly Go 1.27.4, checks
the source `LICENSE` and `PATENTS` against the pinned SHA-256 digests, and writes
verified copies under `dist/go-texts/<os>_<arch>/`. Each target has its own
destination, so the parallel hooks do not share files. The archive step maps
those copies to `third_party/licenses/go/`.

The go-licenses hook is generation, not a compliance gate. The configuration
does not run go-licenses' license check and does not enforce the tool version.
The staging hook is a fail-closed integrity gate and stops on a missing module,
a different toolchain, or changed bytes. The generator can miss the Go standard
library, patent grants, copyright notices that appear only in compiled source
headers, embedded third-party material, and other data. Check the generated
output for known major omissions and for the current target set: the Go standard
library `LICENSE`/`PATENTS`, the shared Go pair used for `golang.org/x/*` patent
attribution, the YAML `NOTICE`, and source-header attribution called out in the
supplement. This is a proportionate review of known risks, not a per-file
maintenance obligation or a claim of complete legal coverage. Do not ignore a
generator error, accept partial output, invent a missing text, or claim the tree
is exhaustive.

For third-party texts, the source tree tracks no shared copy. The per-dependency
copies and the shared Go pair are produced at release time. Do not reintroduce a
manually maintained per-file tree. The supplement records the YAML file-scoped
license and NOTICE, known source-header attribution, and known gaps.

## Unverified behavior

This checkout has not run the release workflow against GitHub. Local tests do
not prove GitHub-hosted event delivery, environment protection behavior, GPG
import by the pinned action, signature creation, upload or publish behavior,
asset digest availability, API eventual consistency, race behavior, or the
remote effect of a failed or timed-out request. The verifier tests use
controlled `gh` and GPG status output and the real public certificate; they do
not create signatures or contact GitHub.

The workflow does not treat the action's `sha` output as an independently
resolved merge commit. The output is create-release response
`target_commitish`; the workflow requires it to equal this push's `github.sha`
before build or sign, then requires the remote tag to peel to that same SHA. A
draft with a pre-created tag was not exercised against GitHub here. A non-SHA
target, an older release pull request processed after a newer push, or a tag
resolving elsewhere stops after draft/tag creation.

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
- GoReleaser signing: <https://goreleaser.com/customization/sign/>
- go-licenses v2.0.1:
  <https://pkg.go.dev/github.com/google/go-licenses/v2@v2.0.1>
- GnuPG manual: <https://gnupg.org/documentation/manuals/gnupg/>
- Go toolchains and `GOTOOLCHAIN`: <https://go.dev/doc/toolchain>
- Go build flags, including `-trimpath`, `-buildvcs`, and `-mod`:
  <https://pkg.go.dev/cmd/go#hdr-Compile_packages_and_dependencies>
