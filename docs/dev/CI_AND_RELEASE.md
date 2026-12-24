# CI and release process

`validate.yml` validates pull requests only and coordinates reusable checks under
`.github/workflows/shared.*.yml`. `release.yml` maintains the version pull request, creates the
draft release and tag, builds and signs both artifact families, publishes only after every gate and
dispatches the Homebrew update. `shared.collector-typescript.yml` builds four unsigned collector
targets only for `release.yml`; `dispatch.homebrew-tap.yml` is the manual tap updater used by that
dispatch and maintainer retries. Branch protection, required checks, guard invocation and mandatory
invocation are consumer-configured; this automation does not assert current provider enforcement.

Grouped dependency updates ([`dependabot.yml`](../../.github/dependabot.yml)) cover GitHub Actions,
root Go, collector Cargo and Python quality uv. Weekly version updates group minor/patch changes.
Other majors stay individual under each two-PR backlog limit, not a throughput or security cap.
Security grouping is separate and outside that batch limit, enabling no security updates or
provider settings changes. Pins are exact, and assertions and notices fail closed. YAML checks
cannot qualify hosted updater/uv runs.

## Validation workflow

`validate.yml` starts only on pull requests with `contents: read`, never on pushes to `main`. Its
first job always calls Markdown quality. `changes` depends on that gate and uses pinned
`dorny/paths-filter`, full history, no persisted credentials and `pull-requests: read` over the
complete cumulative PR file list, not only the latest pushed commit; filters stay inline. Other
callers depend on both Markdown quality and `changes` and pass required string language-version
inputs owned by the caller. Native default-success dependency gating admits them only after both
prerequisites succeed; failed or cancelled prerequisites skip them before setup. Each called
workflow reports a cheap successful no-op for unselected inputs and conditions only its selected
setup and checks. Failed Markdown starts no language setup, build or behavior tests.
Workflow/actionlint controls, `.gitattributes` and `.gitignore` select all language checks. Markdown
always runs, so deletions and non-Markdown changes cannot skip it. Renames include old and new
paths; missing scope outputs select conservatively, and unknown or at least 3,000 files select all
because the PR files API cannot report truncation.

| Check | Reusable workflow | Owned inputs beyond shared workflow/control changes |
| --- | --- | --- |
| Markdown quality | `shared.quality-markdown.yml` | Always; every tracked `.md` and `.mdx` file |
| Static quality | `shared.quality-static.yml` | Shell/config and workflow/Action metadata |
| Go quality | `shared.quality-go.yml` | Go/core/schema/module/workspace files, tests, Go examples, GolangCI config, setup/check scripts |
| Python quality | `shared.quality-python.yml` | Python source/stubs, support pyproject and uv lock |
| Go Action integration | `shared.integration-go-action.yml` | Core/module/schema inputs and policy-guard Action/support |
| Release verifier integration | `shared.integration-release-verifier.yml` | Core, collector, release support/config/cohort, installer, certificate, notices and generator config/template |
| Rust quality | `shared.quality-rust.yml` | Collector source/tests, Cargo/config/toolchain and formatting/lint inputs |
| TypeScript integration | `shared.integration-typescript.yml` | Core, collector, TS fixtures/examples and policy-guard Action/support |

Skipped jobs can satisfy required contexts; keep the PR trigger unfiltered. Native gating admits
dependent calls only when both upstream gates succeed, so the target ruleset must require all nine
Validate contexts, including Markdown quality and input detection, bound to GitHub Actions with
strict up-to-date checking; current settings are not asserted here. Authorized bypasses can still
merge without checks; static lint and local fixtures do not prove delivery or enforcement.
`GITHUB_TOKEN` PR/tag/release events do not trigger workflows; App PR pushes get normal checks.

Each shared workflow owns its pinned tools and commands under `.github/workflows/`.

- Markdown quality always runs over every tracked `.md`/`.mdx` file with the checks and
  physical-line limit in [local quality setup](LOCAL_QUALITY_SETUP.md#direct-commands).
- Go quality reports a no-op only for a same-repository `pull_request` from
  `release-please--branches--main` by `github-actions[bot]`, after Markdown quality and input
  detection succeed. Human and fork PRs gain no exception, reruns retain the initial actor, and
  this narrows noise not security. Other checks have no identity exception. Selected Go quality
  installs pinned GolangCI-Lint and deadcode, then invokes `scripts/check-go.sh`, the same local
  entry point.
- Static and Python quality validate shell, config and workflow inputs and the `policy-guard`,
  `release` and `markdown` scopes without Go/Rust/GPG setup.
- Go Action integration needs no Rust or GPG. Release verifier integration prepares Rust and real
  notices for install, signing and Git fixtures. Local fixtures do not prove release or provider
  behavior.
- Rust quality enforces the [300-physical-line cap](COLLECTORS.md#quality) and warnings-denied
  Clippy. TypeScript integration runs [prepared commands](COLLECTORS.md#prepared-product-checks)
  with explicit paths and no hidden build, installed fallback or missing-input skip. Go stays
  Rust-independent.

## Release workflow

`release.yml` runs on `main` pushes with `contents: read`. Each job requests only the write scope
its operation needs and no job expands beyond it. Concurrency is scoped to the pushed ref and does
not cancel a running release; a newly queued run waits, though GitHub may retain only the newest
pending run.

| Job | Purpose | Job permissions | Environment |
| --- | --- | --- | --- |
| `release-please` | Maintain the version pull request, create the draft release and tag, capture the same-job draft with a source-repo metadata App token (Contents, Issues and Pull requests write; default post-job revocation), require SHA equality, and resolve the empty draft ID | `contents: read` (built-in; workflow `permissions` does not constrain App tokens) | none |
| `typescript-build` | Call the reusable collector workflow to build, package and retain one unsigned archive per declared target | `contents: read` | none |
| `build` | Verify tag and SHA, build and sign core, verify the four collector IDs, assemble, sign and verify both families, and retain one release | `contents: read` | `release`, `deployment: false` |
| `publish` | Download the retained release by ID, verify both families and the empty draft, upload once, verify, and publish | `contents: write` | none |
| `dispatch-homebrew` | Require a canonical tag and dispatch the Homebrew workflow with a scoped App token | `contents: read` | none |

Only `build` references the `release` environment and its GPG secrets. The environment has no
implied reviewer gate; the owner must verify its ref policy before activation. Referencing it does
not prove protection or workflow trust; dispatch and tap use the repository App instead.

### Release Please

The manifest tracks one Go root release cohort and records the latest release.
`release-please-config.json` sets `release-type: go`, no component prefix, `v` tags, `draft: true`,
`force-tag-creation: true` and `initial-version: 0.1.0`. Conventional Commits drive SemVer, and
every supported non-breaking type stays eligible for a release proposal after a normal merge.
Non-breaking `feat` or `feature` commits propose a minor release. Non-breaking `fix`, `perf`,
`revert`, `docs`, `style`, `chore`, `refactor`, `test`, `build` and `ci` commits propose a patch
release. Before `1.0.0` a breaking change proposes `1.0.0` unless the owner adopts a pre-1.0
policy, and no `release-as` override exists.

Only the twelve types in `changelog-sections` are supported. Native configuration has no wildcard,
so an unlisted non-breaking type produces no release notes or proposal. Use a supported type for
every ordinary PR title, or add an explicit visible `changelog-sections` entry before using a new
type.

This repository permits squash merges only, using the PR title as the commit
subject and a blank body. Release Please normally classifies that `main` commit.
Constituent commit messages and ordinary PR-body footers do not supply its type
or breaking signal.

Before publishing a commit or PR:

- Choose the type from the observable outcome, not the size or shape of the diff.
  A shipped defect correction is `fix`, even inside cleanup. Use `refactor` only
  when behavior is unchanged, and `ci` for CI-only work.
- Put the accurate type in the PR title. Mixed changes must not hide a shipped
  fix behind a refactor-only squash title.
- Put `!` in the PR title for a breaking change and explain the migration in the
  PR body. Do not rely on a body-only `BREAKING CHANGE:` footer.
- State the expected release effect in the PR body: patch, minor or major.
  Maintenance types such as `docs`, `refactor` and `ci` propose a patch release.
  Verify that the final squash subject preserves that intent.
- Do not relabel changes or add empty `fix` commits merely to force a release.

Root `extra-files` update the private collector `Cargo.toml`/`Cargo.lock` root entry
(`publish = false`) and release-pinned schema modelines. A JSONPath matching nothing only warns
upstream, so the pre-signing cohort gate fails closed.

The action creates or updates the release proposal on normal merges; the unpublished draft and tag
appear only after a release pull request merges and remain visible through build, signing, upload
and failure. `sha` is the create-release response `target_commitish`, not an independently resolved
merge commit, and must equal `github.sha` before build or sign. The job checks exact `git ls-remote`
`refs/tags/<tag>` and peeled `refs/tags/<tag>^{}` resolving to that SHA, a unique numeric draft with
no assets, a matching release target, and captured `GET repos/{owner}/{repo}/commits/<retained_SHA>`
response. The metadata App token powers the action and both same-job draft captures, including Git
tag reads; the built-in job token stays `contents: read` for checkout. Qualify the actual token and
grants against a known draft before relying on same-job visibility; a listing absence or 404 from a
read-only installation or checker `GITHUB_TOKEN` does not prove no draft exists.

An older release pull request after a newer push, or any SHA, tag or draft mismatch, stops after
draft/tag creation. Missing, duplicated, published or unclear identity also stops. Do not assume
repair or silently create or delete another draft. release-please does not open a new release pull
request while a merged one has the pending label and no tag. Resolve that manually without an
automated workaround.

### Build and sign

`build` is reached only after output SHA equality. It verifies `HEAD`, the peeled tag, a clean tree,
and tag/Cargo/Cargo.lock version agreement. The read-only `verify.py cohort` gate runs before the
GPG home or key import, so a mismatch stops before signing.

`typescript-build` calls `shared.collector-typescript.yml` with the released SHA, tag and caller
language-version inputs, `contents: read` and no secret inheritance. The called workflow is
read-only with no signing secrets, release environment or write token. Its fixed matrix is:

| Target | Runner | Rust triple |
| --- | --- | --- |
| `darwin_amd64` | `macos-26-intel` | `x86_64-apple-darwin` |
| `darwin_arm64` | `macos-26` | `aarch64-apple-darwin` |
| `linux_amd64` | `ubuntu-24.04` | `x86_64-unknown-linux-gnu` |
| `linux_arm64` | `ubuntu-24.04-arm` | `aarch64-unknown-linux-gnu` |

Each leg prepares the pinned Python, Rust with `rust-docs`, and cargo-about under owned paths. It
fetches locked dependencies, generates target-scoped notices with empty warning stderr, builds
offline and packages one unsigned archive without fetching, executing, signing or repairing.
Trusted `push` `main` with `inputs.sha == github.sha` uses the bounded selected-Rust cache. Other
jobs use none.

Each leg emits four target-keyed numeric IDs, and the central job requires all four. It downloads
those explicit IDs and verifies each closure, current stable profile and release cohort, build
provenance, notice content, target, source SHA and shared Cargo identity before copying bytes and
writing `TYPESCRIPT_SHA256SUMS`.
Missing inputs fail closed and reruns must re-establish the complete set.
[RELEASE_VERIFICATION.md](RELEASE_VERIFICATION.md) owns the detailed cache, packaging and closure
contracts.

`VALADO_GPG_SIGNING_KEY` imports into an isolated `GNUPGHOME` with the pinned action. The gate
verifies primary/signing-subkey variables, public key digest, fingerprint, subkey binding and
imported secret subkey, rejecting a matching secret alone. Only release-time Go, GoReleaser,
go-licenses and cargo-about are provisioned, and none ship. GoReleaser runs `release --skip=publish`
with the checked-out tag and SHA, and the workflow uploads. Signing uses the full intended subkey
fingerprint with `!`. The passphrase is not an argument or environment value, and `SHA256SUMS.sig`
is verified against the repository certificate. After the TypeScript closure and source gate, the
job signs `TYPESCRIPT_SHA256SUMS` and verifies both families. The retained directory has `core/`
and `typescript/` with twelve asset names, one attempt-suffixed artifact, no overwrite and 30-day
retention. `publish` downloads that same-run ID.

### Publish

`publish` has no environment or GPG secret access. It downloads the retained artifact by numeric ID
and verifies both families again. Before upload it requires exactly one draft for the tag, no
published release, expected numeric draft ID and release SHA, remote tag at that SHA and no assets.
It invokes one direct `gh release upload` without `--clobber` over both verified directories, then
re-fetches release identity and the complete paginated asset list, requiring exactly the twelve
expected names with `uploaded` state and SHA-256 digests matching the local release. It rechecks
both signatures, tag and draft identity before publishing with a numeric REST release-ID update.
Publication creates, replaces or deletes no assets. A final read requires published
identity/assets and refreshed `immutable: true`. Upload and publication remain separate remote
operations with no transaction across them.

### Homebrew dispatch and tap

`dispatch-homebrew` runs after publication, requires strict `vX.Y.Z`, and posts versioned
`2026-03-10` `dispatch.homebrew-tap.yml` dispatch for `main` with a scoped Actions-write App token.
HTTP 200 requires a positive `workflow_run_id` and reports `html_url` without polling or claiming
delivery. The tap workflow lives on the default branch in one non-cancelling group and rechecks
supersession before tap writes. It downloads the twelve published assets once with read-only
`GITHUB_TOKEN`, splits core and TypeScript, and rejects unknown or extra files. It verifies exact
twelve-asset matching, tag/source binding, refreshed `immutable: true` and independently signed
six-file families with `verify.py published --bundle <core> --typescript-family <typescript>`. It
never uses retained artifacts or builds, signs, retags or republishes.

`homebrew_tap.py` renders one formula per invocation from one six-file family: `--formula valado`
(default core) for `Formula/valado.rb` and `--formula valado-typescript` for
`Formula/valado-typescript.rb`. It keeps canonical URL order, identical-byte idempotency,
same-version conflict/downgrade rejection, regular-file/symlink refusal and atomic writes.
Signature authentication stays before either render with no second GPG path. The workflow validates
both candidates under canonical local `soulcodex/tap` identity without reusing or deleting a
pre-existing tap path. It creates one commit whose nonempty change set is a subset of exactly the
two Valado formula paths, and compares both files with committed bytes.

The workflow pushes only deterministic branch `valado-release-<tag>` without force. Preflight
finds one App-authored PR by head and base across all states, reuses its validated number, and
refuses ambiguity, closed-unmerged, orphan-branch or wrong repository, base, ref, head, author,
title or body evidence. Creation validates the positive response number and routes it to fresh
detail capture without list rediscovery. An open matching PR is reused only when branch head
equals PR head and both head formulas equal the fresh validated render. Orphan branches fail
instead of being overwritten. Merged state with matching formulas is a no-op. New PRs carry
release tag, source SHA and run URL audit lines. Titles and labels never authorize merge.

Before merge, it rereads tap main formulas and latest published releases, reapplies
same-version/no-downgrade checks, and validates PR detail identity, state, paginated cumulative
paths, branch head and both head formulas. Unrelated tap-main changes stay allowed under squash; no
tap-wide base equality applies. Direct `PUT .../pulls/{n}/merge` uses `merge_method: squash` with
admitted expected head `sha`, no admin/queue/auto-merge/main fallback, and a merged response with
squash commit. The 2026 PR detail omits `merge_commit_sha`; readback checks closed merged PR,
admitted number, head and formula bytes at that SHA with no PR-to-commit linkage claim.

`Formula/valado-typescript.rb` depends on `soulcodex/tap/valado` and installs the verified archive
root under `libexec`. It links no collector into `bin`, adds no Node/Python/Rust runtime dependency,
and its test writes its explicit policy once, then drives `check` via
`dep("valado").opt_bin/"valado"`. A same-tap core dependency does not pin an exact version, and Go
rejects an incompatible installed release. Candidate validation never installs either formula or
runs the test block. Installation checks below own selected-platform evidence.

Tap App token scope is `soulcodex/homebrew-tap` with Contents/Pull requests write only. Dispatch
keeps its separate Actions-write token; metadata token scope is `soulcodex/valado` only, never
reused for tap or dispatch. Workflows read
`VALADO_AUTOMATION_APP_CLIENT_ID`/`VALADO_AUTOMATION_APP_PRIVATE_KEY` from Actions variable/secret
without printing or persisting. Installation must grant requested permissions and qualify PR-only
bypass/disjoint updates before activation. Validators consume captures without provider calls.

Both formulas point at source release URLs. Verify visibility and entitlement for intended users
before launch and do not infer them. Homebrew owns keg installation, upgrade and removal. Valado
only reads the private family, and `opt` paths/pins do not guarantee durable rollback.

### Installation checks

`dispatch.installation-verification.yml` runs after successful `Homebrew tap` completion on `main`
or read-only `workflow_dispatch`, never Validate/PRs (Release Please included). It uses
`contents: read` and no secrets, App token, release environment, upstream artifacts or caches.
Failures stay visible and block neither publisher. Merge before events and do not backfill earlier
taps.

Resolve records newest stable tag, SHA, release ID and immutable identity. Runners run tag-pinned
public core-only/TypeScript cURL installs, stock Homebrew of both trusted formulas, recorded tap
commit and real `brew test` blocks, and Go/TypeScript/TSX installed journeys matching `--version`
and reporting mismatch. `macos-26-intel` and `ubuntu-24.04` cover Intel macOS and Linux AMD64 only,
not ARM64. Local checks do not prove hosted installation. On failure inspect identity, rerun manual
verification, or fix via PR/release. No rebuild, rollback, auto-retry or repair loop follows.

### Failure, retry and cleanup

A failure before artifact retention needs investigation. A rerun builds a new bundle, never the
original retained bytes. If the artifact was uploaded and `build` failed, inspect before rebuilding.
A failed upload normally leaves a draft. A failed or timed-out publish may have published, so
inspect before retrying.

Retry an unpublished release by rerunning only the failed `publish` job, after the owner inspected
the draft and, when authorized, cleared its assets. Artifact and release IDs must still exist.
Concurrency and empty-draft gates fail closed if assets remain or the release is published. Do not
re-run all jobs: it does not guarantee the original artifact, and a partial collector rerun may not
persist keyed IDs. Require the complete set and never borrow a guessed or pattern-matched archive.

No automatic reconciliation, deletion, re-signing or rebuilding is allowed. A partial upload,
missing or expired artifact, missing draft ID, ambiguous upload or publish result, or mismatched
identity is a stop condition.

A tap failure does not change the release. Retry the same admitted immutable published tag:

```sh
gh workflow run dispatch.homebrew-tap.yml \
  --repo soulcodex/valado \
  --ref main \
  --field tag=vX.Y.Z
```

The tag must identify the published stable release. A rerun re-reads tap main, release currency and
the owned branch/PR: it reuses a matching open PR, accepts a matching merged no-op, and fails on
closed-unmerged, mismatched or ambiguous evidence. Failed/open PRs remain inspectable. Do not rerun
release-please/build/publish, rebuild/replace assets, force-push, delete/recreate tags or rewrite
tap history. Merge timeouts/ambiguous results stop without automatic retry or rollback; inspect
current PR state before another run. Immutable release tags cannot be reused after deletion. GitHub
requires workflow-modification authorization when the release target's workflow tree differs from
the default branch; `GITHUB_TOKEN` cannot receive it. Keep `main` free of workflow changes between
draft/tag creation and publication.

### Trust boundary

Only `SHA256SUMS` and `TYPESCRIPT_SHA256SUMS` are signed. There is no signed tag or source commit.
The owner-confirmed primary fingerprint and cryptographically verified subkey binding are the trust
anchor. The repository key and self-signature do not substitute for an independent primary channel.
A recipient must establish the full primary fingerprint, confirm the subkey binding, verify the
detached signature over the checksum file, check an archive against it, and inspect the bundle.
Details are in [RELEASE_VERIFICATION.md](RELEASE_VERIFICATION.md). No local test proves hosted
delivery, environment access, GPG import/cleanup, cache restore, reuse, save, upload, races or
publication. See [Release Please](#release-please).

### Schema URL updates

A release pull request updates the release-pinned schema URL in
`internal/application/init/init.go`, `test/integration/cli/init_test.go`, the Go and TypeScript
example manifests (including issue-board), `docs/dev/ARCHITECTURE.md`, and the English and Spanish
policy references. The `init` marker stays in a Go comment outside the raw string, so generated
YAML keeps the exact first-line modeline and no marker. Example YAML uses inline comment markers
and Markdown uses block markers outside fenced code. The checked-in reference targets the release
tag, so its URL can return 404 until the release run reaches tag creation. Merge a release pull
request only after the trust anchor is satisfied and the owner is ready; a failed or delayed tag
extends the gap until completion or revert.

## Local validation

Run the repository gates from a clean checkout. Authoritative commands, ordering and pins are in
[`validate.yml`](../../.github/workflows/validate.yml), [setup](LOCAL_QUALITY_SETUP.md) and
[style guide](CODE_STYLE_AND_GUIDES.md). Go quality uses `scripts/check-go.sh` locally and in CI.
Snapshot, bundle and recipient commands are in
[release verification](RELEASE_VERIFICATION.md); CLI black-box tests are truth for intentional
example assertions.

## Workflow validation

actionlint `1.7.12` proves static syntax and expression consistency for every workflow, not event
delivery, approvals, check conclusions or release-please API behavior. Local validation uses host
`1.7.12`; CI uses the SHA-pinned action described above. Do not run the Linux archive directly on
macOS. The pin predates `ubuntu-26.04`; remove the declaration in
[`.github/actionlint.yaml`](../../.github/actionlint.yaml) once the pin knows the label.

Versions are pinned in workflows, `LOCAL_QUALITY_SETUP.md` and release config. Action updates need a
reviewed commit-SHA change, not a floating tag. Request only needed permissions and scopes.
