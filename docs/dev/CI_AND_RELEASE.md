# CI and release process

Valado uses three workflows:

- `.github/workflows/validate.yml` validates pull requests and pushes to
  `main`.
- `.github/workflows/release-please.yml` opens or updates a version pull
  request on `main`. After the version pull request merges, it creates a draft
  GitHub release and public tag, builds and signs the four release archives,
  retains one immutable bundle, publishes only after every verification gate
  passes, and dispatches the separate Homebrew workflow.
- `.github/workflows/homebrew-tap.yml` is the manually dispatchable Homebrew
  updater used by the release dispatch and by maintainer retries.

Validation is advisory: this repository does not configure branch protection,
required checks, CODEOWNERS, or provider-side enforcement.

## Validation workflow

The validation workflow starts for pull requests and pushes to `main`. It uses read-only
permissions. `Repository contracts`, `Shell quality` and `Python quality` retain their own
conditions below. `Detect native inputs` selects whether `Native collector quality` is needed,
without suppressing the entire workflow.

The `Repository contracts` job checks:

- the exact Go toolchain version, `go1.27.4`;
- a zero-output formatting check over tracked Go files;
- a build of the public CLI into the runner temporary directory;
- vet and the embedded-schema byte drift test;
- GolangCI-Lint `v2.15.0` configuration verification and the full lint;
- rumdl `0.3.5` version verification, Markdown checking, and formatting check;
- the full test suite and race tests;
- an offline Go-example smoke: the intentional `check` violation exits `1`,
  the relaxed policy exits `0`, and `policy diff` reports `equivalent: false`.

The `Shell quality` job checks every tracked `*.sh` file, including nested and
hidden paths, with NUL-safe discovery:

```sh
git ls-files -z -- '*.sh' | xargs -0 -r shellcheck --
```

It runs on the `ubuntu-26.04` runner image, whose preinstalled ShellCheck is
asserted to be exactly `0.11.0` before the lint. Runner images are mutable; the
exact-version assertion fails closed if that image's ShellCheck changes. The
job does not invoke `scripts/setup.sh` and has no release-pull-request identity
condition.

The `Python quality` job checks:

- Ruff `0.17.6` formatting and lint over the release tooling in
  `.github/release` and maintained Python discovered from the repository root,
  using `.github/release/pyproject.toml`;
- pymaxlines `0.7.0` file and function size limits over the same discovery,
  with blank, comment, and docstring lines excluded and unused disable
  directives reported;
- Pyright `1.1.414` strict static checking of the Python release tooling and
  tests, using the nested `.github/release` project configuration;
- the release verifier behavior tests on Python 3.12, with Go `1.27.4`
  available for the fixtures to call `go list`.

The `Shell quality` and `Python quality` jobs have no release-pull-request
identity condition. They are scheduled for the release-please bot pull request
as well as every other pull request and `main` push. GitHub may still withhold
workflows for `GITHUB_TOKEN`-created pull requests; the approval note below
applies to every job.

The workflow runs static checks before tests. It installs GolangCI-Lint with
the official action in `binary` install mode and does not add the linter to the
Go module graph, vendor tree, image, or release artifacts. Pyright is likewise
development- and CI-only: the pinned action downloads the official npm package.
The `.github/release/package.json` and `.github/release/package-lock.json` pin
that same package for the opt-in local setup in
[LOCAL_QUALITY_SETUP.md](LOCAL_QUALITY_SETUP.md); they add
no Python dependency to the Go module, images, or release artifacts. Ruff and
pymaxlines are also development- and CI-only: `uvx` installs the exact versions
into an isolated cache and adds no Python dependency to the Go module, images,
or release artifacts.

### Native collector quality

`Detect native inputs` uses the pinned `dorny/paths-filter` action with `contents: read` and
`pull-requests: read`. Its checkout has full history and does not persist credentials. PR detection
uses the cumulative PR file list. Main pushes use the previous tip and new head. The native filter
covers the collector, Go composition and internal/schema consumers, Go module inputs, native
integration tests, the thin policy-guard Action and the validation workflow. Unrelated website or
document copy does not select native checks. Existing Go, Shell and Python jobs are not gated by
this native filter.

The GitHub PR files API is capped at 3,000 files, and the action does not detect truncation.
Boundary-sized or unknown counts conservatively select native checks. A push without `before`
fails detection instead of using a last-commit-only comparison. Detection failure explicitly fails
the native gate, rather than turning it into skipped success. An unrelated change can intentionally
skip the native job. GitHub treats a skipped job as successful for required-check purposes, while
a workflow omitted by an event path filter can leave required checks pending. Required-check and
mandatory-invocation protection are separately configured consumer responsibilities.

The native job does not persist checkout credentials. It sets up exact Go `1.27.4` and Rust
`1.100.1` with rustfmt/Clippy through pinned actions. Trusted Go-module and locked Cargo dependency
preparation precede offline checks. Its owned Cargo home is shared by the direct native commands
and opt-in product tests, not an installed user profile. The job checks:

- the [300-physical-line cap and function/control-flow lint signals](native-collector/QUALITY.md);
- rustfmt, all-target Cargo check, Clippy with warnings denied, native tests and the release build;
- the `valado_dev` Go/native product suite with an explicit trusted checkout, preparing the current
  fixed collector/core outputs before product calls without installed fallback.

Ordinary local Go commands remain Rust-independent. A local command result or passing actionlint
check does not establish that a GitHub event ran. New YAML jobs do not configure required checks.
Workflow approval requirements for token-created release PRs still apply.

### Release pull request exclusion

The `Repository contracts` job is skipped only when every identity condition
below matches. The `Shell quality`, `Python quality` and native detection/gate jobs have no identity
condition and are not skipped by this table. The native gate still follows its affected-input
selection. The condition is job-level because
`pull_request.branches-ignore` filters the base branch, not the release pull
request's head branch, and `paths-ignore` would be unsafe because release pull
requests update production `init.go`.

| Event | Head repository | Head branch | Pull request author | Triggering actor | `Repository contracts` |
| --- | --- | --- | --- | --- | --- |
| `pull_request` | same repository | `release-please--branches--main` | `github-actions[bot]` | `github-actions[bot]` | skipped |
| `pull_request` | same repository | `release-please--branches--main` | `github-actions[bot]` | human | runs |
| `pull_request` | same repository | any other branch | any | any | runs |
| `pull_request` | fork or other repository | any | any | any | runs |
| `push` to `main` | not applicable | not applicable | not applicable | any | runs |

A human push to the release branch changes `github.actor`, so the `Repository contracts` job runs on
the updated head. A fork or user-authored pull request runs even when its branch name matches. A
skipped job can still appear as a skipped check, and GitHub may still create an approval-required
workflow record. For pull-request `opened`, `synchronize`, and `reopened` events, GitHub may require
approval before running workflows for `GITHUB_TOKEN`-created or updated pull requests. Tag and
release events created with `GITHUB_TOKEN` do not normally trigger workflows. Do not assume any
validation job ran for a release pull request.

GitHub reruns retain the initial triggering actor. This identity condition is
not a security boundary. It narrows automation noise for the repository's own
release pull requests; owners must review release pull request diffs, including
the generated schema URL and changelog.

Main branch validation remains important. The version bump changes the schema
URL emitted by `valado init`, which is observable CLI output, even when the
corresponding tag is not yet published.

## Release workflow

The release workflow runs on pushes to `main`. Workflow-level permissions are
`contents: read`; each job requests only the permissions it needs.

The workflow concurrency group is scoped to the pushed ref and does not cancel
a running release. A newly queued run waits rather than replacing an active
one. GitHub may retain only the most recent pending run for the same group, so
do not depend on every rapid push producing a separate release run.

| Job | Purpose | Job permissions | Environment |
| --- | --- | --- | --- |
| `release-please` | Open or update the version pull request; create a draft release and tag when a release pull request merges; require output SHA equality with this push; resolve the empty draft ID | `contents: write`, `issues: write`, `pull-requests: write` | none |
| `build` | Verify the released tag and SHA; build and sign; retain one bundle | `contents: read` | `release` with `deployment: false` |
| `publish` | Download the exact retained bundle, verify the empty draft, upload once, verify, publish | `contents: write` | none |
| `dispatch-homebrew` | Require a canonical release tag, mint a Valado Actions-write App token, dispatch the separate Homebrew workflow with the tag | `contents: read` | none |

Only the `build` job references the `release` environment and its GPG secrets.
The environment has no implied reviewer gate. The owner must verify the current
environment ref policy before activation. Referencing the environment does not
prove its protections or that this workflow code is trustworthy. The
`dispatch-homebrew` job and the Homebrew tap workflow use the repository App
client ID and private key; they do not use the release environment.

### Release Please

Version pull requests use release-please in manifest mode for a single Go root
package:

- `release-please-config.json` sets `release-type: go`,
  `include-component-in-tag: false`, `include-v-in-tag: true`, `draft: true`,
  and `force-tag-creation: true`;
- `.release-please-manifest.json` starts empty (`{}`);
- the root package sets `initial-version: 0.1.0`, so the first proposed version
  is `0.1.0` without claiming an earlier release;
- Conventional Commits drive SemVer and changelog changes with release-please's
  default strategy;
- later tags use the form `vX.Y.Z` with no component prefix.

With the default strategy, `fix` proposes a patch, `feat` a minor, and a
breaking change a major; before 1.0.0 a breaking change therefore proposes
1.0.0 unless the owner later adopts a pre-1.0 policy. No `release-as` override
is configured. The configuration is validated against release-please 17.6.0's
exported config schema. Native commit eligibility is unchanged: non-breaking
`chore`, `docs`, `style`, `refactor`, `test`, `build`, and `ci` commits do not
trigger a release pull request, and there is no force-release workaround.

The action creates a draft release and a public tag only after a release pull
request merges. The draft release is not published. The tag is visible before
publication, including while the build, signature, upload, or publish steps are
still running or failing.

The workflow consumes the action's supported `release_created`, `tag_name`, and
`sha` outputs. The action's `sha` comes from the create-release response
`target_commitish`, not from an independently resolved merge commit.
Release-please v17.6.0 returns that response field, force-tag-creation ignores a
createRef 422, and GitHub REST documents that `target_commitish` is unused when
the tag already exists without promising response echo semantics. The
release-please job therefore requires `steps.release.outputs.sha` to equal this
main-push run's `github.sha` before any downstream build or sign. It then keeps
the remote check: the strict `vX.Y.Z` tag must peel to that same SHA, the draft
must be unique with a numeric ID and an empty asset list, and the release target
must match. Annotated tag objects are peeled to a commit. This lookup stays in
the write-capable release-please job because GitHub only lists draft releases
for tokens with push access.

A normal push caused directly by merging the version pull request has its event
SHA at the release commit and can proceed. If release-please processes an older
release pull request only after a newer push, or the output SHA or tag differs,
the workflow stops after draft/tag creation and requires manual investigation.
A missing, duplicated, already published, or otherwise unclear draft or tag
identity also stops the workflow. It never guesses or proceeds with the
downstream build. This deliberately favors safety over automatic recovery in
queued or delayed release cases.

A failed release-please run after draft or tag creation, including an
output-SHA/event-SHA mismatch, is a manual investigation point. Do not assume
another run will repair it, and do not silently create or delete another draft.

### Build and sign

The `build` job is reached only after the release-please job has required the
output SHA to equal this push's event SHA. It checks out the released SHA,
fetches all tags, and requires:

- `HEAD` equals the release SHA;
- the tag resolves to the release SHA, including through an annotated tag;
- the tracked tree is clean.

It imports `VALADO_GPG_SIGNING_KEY` into an isolated `GNUPGHOME` with the pinned
GPG import action and verifies that the stored primary and signing-subkey
variables, the repository public certificate digest and fingerprint, the
subkey binding, and the imported secret subkey all match the expected identity.
A matching secret value alone is not accepted.

The job provisions only release-time tools: Go `1.27.4`, GoReleaser `2.20.3`,
and go-licenses `2.0.1`. It runs `go mod download` before the offline
GoReleaser hooks. None of the tools enters `go.mod`, `go.sum`, `vendor/`, an
image, a committed binary, or a release archive.

GoReleaser runs with `release --skip=publish`, which preserves checksum signing
and uses the checked-out tag and SHA. The release publisher stays disabled;
the workflow, not GoReleaser, uploads and publishes. The pinned import action
seeds the isolated GPG agent. The signing command uses the full intended subkey
fingerprint with `!`; the passphrase is not passed as a GoReleaser sign argument
or placed in the GoReleaser environment. The resulting `SHA256SUMS.sig` is
verified against the repository public certificate.

The build produces one archive for each supported platform, stages the shared Go
texts, and generates the per-target license material. The workflow stages
exactly six files:

- four `valado_<version>_<os>_<arch>.tar.gz` archives;
- `SHA256SUMS`, whose four entries are those archives;
- `SHA256SUMS.sig`.

A bundle gate checks the exact file set, regular-file and path shape, manifest
entries, archive digests, the shared Go texts inside every archive, public key
identity, and detached signature. The verified directory is retained as one
Actions artifact with an attempt-suffixed name, no overwrite, and a 30-day
retention request. The job publishes the numeric artifact ID. The publish job
downloads that exact ID from the same run, not a name or a rebuilt bundle.

### Publish

The `publish` job has no environment and no GPG secret access. It downloads the
retained artifact by numeric ID and verifies the bundle again. Before upload it
requires:

- exactly one draft release for the tag and no published release for that tag;
- the expected numeric draft release ID and the expected release SHA;
- the remote tag resolves to that SHA;
- no release assets at all.

It then invokes one direct `gh release upload` command without `--clobber`.
After upload it re-fetches the release identity and the complete paginated asset
list and requires exactly the six expected names, each in `uploaded` state with
a non-null SHA-256 digest matching the local retained bundle. It rechecks the
signature, the tag, and the draft identity. Only then does it publish with a
numeric REST release-ID update; publication does not create, replace, or delete
assets. A final read verifies the published release and the same asset set.

Upload and publication are separate remote operations. GitHub does not provide
a transaction across them.

### Homebrew tap dispatch

The `dispatch-homebrew` job runs only after a release was created and the
`publish` job verified the published release. It requires the strict `vX.Y.Z`
tag, mints a GitHub App token scoped to `soulcodex/valado` with Actions write,
and runs `gh workflow run homebrew-tap.yml --ref main --field tag=<tag>`. The
dispatch input contains only the validated tag; no secret is passed. A normal
push without a release skips the job.

A successful dispatch job means the downstream run was accepted, not that the
tap was updated. When GitHub returns the created run URL, the job records it;
the separate `Homebrew tap` workflow also logs its own run URL and reports its
result. Inspect that run for tap success or failure.

### Failure, retry, and cleanup

A failure before successful artifact retention needs separate investigation.
A failed build or signing step may be rerun, but a rerun builds a new bundle;
never treat a rebuilt bundle as the original retained bytes. If the artifact
was uploaded and the build job still failed, inspect the run before deciding
whether to rebuild.

A failed upload normally leaves a draft release. A failed or timed-out publish
request may have published it. Inspect the release before retrying. To retry an
unpublished release, rerun only the failed `publish` job, and only after the
owner has manually inspected the draft and, when separately authorized, cleared
all draft assets. The retained artifact ID and release ID must still be
available. The concurrency rule and the empty-draft gate make such a retry fail
closed if assets remain or the release is already published.

Do not use "re-run all jobs" as the recovery path. Upstream documents retention
of untouched job outputs; it does not guarantee that an all-job rerun preserves
the original retained artifact. Do not add automatic asset reconciliation,
deletion, re-signing, or rebuilding. A partial upload, missing/expired
artifact, missing draft ID output, ambiguous upload or publish result, or
mismatched identity is a stop condition.

A tap failure does not change the published release. The release dispatch
job's success only means the separate workflow was accepted; inspect the
`Homebrew tap` run for its result. To retry a failed tap update after a failed
run or after the retained artifact expires, dispatch the same published tag
manually:

```sh
gh workflow run homebrew-tap.yml \
  --repo soulcodex/valado \
  --ref main \
  --field tag=v0.2.0
```

The tag must identify the published stable release; the workflow resolves and
verifies its release ID, target commit, signature, and published assets. Do not
rerun release-please, build, or publish, rebuild or replace assets, force-push,
delete or recreate the tag, or rewrite tap history. The tap workflow downloads
the published assets, so it does not depend on the retained Actions artifact.

GitHub operations are not transactional. Upload can partially succeed, and an
upload or publish request can time out after the remote state changed. Inspect
the release before retrying. There is no automatic rollback, and deleting or
reusing a public tag is a separate owner decision.

GitHub also requires workflow-modification authorization when a release target
commit's `.github/workflows/` tree differs from the default branch. This
workflow uses `GITHUB_TOKEN`, which cannot be granted that authorization. Keep
`main` free of workflow changes between draft/tag creation and publication; a
later workflow commit in that window can make release creation or publication
fail and require manual investigation.

### Trust boundary

Only `SHA256SUMS` is signed. The workflow does not create a signed tag or sign
the source commit. The owner-confirmed primary fingerprint and the
cryptographically verified signing-subkey binding are the trust anchor. A
recipient must independently establish the expected full primary fingerprint,
confirm that the expected signing subkey is cryptographically bound to that
primary, verify the detached signature over the exact checksum file, check a
selected archive against that manifest, and inspect the extracted bundle. A
separately sourced subkey fingerprint is additional assurance, not a
requirement. The repository key file and its self-signature are not a substitute
for the independent primary-fingerprint channel. Details are in
[RELEASE_VERIFICATION.md](RELEASE_VERIFICATION.md).

No local test proves real GitHub event delivery, environment access, GPG
import, upload behavior, race behavior, or publication. The action's `sha`
output is create-release response metadata (`target_commitish`), not an
independently resolved commit. The workflow proceeds only when it exactly
equals this push's `github.sha`; the remote tag must then peel to the same SHA.
A non-SHA target, an older release pull request processed after a newer push, or
a tag that resolves elsewhere stops the release after draft/tag creation.

### Schema URL updates

A release pull request updates the release-pinned schema URL in exactly these
locations through the supported generic `extra-files` updater:

- `internal/application/init/init.go`;
- `test/integration/cli/init_test.go`;
- `examples/go/valado.yaml`;
- `examples/go/valado-relaxed.yaml`;
- `docs/dev/ARCHITECTURE.md`;
- `website/documentation/src/content/docs/reference/policy.md` and its Spanish counterpart
  `website/documentation/src/content/docs/es/reference/policy.md`.

The `init` starter keeps its schema URL in a Go constant with the marker in a Go
comment outside the raw literal. Generated YAML therefore keeps the exact
first-line modeline and contains no release-please marker. The example YAML
modelines carry an inline YAML comment marker after the URL, so the YAML
language server still resolves the URL. The Markdown references use block
markers outside the fenced code, so the marker text does not render in the
documentation.

The checked-in schema reference targets `v0.1.0`. The tag is created by the
release workflow after the version pull request merges. Until that run reaches
the tag-creation step, the schema URL can return 404.

The owner accepts this gap only while the release process is actively underway.
Merge a release pull request only after the signing trust-anchor gate is
satisfied and the owner is ready to complete the release. A failed or delayed
tag extends the gap until the release is completed or the change is reverted.

### Pending release pull requests

release-please does not open a new release pull request while a merged release
pull request still has the pending release label and no matching tag. The
release workflow creates the tag as part of the draft release. If the workflow
fails before tag creation, or fails before release-please updates the pull
request labels, resolve the pending state manually before merging further
release pull requests. Do not add an automated label or tagging workaround.

## Homebrew tap workflow

`.github/workflows/homebrew-tap.yml` is a `workflow_dispatch` workflow in this
repository. The release dispatch calls it after publication; a maintainer can
also run it directly for a retry. The workflow must be on the default branch
before automatic dispatch. It uses one concurrency group for all tap updates
and does not cancel an in-progress run; a queued run rechecks supersession
immediately before it pushes.

The workflow runs on `ubuntu-26.04`. Homebrew is preinstalled at
`/home/linuxbrew/.linuxbrew/bin/brew` but is not on `PATH`; the workflow adds
the preinstalled `bin` and `sbin` directories to `GITHUB_PATH`. It does not
install Homebrew or any additional dependency.

The only input is the required published release tag. The workflow validates
the strict `vX.Y.Z` form and uses `gh release view` to resolve the release ID
and `target_commitish`; it requires a published, non-draft, non-prerelease
release whose target is a full commit SHA. The tag is never interpolated into
shell code without validation.

The dispatch job and the manual retry command pin `--ref main`; the workflow
checks out that ref and uses the repository-scoped read-only `GITHUB_TOKEN` to
download the exact six published release assets with `gh release download`. It
does not use the retained Actions artifact and does not build, sign, retag, or
republish. The existing `verify.py published` command verifies the signed
manifest, the source-controlled public key, the release identity, the peeled tag
commit, and the complete published asset digest list. Immediately before the
token-protected push, `homebrew_release.py` rejects a candidate older than a
newer stable published release.

`homebrew_tap.py` renders only `Formula/valado.rb` from the verified bundle. The
candidate is validated with `brew style`, `brew trust`, and
`brew audit --strict --os=all --arch=all` in a temporary local tap. Candidate
validation uses a copy in that temporary tap, so the shared tap's style
configuration is not loaded. The audit examines the macOS and Linux stanzas for
all supported architectures. The workflow never installs the formula or runs
its test block. The candidate checks run Homebrew on Linux; they validate
formula style and audit metadata, not an actual macOS installation. A native
macOS installation remains a separate manual validation. The tap is cloned
without credentials. After validation, the workflow mints a second App token
scoped to `soulcodex/homebrew-tap` with Contents write. It passes that token
only to the ordinary non-force `git push` through an environment variable and
credential helper; it is never placed in a remote URL, checkout configuration,
formula, or log. The source `GITHUB_TOKEN` remains read-only.

The commit changes only `Formula/valado.rb`, preserves other tap files, and
fails on a moved tap head or Git non-fast-forward. Same version and content is
a no-op. Same version with different content, malformed data, or a changed
digest fails closed. An older release that would change the tap is rejected by
the supersession check before the actual push. If the tap already contains that
exact older formula, the run is an unchanged no-op and does not reach the
push-path supersession check. The tap's branch policy must allow the App's
direct push. Contents write is repository-wide; the updater and workflow
enforce the one-file restriction.

Manual retry after a tap failure or retained-artifact expiry:

```sh
gh workflow run homebrew-tap.yml \
  --repo soulcodex/valado \
  --ref main \
  --field tag=v0.2.0
```

The tag must identify the published stable release; the workflow resolves and
verifies its release ID and target commit. Do not pass a branch or arbitrary
SHA, rerun build or publish, force-push, delete or recreate the tag, or rewrite
tap history. A failed tap run leaves the release published.

Required App grants: install the App once, selecting both `soulcodex/valado`
and `soulcodex/homebrew-tap`. GitHub App permissions are app-level, so grant
Actions read/write and Contents read/write across that installation. The
workflow still mints narrowed per-operation tokens: the source dispatch token
is limited to Valado Actions write, and the tap token is limited to tap Contents
write. The workflow reads `VALADO_AUTOMATION_APP_CLIENT_ID` from repository
Actions variables and `VALADO_AUTOMATION_APP_PRIVATE_KEY` from repository
Actions secrets in Valado; it never prints or persists either value.

The Valado source repository is private. The workflow's authenticated
`GITHUB_TOKEN` can download the release assets, but the formula still points at
private `https://github.com/soulcodex/valado/releases/download/...` URLs.
Anonymous `brew install` from the public tap will not work until the intended
users can reach those assets. Do not infer or change repository visibility from
this workflow; verify intended-user access before launch.

## Local validation

Run the repository quality gates from a clean checkout. The authoritative
command list, ordering, and tool pins are in
[`.github/workflows/validate.yml`](../../.github/workflows/validate.yml) and
[Go style and guides](CODE_STYLE_AND_GUIDES.md); this document does not
duplicate them. The gates cover the exact Go version, formatting, build, vet,
schema drift, GolangCI-Lint, rumdl, ShellCheck, Ruff formatting and lint,
pymaxlines size limits, Pyright strict checking of the Python release tooling,
release-verifier behavior, tests, and race tests.

For the developer-owned local setup, including an offline version check and
checkout-local installation, see
[Local quality tool setup](LOCAL_QUALITY_SETUP.md). The ShellCheck command is:

```sh
git ls-files -z -- '*.sh' | xargs -0 -r shellcheck --
```

Use `.venv-quality/shellcheck/0.11.0/shellcheck` in place of `shellcheck`
when the local setup provisioned the pinned binary.

The intentional example outcomes are part of the same validation: the
unrelaxed `check` example exits `1`, the relaxed policy exits `0`, and
`policy diff` reports `equivalent: false`. The runnable repository and expected
outcomes are in [`examples/go/README.md`](../../examples/go/README.md); the CLI
black-box tests are the source of truth for the assertions.

### Local unsigned snapshot

The signing configuration is present in the repository. A local snapshot that
does not have the release key must skip signing explicitly:

```sh
goreleaser release --snapshot --skip=sign --clean
```

This produces the four archives and `SHA256SUMS` but no `SHA256SUMS.sig`. It is
not a publishable release bundle and does not satisfy the signed bundle gate.
Do not add a default skip or a second packaging configuration to make snapshots
appear signed. Stage the four archives and `SHA256SUMS` into a clean directory
and verify the unsigned result with the same archive gate:

```sh
python3 .github/release/verify.py snapshot --bundle ./snapshot-bundle
```

The verifier behavior tests use controlled `gh` responses and GPG status output
plus the real public key. They do not contact GitHub or read production
credentials, but they create disposable GPG signing keys and signatures locally;
no published signatures are produced. The archive fixtures call `go list` for
`golang.org/x/mod`, so Go `1.27.4`, Python 3.12, and a downloaded module cache
are prerequisites:

```sh
go mod download
python3 .github/release/test_verify.py
```

### Local Python quality checks

The Python quality job uses Python 3.12 and the pinned tools through `uvx`.
These are the fetch-based CI-equivalent commands from the repository root:

```sh
uvx --from ruff==0.17.6 ruff format --check --config .github/release/pyproject.toml .github/release .
uvx --from ruff==0.17.6 ruff check --no-cache --config .github/release/pyproject.toml .github/release .
uvx --from pymaxlines==0.7.0 pymaxlines --config .github/release/pyproject.toml .github/release .
```

The explicit `.github/release` target covers the hidden tooling directory; `.`
adds maintained Python elsewhere in the repository. Ruff and pymaxlines
deduplicate the overlap, so no file is checked twice.
`.github/release/pyproject.toml` excludes `migrations` and `generated` trees and
limits Ruff to Python files.
CI runs the same commands with uv `0.13.9`. The developer-owned setup prepares
a persistent checkout-local environment with the same versions; see
[Local quality tool setup](LOCAL_QUALITY_SETUP.md) for its direct commands and
offline check.

### Local Pyright check

Pyright `1.1.414` type-checks the Python release tooling and its tests. The
strict mode and Python 3.12 settings live in
`.github/release/pyrightconfig.json`, so no extra type-checking flags are
needed. After `scripts/setup.sh --install`, run:

```sh
node .venv-quality/npm/node_modules/pyright/index.js \
  --project .github/release \
  --pythonpath .venv-quality/python/bin/python \
  --warnings
```

This is static checking alongside the behavior tests, not a replacement for
them. It does not validate live GitHub responses, GPG state, signed artifacts,
or publication. The tooling is development- and CI-only: the pinned action
downloads the official npm package, and the local npm lock records its registry
integrity. Pinning the action commit and exact Pyright version does not by
itself verify the npm registry tarball digest.

## Workflow validation

Workflow files are checked with actionlint `1.7.12` using a locally installed
binary. actionlint proves static syntax and expression consistency; it does not
prove GitHub-hosted event delivery, approval prompts, check conclusions, or
release-please API behavior. Those behaviors cannot be verified without an
authorized remote workflow run. Actionlint `1.7.12` predates the
`ubuntu-26.04` runner label, so
[`.github/actionlint.yaml`](../../.github/actionlint.yaml) declares it for local
validation; remove that declaration when the actionlint pin knows the label.

## Tool and action pins

| Tool | Version | Boundary |
| --- | --- | --- |
| Go | `1.27.4` | Build and test toolchain |
| Python | `3.12` | CI runtime and Pyright target |
| GoReleaser (OSS) | `2.20.3` | Release-only packaging and signing |
| go-licenses | `2.0.1` | Release-only notice generation |
| release-please | `17.6.0` | Bundled by the pinned action |
| actionlint | `1.7.12` | Local workflow validation |
| rumdl | `0.3.5` | Development- and CI-only Markdown check and format |
| ShellCheck | `0.11.0` | Development- and CI-only shell lint |
| Ruff | `0.17.6` | Development- and CI-only Python lint and format |
| pymaxlines | `0.7.0` | Development- and CI-only Python size limits |
| uv | `0.13.9` | CI runner and local tool preparation |
| Pyright | `1.1.414` | Development- and CI-only Python static checking |

| Action | Version | Commit SHA |
| --- | --- | --- |
| `actions/checkout` | `v7.0.1` | `3d3c42e5aac5ba805825da76410c181273ba90b1` |
| `actions/setup-go` | `v7.1.0` | `d8cbb8045d7f43706b9177cceb36c1f91a6644d5` |
| `actions/setup-python` | `v6.2.0` | `a309ff8b426b58ec0e2a45f0f869d46889d02405` |
| `astral-sh/setup-uv` | `v10.4.0` | `1db35dd8eee11c5894872e0b383ae6c406cf738d` |
| `golangci/golangci-lint-action` | `v9.3.0` | `ba0d7d2ec06a0ea1cb5fa41b2e4a3ab91d21278a` |
| `rvben/rumdl` | `v0.3.5` | `ba563d6780c6119bd526c869a730b492c1ad54e5` |
| `jakebailey/pyright-action` | `v3.0.2` | `8ec14b5cfe41f26e5f41686a31eb6012758217ef` |
| `googleapis/release-please-action` | `v5.0.0` | `45996ed1f6d02564a971a2fa1b5860e934307cf7` |
| `goreleaser/goreleaser-action` | `v7.3.0` | `a4f02ab5355a589de60d917a659ce617ed19b3de` |
| `crazy-max/ghaction-import-gpg` | `v7.0.0` | `2dc316deee8e90f13e1a351ab510b4d5bc0c82cd` |
| `actions/upload-artifact` | `v7.0.2` | `cf430e030ddbb5b0abf93d22962f4752f3646cd9` |
| `actions/download-artifact` | `v8.0.2` | `9000827ccba6bdab643e8b6fd33ac0654aef8333` |
| `actions/create-github-app-token` | `v3.4.0` | `f418cff399f7aef4c2f0ad47e25ca7a6abbdd6fc` |

Action updates require a reviewed commit-SHA change, not a floating tag.
