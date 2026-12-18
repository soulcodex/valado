# Release build and verification

This document owns the release packaging boundary: artifact closures, integrity gates, the trust
chain, snapshot staging and offline recipient verification. Core packaging is
[`.goreleaser.yaml`](../../.goreleaser.yaml). The TypeScript family is
[`ci/release/typescript_release.py`](../../ci/release/typescript_release.py).
Orchestration is
[`.github/workflows/release.yml`](../../.github/workflows/release.yml), which calls the
[shared collector workflow](../../.github/workflows/shared.collector-typescript.yml) for the
unsigned collector targets. CI and retry procedure are in
[CI_AND_RELEASE.md](CI_AND_RELEASE.md). [`go.mod`](../../go.mod)
defines module pins. [`LICENSE`](../../LICENSE), [`NOTICE`](../../NOTICE),
[`THIRD_PARTY_NOTICES.md`](../../THIRD_PARTY_NOTICES.md) and
[`release/public.asc`](../../release/public.asc) carry terms, attribution and the public signing
certificate. The configuration is not a release, does not prove reproducible bytes and does not
prove compliance.

## Prerequisites and closures

| Requirement | Boundary |
| --- | --- |
| Go 1.27.4 | Module toolchain. The local toolchain must report exactly this version. |
| GoReleaser OSS 2.20.3 | Packaging and signing implementation. |
| go-licenses v2.0.1 | Notice hook implementation. |
| cargo-about 0.9.3 | Collector Rust notice generation. |
| Rust 1.100.1 with `rust-docs` | Collector packager verifies the selected standard-library copyright and license bundle. Release CI installs it. |
| Prepared Cargo and module caches | Packaging is offline. Every locked dependency and module must already be available. |
| GnuPG | Release signing and recipient verification use the host `gpg`. |
| Owned disposable output | Output goes under `dist` or a new owned packager directory. A nonempty output makes a rerun refuse unless cleaned. |

Release-only tools are not in `go.mod`, `vendor/`, images or released binaries, and they do not
ship.

Core builds four targets: darwin/amd64, darwin/arm64, linux/amd64 and linux/arm64, with
`CGO_ENABLED=0`, `-trimpath` and offline Go settings. Each target is one `tar.gz` archive with no
wrapping top-level directory. Its root contains `valado`, `LICENSE`, `NOTICE`,
`THIRD_PARTY_NOTICES.md`, generated module license and NOTICE files under `third_party/licenses/`,
and the shared `third_party/licenses/go/LICENSE` and `PATENTS` staged from captured
`golang.org/x/mod` metadata through `VALADO_GO_TEXTS_DIR`. The family is exactly six files in
`core/`: four `valado_<version>_<os>_<arch>.tar.gz` archives, `SHA256SUMS` with those four entries,
and `SHA256SUMS.sig`.

The TypeScript family is also exactly six files: four
`valado-typescript_<version>_<os>_<arch>.tar.gz` archives, `TYPESCRIPT_SHA256SUMS`, and
`TYPESCRIPT_SHA256SUMS.sig`. The retained release has `core/` and `typescript/` with exactly
twelve asset names. Each TypeScript archive has no wrapping directory and exactly contains
`bin/valado-typescript-collector`, `profile.json`, `build.json`, root `LICENSE`, `NOTICE`,
`THIRD_PARTY_NOTICES.md`, `third_party/notices.md`, and the selected Rust `1.100.1`
standard-library texts under `third_party/licenses/rust/rust-1.100.1/`: `COPYRIGHT-library.html`
and the supplied `licenses/` files. Published build-v1 archives with `third_party/notices.json`
and per-package copies remain readable in read-only verification; new packaging emits only
build-v2.

[`install.sh`](../../install.sh) owns runtime installation rather than notice or build-provenance
policy. It installs the selected `valado` binary and, for `--adapter typescript`, only
`bin/valado-typescript-collector` and `profile.json` into the existing family path. It authenticates
the archive and rejects unsafe or non-regular members before extracting only those runtime members.
Other safe regular archive members, including notice and build records, remain uninstalled and
uninterpreted by the installer; release packaging and verification retain the complete closure.

`profile.json` has eight fields: `valado-typescript-profile/v1`,
`valado-typescript-facts/v1`, `oxc-static-v1`, the released `coreVersion`, the collector
package/version `buildID`, the lock SHA-256, the target object and the executable SHA-256.
`build.json` is private provenance: versioned schema, full source SHA, Cargo manifest SHA-256,
exact Rust toolchain, target triple, default-feature setting, selected features and notice digest.
For new build-v2 archives `noticeSHA256` binds `third_party/notices.md`. Published build-v1
archives remain readable with `noticeInventorySHA256` binding their `third_party/notices.json`
inventory. It does not duplicate the public profile.

The packager consumes an already-built binary plus the released source, prepared cargo-about
Markdown notices and installed `rust-docs` standard-library texts and channel manifest read
directly from the pinned sysroot. It verifies the source cohort, channel manifest, `rust-docs`
declaration and regular nonempty standard-library files, writes a new owned directory, and does
not fetch, execute, sign, publish, install or repair. The manifest operation consumes exactly four
built archives and the released checkout, verifies each archive and their shared source, lock,
manifest, toolchain and feature identity, copies the bytes unchanged, and writes
`TYPESCRIPT_SHA256SUMS`. It does not rebuild or re-sign.

On trusted `push` builds of `refs/heads/main` with `inputs.sha == github.sha`, the collector
workflow restores and saves one bounded `actions/cache` entry per runner and target. Cached paths
are only the job-owned `CARGO_HOME` `registry/index`, `registry/cache` and `git/db` plus
`collectors/typescript/target`. The key separates runner OS and architecture, target triple,
release profile, pinned Rust toolchain and build configuration, hashes the collector workflow and
`collectors/typescript/rust-toolchain.toml`, then adds `Cargo.toml` and `Cargo.lock`. The restore
prefix stops before manifest/lock identity so Cargo owns restored dependency freshness. PR, fork
and signer jobs use no collector cache. After packaging, a successful cache step runs
`cargo clean --package valado-typescript-collector --release --target <triple> --locked --offline`
through `rustup run 1.100.1`, removing root-package outputs from the cached target while keeping
dependency outputs and the retained archive. The action keeps its default success-only post save.
Cached paths exclude source trees, registry sources, Cargo binaries, Rust docs and manifests,
prepared notices, archives, credentials and GPG homes.

The core gate checks the exact file set, regular-file and path shape, manifest entries, archive
digests, the required shared Go text pair inside every archive, public key identity and detached
signature. The TypeScript gate checks the exact four names, manifest entries, archive digests,
executable and profile identity, target, source SHA, build provenance, member closure, generated
notice digest and required standard-library texts for build-v2, or legacy inventory and per-file
hashes for published build-v1, plus the detached signature against the repository certificate. A
missing, duplicated, extra, swapped or tampered member or archive fails closed.

## Signing and trust chain

The local release build is:

```sh
GORELEASER_CURRENT_TAG=vX.Y.Z goreleaser release --skip=publish
```

It signs the checksum manifest with the intended signing subkey using the full subkey fingerprint
and `!`, so GnuPG cannot select another key. The pinned import action seeds the isolated GPG agent
and includes its upstream cleanup correction. The passphrase is not a sign argument or a GoReleaser
environment value. The workflow verifies the core bundle before retaining it, downloads the
retained numeric artifact ID in `publish`, verifies both families again before upload, and rechecks
the twelve names, uploaded state and non-null SHA-256 asset digest after upload and after
publication. The verifier never uploads, deletes or publishes.

Only `SHA256SUMS` and `TYPESCRIPT_SHA256SUMS` are signed. The workflow creates no signed tag and
does not sign the source commit. A checksum fixes archive bytes but does not authenticate origin.
The detached signature connects the checksum file to the expected signing subkey bound to the
independently trusted primary key.

The expected public values are:

| Value | Fingerprint |
| --- | --- |
| Primary key | `1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB` |
| Signing subkey | `F9CD055DC254F2154F47AF4FA23DAFF82D91392D` |

The repository public key digest is
`030ce2568ab391b652e61ccc98f1acf6851d3c6df14e59ba219afc58b2bdf48b`. The owner confirmed that
the primary fingerprint matches an independently trusted record, and an isolated public-only check
verified the signing subkey binding. A separately sourced subkey fingerprint is additional
assurance, not a requirement. The signing-key gate checks the stored fingerprint variables, public
key digest and binding, and the imported secret subkey. The bundle gate checks the public key digest
and binding plus `VALIDSIG`. These automation checks do not replace the recipient's independent
primary-fingerprint channel.

The complete chain is: an independently obtained full primary fingerprint, the matching public
key, a cryptographically valid binding of the expected signing subkey to that primary, a detached
signature over the exact checksum file, the checksum fixing each archive, the selected archive
digest, and the extracted binary and notice bundle. Every link must pass. A signature may be valid
for an unintended signer, so compare the full primary and bound subkey fingerprints.

Captured-data validators consume public-key records and detached-signature status instead of
launching GPG or contacting the API. The capture directory holds `public-key-check-sigs.txt` and,
for each manifest, `<name>.status.txt` and `<name>.returncode.txt` from visible workflow commands.
The read-only `verify.py cohort` gate reads `collectors/typescript/Cargo.toml` and `Cargo.lock`
with the standard-library TOML parser. It requires `publish = false`, the tag version to equal the
package version, and exactly one matching unpublished root lock entry. It rejects missing or
duplicate roots and a registry source. It does not write files or repeat the workflow's tag, SHA
and release-identity checks.

## Snapshot and local verification

A local snapshot needs the verified shared Go texts that `.goreleaser.yaml` maps into every
archive. With Go 1.27.4 after `go mod download`, capture the toolchain and module metadata, then
run the stager into an owned destination:

```sh
go env -json GOVERSION > /path/to/go-env.json
go list -m -json golang.org/x/mod > /path/to/go-module.json
python3 ci/release/stage_go_texts.py \
  --go-env /path/to/go-env.json \
  --go-module /path/to/go-module.json \
  --destination /path/to/go-texts
```

The stager rejects a different toolchain or module identity, requires the captured module's
absolute `Dir`, requires regular non-symlink nonempty `LICENSE` and `PATENTS`, and writes only
those files after validation. `go.mod` owns the selected module version; no fixed notice-content
digest is pinned. The archive checksum and signature authenticate the distributed bytes.

A local snapshot must skip signing because the repository contains a signing configuration. Set
`VALADO_GO_TEXTS_DIR` to that verified stage in the same command:

```sh
VALADO_GO_TEXTS_DIR=/path/to/go-texts \
  goreleaser release --snapshot --skip=sign --clean
```

The snapshot is not complete until that variable names the verified `LICENSE`/`PATENTS` stage.

Snapshot mode does not upload, publish, create a tag or create a GitHub release. It produces the
four archives and `SHA256SUMS` but no `SHA256SUMS.sig`. It is not a publishable bundle and does not
satisfy the signed gate. The snapshot verifier checks the same archive layout and required shared
Go texts without requiring or fabricating a signature. Do not add a default skip or a second
packaging configuration to make snapshots appear signed. Stage the four archives and `SHA256SUMS`
into a clean directory and verify:

```sh
python3 ci/release/verify.py snapshot --bundle ./snapshot-bundle
```

Local TypeScript collector and complete-bundle verification use the same captured-data boundary:

```sh
python3 ci/release/verify.py typescript-snapshot --bundle ./typescript-snapshot
python3 ci/release/verify.py typescript-bundle \
  --bundle ./typescript --tag vX.Y.Z --sha <released-commit-sha> \
  --gpg-captures ./gpg-captures
python3 ci/release/verify.py bundle \
  --bundle ./release/core --typescript-family ./release/typescript \
  --tag vX.Y.Z --sha <released-commit-sha> --gpg-captures ./gpg-captures
```

The `bundle`, `uploaded` and `published` commands accept an explicit `--typescript-family`
directory. Without it, the default remains core-only six-file verification. With it, the verifier
validates both families independently, combines only verified digest maps, and rejects a missing,
duplicate or additional remote asset. It rejects extra or missing files, duplicate or malformed
manifest entries, tampered archives, a wrong tag form, a bad signature, or a signature from the
wrong subkey or primary. It also rejects a missing, duplicated or modified shared Go text in a core
archive, and an extra, missing or tampered TypeScript member, profile, build record or supplier
text. It creates no signatures and modifies neither bundle.

Published-release admission additionally requires the refreshed release response to expose
`immutable: true` as a boolean. A false, missing or nonboolean value fails even when the release
list claims immutability and every asset matches. Draft and uploaded phases do not require
immutability, because assets must remain writable until publication. Local bundle and signature
inspection remain available for historical mutable releases, but `published` does not admit them
for automated distribution. There is no mutable-release bypass.

Repository immutable releases must be enabled before creating a release draft. The draft stays
editable while all assets are attached. Publication locks the assets and associated tag, regardless
of whether the release is marked latest. Titles and release notes remain editable. GitHub's
automatic release attestation is separate from uploaded assets, so the twelve-asset gate stays
unchanged. The workflow token needs no additional scope for this setting or attestation: the owner
confirms the repository setting, and the workflow verifies the resulting release state.

A failed or timed-out publication must be resolved by reading the exact retained release ID. If it
is already published and immutable, verify its contents instead of rerunning upload or publication.
A wrong or missing published asset requires a new version. Never delete an immutable release to
reuse its tag: GitHub permanently reserves that tag name. Disabling repository immutability does
not unlock releases already published immutable. Changing the setting does not convert or
republish historical mutable releases.

`dispatch.homebrew-tap.yml` partitions the complete downloaded asset set into a core directory and a
TypeScript directory before calling `published --bundle <core> --typescript-family <typescript>`.
The Homebrew updater then consumes exactly one six-file family per invocation: `--formula valado`
(the default) for `Formula/valado.rb` and `--formula valado-typescript` for
`Formula/valado-typescript.rb`. It rejects a missing, additional, duplicate, mismatched or
digest-tampered family file before writing. The TypeScript formula installs that verified archive
root under `libexec` and depends on the same-tap core formula rather than carrying either a source
recipe or a runtime toolchain.

A recipient creates an isolated temporary GnuPG home, imports only the public certificate, and
verifies identity and the detached signature:

```sh
export GNUPGHOME="$(mktemp -d /tmp/valado-verify.XXXXXX)"
gpg --batch --import release/public.asc
gpg --batch --with-colons --check-sigs 1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB
gpg --batch --verify SHA256SUMS.sig SHA256SUMS
sha256sum --check SHA256SUMS
```

For the TypeScript family, verify `TYPESCRIPT_SHA256SUMS.sig` and its checksum file, then run
`typescript-bundle` and the combined `bundle` command as above. A downloaded bundle can also be
checked without contacting GitHub with `verify.py bundle --bundle ./release-bundle --tag vX.Y.Z
--sha <released-commit-sha> --gpg-captures ./gpg-captures`.

## Notice generation

Before each target build, the configuration invokes go-licenses v2.0.1 against `./cmd/valado` with
the project module ignored. Per-target output goes under `dist/notices/<os>_<arch>/licenses`, using
the target's `GOOS` and `GOARCH` and the same offline settings as the build. A nonzero hook stops
the build. The workflow captures `go env -json GOVERSION` and `go list -m -json golang.org/x/mod`
after module preparation. `ci/release/stage_go_texts.py` requires exactly Go 1.27.4
and the `golang.org/x/mod` module identity, preserves the captured absolute module directory,
requires regular non-symlink nonempty `LICENSE` and `PATENTS`, and writes exactly those files to
one job-owned directory that GoReleaser maps to `third_party/licenses/go/` for every target.
`go.mod` owns module version selection; no fixed notice-content digest is pinned. The archive
checksum and signature authenticate the distributed bytes, and the verifier requires one regular
nonempty pair in each archive.

The go-licenses hook is generation, not a compliance gate. It does not run go-licenses' license
check or enforce the tool version. The stager is a fail-closed integrity gate and stops on a missing
module, different toolchain or missing, empty or symlinked text. The generator can miss the Go
standard library, patent grants, copyright notices that appear only in compiled source headers,
embedded third-party material and other data. Check the output for known major omissions and the
current target set: the Go `LICENSE`/`PATENTS` pair, the YAML `NOTICE`, and source-header
attribution called out in the supplement. That is a proportionate review of known risks, not
per-file maintenance or a claim of complete legal coverage. Do not ignore an error, accept partial
output, invent a missing text or claim the tree is exhaustive.

The source tree tracks no shared third-party text copy. Per-dependency copies and the Go pair are
produced at release time. Do not reintroduce a manually maintained per-file tree. The supplement
records the YAML file-scoped license and NOTICE, known source-header attribution and known gaps.

Collector Rust notices are generated by cargo-about `0.9.3` from the committed
`collectors/typescript/about.toml` and `about.hbs`. During trusted release preparation,
cargo-about runs target-scoped with `-L warn generate --locked --fail --target <triple>` against
the locked collector graph, includes normal and build dependencies, excludes dev-only edges and
ignores the private root. Version-independent git clarifications supply the missing Oxc-family,
resolver and Node built-in module license texts at their packaged VCS commits with reviewed
content checksums; other accepted licenses use cargo-about's standard texts. The workflow captures
warning stderr, prints it and requires it empty. The generated Markdown is passed to the packager
as `--notices` and becomes `third_party/notices.md`; the archive also includes the selected Rust
`1.100.1` standard-library `COPYRIGHT-library.html` and supplied `licenses/` files read from
installed `rust-docs`, plus root `LICENSE`, `NOTICE` and the curated `THIRD_PARTY_NOTICES.md`
supplement. The packager verifies the source cohort, channel manifest version, `rust-docs`
declaration and required standard-library files without fetching. New build-v2 archives bind
`third_party/notices.md` with `noticeSHA256`; read-only verification retains build-v1
`third_party/notices.json` support for published archives. The generator selects accepted license
alternatives according to the configured preference order. It does not claim complete legal
coverage or exhaustiveness.

## Qualification and operating limits

Local tests and static inspection do not prove GitHub-hosted event delivery, environment
protection, pinned GPG import or cleanup, signature creation, cache restore/save or warm reuse,
upload or publish behavior, asset digest availability, API eventual consistency, race behavior or
the remote effect of a failed or timed-out request. Verifier tests use controlled `gh` and GPG
status output and the real public certificate. They create no published signatures and do not
contact GitHub.

Local TypeScript collector evidence is host-scoped. Building and admitting one Darwin/arm64 archive
does not qualify the other three targets, their runner images, linkage or strip properties, the real
TypeScript signature, or any provider event. The workflow configures the matrix. It does not prove
those targets ran. Missing target qualification is a release-readiness gate, never a reason to
delete a target or claim a passing run. Packager tests use fake archive fixtures. The optional
real-artifact test is skipped unless an explicit host archive is supplied.

Real signing-key, passphrase, GPG cleanup and environment behavior remain unqualified until an
authorized release run succeeds. A local snapshot or passing verifier does not authorize
publication.

Operational rules:

- Use an owned, disposable output directory. GoReleaser refuses a nonempty `dist`, and its cleanup
  option is destructive. Do not clean or overwrite output you do not own.
- Do not edit a generated notice tree by hand. Change the source, pin or supplement and regenerate.
- Stop on tool failure, an unexplained license result, or a missing known supplement such as the
  Go texts or YAML NOTICE.
- Stop on any source, checksum, fingerprint or signature mismatch. Do not use a weaker path, a
  short key ID, an unconditional trust override or an edited checksum.
- Keep private keys, passphrases, vault attachments, recovery certificates and agent exports out of
  the repository, artifacts, logs and shell history.

## References

- GoReleaser: <https://goreleaser.com/>
- GoReleaser signing: <https://goreleaser.com/customization/sign/>
- go-licenses v2.0.1: <https://pkg.go.dev/github.com/google/go-licenses/v2@v2.0.1>
- GnuPG manual: <https://gnupg.org/documentation/manuals/gnupg/>
- Go toolchains and `GOTOOLCHAIN`: <https://go.dev/doc/toolchain>
- Go build flags: <https://pkg.go.dev/cmd/go#hdr-Compile_packages_and_dependencies>
