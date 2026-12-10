# Trusted GitHub Action consumer contract

The composite Action at `.github/actions/policy-guard` calls the complete
[baseline-aware guard](POLICY_GUARD.md). It does not evaluate policy independently, approve a
proposal or configure merge protection. Action versions are independent from CLI versions.

## Trusted caller and revisions

Use an ordinary `pull_request` job on a GitHub-hosted Linux X64 runner with `contents: read` and
no secrets. The [consumer workflow example](examples/policy-guard.yml) is a template, not repository
activation. Replace its all-zero Action SHA with a verified full commit from the Action repository,
and set the consumer-owned `VALADO_CLI_VERSION` variable to an available compatible stable release.
An absent release selection or placeholder pin cannot pass. Do not select `latest` or build the
checker from the pull request.

The caller checks out the run's exact `github.sha` with full history and
`persist-credentials: false`. For an ordinary PR event this is the merge result, not the PR head.
Pass these identities explicitly:

| Input | Trusted value |
| --- | --- |
| `base` | `github.event.pull_request.base.sha` |
| `candidate` | `github.sha` |
| `head` | `github.event.pull_request.head.sha` |

The Action binds these values to the event payload and run identity. The merge commit must have
exactly two parents: the recorded base first and recorded head second. Missing history, a moved or
mismatched base, another event, or another runner context fails without fetching or repairing it.
Start a current event run after updating the PR when the recorded merge and base no longer match.
A rerun retains its event context; rerunning old work is not proof of freshness.

The entire base-to-merge-result delta is checked, including all PR commits. There is no implicit
merge-base, head substitution, per-commit exemption or baseline advancement. A stale branch may
still have a valid merge result whose first parent is the event base. Conflicting PRs without an
available merge result cannot establish technical readiness through this profile.

## Inputs and preparation

| Input | Contract |
| --- | --- |
| `cli-version` | Required exact stable `vX.Y.Z`; no default, range or fallback. |
| `adapter` | `go` or `typescript`, default `go`. |
| `projects` | Optional newline-separated TypeScript project files. Omitted means root `tsconfig.json` and supported references. |
| `go-version` | Required only in Go mode. Full expected native identity, such as `go1.27.4`. |
| `goos` | Required only in Go mode. Expected native operating system, such as `linux`. |
| `goarch` | Required only in Go mode. Expected native architecture, such as `amd64`. |
| `cgo` | Required only in Go mode. Exact `0` or `1`. |
| `config` | Policy path relative to the repository root; default `valado.yaml`. |
| `controls` | Optional newline-separated concrete checking-control file paths. |

The checked root is `GITHUB_WORKSPACE`. Each control line becomes one `--control` argument, and
each project line becomes one `--project` argument. Spaces and commas are not separators. Empty
interior entries are invalid. An explicit project list replaces the TypeScript default and selects
one complete union on both snapshots. Projects are invalid in Go mode. TypeScript rejects nonempty
Go-only inputs and sends no Go context flags. The CLI owns contained-path and native-context
validation. Select actual workflow, ownership and other caller controls, not wildcard patterns or
a list supplied by the candidate.

In Go mode, prepare the exact toolchain through a pinned trusted setup action, without running
subject scripts or installing dependencies to make a check pass. The example uses Go 1.27.4 and
native linux/amd64 with native CGO enabled. These flags describe the observed native context; they
do not override the guard's hermetic Go environment. Missing dependency evidence remains non-pass.
The guard keeps its existing offline analysis and source/index/Git metadata preservation contract.

The Action runs the installer bundled with its own pinned revision, with the explicit CLI version,
a new private `RUNNER_TEMP` destination and `--strict-signature`. The installer authenticates the
signed release manifest and verifies the selected archive with its pinned signing-key identity.
The Action verifies the acquired CLI's reported version and invokes that private binary, not a
workspace or PATH `valado`. It never executes the candidate installer or builds a trusted checker
from candidate source. A CLI release must support the guard contract; version-shaped input alone
does not establish compatibility or artifact availability.

In TypeScript mode, acquisition requests `--adapter typescript` from that same bundled installer
and uses a new job-owned `XDG_DATA_HOME` for acquisition and execution. Successful preparation must
supply the compatible prebuilt native family. An installer that does not support the selector, an
unavailable native family or incompatible profile fails without fallback. The Action does not own
a second downloader, catalog or source-build path. A version-shaped release selection is not proof
that its native acquisition path is available. Supported user checking needs no Rust, Cargo, Node
or Oxc setup.

Trusted acquisition can use the network before checking. The Action does not change PATH, write
`GITHUB_PATH`, install globally or enable hooks. Its binary, raw result and diagnostics live in one
new job-owned temporary directory until runner cleanup. Candidate source/configuration is data,
not executable Action configuration. Run this Action before any untrusted repository code in an
otherwise dedicated job; preceding candidate code can tamper with a same-user job environment.

## Outputs and failures

On successful completion, the composite exposes:

| Output | Meaning |
| --- | --- |
| `classification` | The guard's classification, unchanged. |
| `technical-ready` | The guard's readiness as `true` or `false`. |
| `proposal-reviewable` | Complete policy-only proposal impact is available for discussion. |
| `review-required` | Independent policy/control review is required, not obtained. |
| `result-path` | Absolute job-local path to the unmodified complete guard JSON. |

Outputs are valid only when the Action succeeds. The Action validates the consumed result fields
and exact revision/context binding before publishing outputs. TypeScript validation checks the
released adapter/protocol/profile tag, normalized selected projects, matching stable native
compatibility and both snapshots' digest summaries. Different source digests are normal evidence,
not a context mismatch. Go retains its existing context validation. The Action does not reclassify
findings or reconstruct policy semantics. Do not use partial output from a failed step as approval.

The CLI's nonzero exit is preserved. Mixed changes, non-ready proposals, incomplete analysis,
missing objects/tooling, acquisition failure and malformed or contradictory results cannot pass.
Action preparation or result-publication failures also fail the step. No internal
`continue-on-error` or report-only success masks a failure. Raw failure evidence remains in the
owned temporary directory for explicit inspection; untrusted diagnostic content is not emitted as
GitHub workflow commands.

| Complete PR | Technical result | Owner action |
| --- | --- | --- |
| Conforming implementation with equivalent policy/unchanged controls | Pass | Ordinary review. |
| Conforming policy-only proposal | Pass with `review-required=true` | Independent policy-owner approval before adoption. |
| Policy-only proposal incompatible with the current code | Fail, even when reviewable | Discuss or design a passing finite transition; do not activate. |
| Semantic policy edit plus any other changed file | Fail | Split the proposal and implementation into separately reviewed changes. |
| Changed reached checking controls | Guard's complete technical result with review required | Independently review affected control authority. |

Separating a policy weakening and implementation into commits of the same PR does not evade mixed
classification. A proposal's rationale belongs in the PR body. A ready policy/control proposal need
not stay technically red while human review is pending; a green technical result is not approval.

## Consumer-owned enforcement

A pinned Action cannot force its own invocation. An editable ordinary PR workflow can skip a job,
change its inputs or add caller-level `continue-on-error`. A required check name alone therefore
does not attest trusted invocation. Protect checking controls and workflow/ownership definitions
using base-approved ownership and a mandatory trusted invocation mechanism appropriate to the
consumer's platform. Where available, centrally required organization/enterprise workflows provide
a platform-native option; they are not assumed for every repository.

Consumers must configure and exercise:

- required complete checks on the protected target, with no path-filter escape;
- base-approved independent policy-owner review of policy, reached controls, actual callers,
  workflow definitions and ownership definitions;
- validation bound to current candidate/base/context, and stale approval dismissal or renewal after
  relevant changes;
- policy-owner identities independent from coding-agent identities, with explicit authorized bypass
  actors and credential scope.

Native path-based review can require owner review for formatting-only policy changes even when
Valado's semantic classification is implementation. This over-approximation does not change the
CLI classification. CODEOWNERS and a passing check do not prove independent review or prevent an
authorized bypass. Consumers must verify their actual platform guarantees and settings.

Do not use privileged `pull_request_target` plus candidate execution, grant write tokens or expose
secrets to make a check run. The Action does not query approval APIs or install an approval service.
Local tests and static workflow validation do not prove real event invocation, human approval or
merge blocking. Those claims require separately authorized current-revision PR/review/merge tests
in the consumer repository, including unapproved policy, changed work, workflow/ownership tampering
and approved adoption.
