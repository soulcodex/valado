# Baseline-aware change guard

This contract owns the change guard's domain, application, snapshot and consumer boundaries. Read it
before changing `internal/domain/changeguard`, `internal/application/changeguard`,
`internal/adapters/revision/git`, guard CLI/output or language-specific execution/control
inspection. Existing check/config/diff/explain contracts remain unchanged. The guard does not
configure a repository, approve architecture or manage Git history.

## Invocation and trusted inputs

`valado guard [root] --base <commit> (--candidate <commit> | --staged)` compares an explicitly
approved baseline with an exact committed or staged candidate. The selected root must be the Git
worktree root. `--config` selects a contained policy and `--format` accepts text/json.

`--adapter go|typescript` selects one complete analysis, defaulting to Go. Repeatable `--project`
selects the same normalized TypeScript project union on both snapshots. Omitted TypeScript
projects use root `tsconfig.json` and supported references, while explicit projects replace that
default. The policy manifest is unchanged.

In Go mode, expected `--go-version`, `--goos`, `--goarch` and `--cgo` describe the supported native
build context. The observed toolchain context must match under the same hermetic environment as
native analysis. Custom build tags and cross-compilation overrides are not inferred. TypeScript
rejects explicitly supplied Go-only flags, even empty values. Its expected context comes from
trusted collector admission, not caller-selected profile or executable flags. Repeatable `--control`
names additional concrete repository-relative caller/tool/invocation control files.

The caller owns trustworthy baseline, candidate, root, config, context and explicit control inputs.
Candidate files cannot select approval or a weaker baseline. Committed identities are verified full
object IDs. Staged identity is a named digest of the complete index entries, not a fabricated
commit. Baseline ancestry and required objects must be available locally; checking never fetches,
installs, repairs or updates dependencies. A guard cannot prove its own mandatory invocation.

## Complete checking in another CI system

Use the same CLI operation outside GitHub. Prepare a trusted compatible checker before the job,
then supply full immutable `APPROVED_BASE` and `CANDIDATE_COMMIT` identities from the consumer's
approved/current revision contract. A provider diff-base, branch name or candidate-supplied
variable is not automatically an approved baseline. Both commits and ancestry must already be
available locally. Checking does not fetch or advance them.

For a native Go linux/amd64 job with the pinned Go toolchain and CGO enabled:

```sh
valado guard . --base "$APPROVED_BASE" --candidate "$CANDIDATE_COMMIT" \
  --adapter go --go-version go1.27.4 --goos linux --goarch amd64 --cgo 1 --format json
```

For a compatible prepared TypeScript family, selecting one complete project union:

```sh
valado guard . --base "$APPROVED_BASE" --candidate "$CANDIDATE_COMMIT" \
  --adapter typescript --project tsconfig.json --format json
```

Add repeatable `--control` arguments for the actual pipeline, invocation and ownership files.
Protect those inputs through independent base-approved authority, not a list editable solely by
the candidate. Go context values describe the real supported native job, not cross-compilation
settings. TypeScript sends no Go-only context flags.

Require the complete guard outcome on every applicable change, with no report-only success,
path-filter escape or swallowed nonzero result. Apply the classification/readiness table below,
and require independent policy/control approval even for technically ready proposals. The
[provider reference cards](GITHUB_ACTION.md#provider-reference-cards) identify native controls and
gaps, not automatic configuration or exercised enforcement. Local tests and snippets cannot prove
that the consumer's actual pipeline ran or blocked adoption.

## Automatic classification

Classification uses complete compiled semantics, the complete cumulative path delta and actual
reached controls. It never uses a PR title, label, separate commit messages or an intent assertion.
A policy-only proposal changes only the configured policy path; rationale belongs in the PR body.

| Classification | Complete facts |
| --- | --- |
| `implementation` | Equivalent policy and unchanged reached controls; ordinary code/tests/docs may change. |
| `policy-proposal` | Semantic policy change with no other changed path. |
| `control-change` | Policy meaning unchanged but actual reached checking controls changed. This is not ordinary work. |
| `mixed-change` | Semantic policy change plus any other changed path, including tests, documents, controls or either side of a rename. |
| `unknown` | Required facts are not established. It cannot authorize readiness. |

Mixed changes are non-pass even when the changed code satisfies the weaker policy. Splitting edits
into multiple commits in one PR does not change the cumulative decision. No intent, force, approved,
migration or document exemption waives the split. Equivalent YAML comments/formatting do not change
meaning. Removing/renaming the selected policy cannot silently select a replacement configuration.

Policy comparison reuses the domain's compiled semantic projection and the existing pure policy-diff
matcher. A guard must not reconstruct a second policy language from YAML bytes or adapter output.
One evaluation instant applies to compilation, applicability and dependency checking so exception
expiry cannot depend on ordering. Full facts decide classification before any report is bounded.

## Technical readiness is not approval

`GuardResult` uses the policy apiVersion and canonical JSON with a trailing newline. It carries
classification, snapshot identities, safe context, semantic/control differences with exact counts,
complete candidate impact when available and fixed safe findings. Arrays/counts/truncation remain
truthful. Raw tool stderr, causes, environment values, host/temp paths and accepted-edge traces do
not cross the output boundary.

- `technicalReady` requires verified context, valid baseline, a fully passing final candidate
  configuration/dependency check and no mixed-change rejection.
- `proposalReviewable` requires a strictly compiled policy-only proposal and complete current-code
  impact. Definite current applicability/conformance failures can be reviewed; missing analysis
  cannot. Invalid-policy precedence must not conceal a positive incomplete count or unverified
  stream.
- `reviewRequired` identifies policy/control governance changes. It never states that approval
  exists.

Exit0 means full technical readiness. A ready policy/control proposal may have exit0 with
reviewRequired true; it must not be presented as ordinary implementation or permission to merge.
Exit1 preserves mixed, failing, invalid or incomplete results. A complete nonconforming future
policy-only proposal may be reviewable with exit1, but is not activation-ready. Invocation/output/
unrecoverable execution failures retain the safe exit2 contract. There is no approval-specific
exit3. Existing commands retain their outcomes, including unequal completed policy diff exit0.

A local submission consumer may recognize the exact complete reviewable policy-only result to let
its branch commit be submitted for discussion. It must not swallow arbitrary nonzero exits or
admit mixed/incomplete/malformed results. Protected-target CI still rejects a non-ready final pair.
Pending human review alone must not keep an otherwise ready proposal's technical check red.

Go retains its existing context JSON fields. TypeScript uses a tagged expected/observed context
with normalized projects and stable protocol/profile/build/lock/host/executable compatibility.
Observed context includes separate baseline and candidate configuration, required-source and
resolution-input digests. Source edits and roster additions may change those digests without
requiring control approval. Stable context verification does not demand snapshot-digest equality.
Unavailable collector preparation leaves context unverified and the result non-pass, with no
fabricated observation. Context and reached-control summaries come from the same selected
analyses, not a second collector invocation.

## Finite policy evolution

Ordinary implementation repairs code against the approved policy. If the task cannot fit, report
the architectural conflict rather than weakening a rule to obtain a pass. A policy-only proposal
starts from the approved target, not a branch already carrying implementation changes.

Each adopted state must pass. If neither source relocation nor replacement policy can safely go
first, a reviewed policy-only bridge can recognize both exact old/new component paths. A separate
code-only change moves the source, then a policy-only tightening removes the old selector. No
automatic wildcard permission or mixed atomic exception is introduced. If a safe bounded sequence
cannot be established, the next action is an owner decision, not an automatic retry or baseline
edit. Only authorized adoption through the consumer's workflow establishes the next approved
baseline.

## Snapshot and execution boundary

The installed Git/toolchain and operator's normal Git metadata are trusted; candidate source is
data. This is not a sandbox for attacker-supplied .git directories or a same-user tamper-proof
system. Native Git integration owns raw source reads, path/mode validation, exact private snapshot
creation and cleanup. It does not own classification, policy meaning or approval.

The caller's staged index, including normal, locked/partial-commit and linked-worktree selection,
must be copied exactly into private metadata. Invalid or changing selection never falls back to a
different index. All index-loading operations run against the private copy because even source
split-index reads can freshen shared-index metadata. Private cone-sparse settings and a private
parseable pattern preserve sparse-directory records during native enumeration from an empty neutral
cwd. Those records are rejected, independently of source sparse settings. No binary index parser or
blanket sparse-configuration rejection is used. Raw indexed blobs and any cached tree closure
are independently copied into fully private object storage with verified identities. No source
alternates, hardlinks or symlinks are shared with a private write operation.

The complete pre-write private index map must equal the generated tree map. Intent-to-add entries
omitted by native tree generation cannot silently disappear; genuine staged empty files remain
supported. Unsupported modes/states, unsafe paths, missing objects or changed source identity are
non-pass. Snapshot materialization never uses checkout/archive, source hooks/filters, replacement
refs, lazy fetch or original index/object writes.

Source bytes, index, refs, config, object inventory/inode/size/mtime/ctime stay unchanged. Normal
read atime updates and declared existing Go caches are outside this no-write claim. Materialized
input must remain the verified snapshot through analysis. Cleanup removes only the newly owned
private root, including on failure/cancellation, never user source or another operation's files.

## Governing controls and consumer ownership

Go input knowledge belongs to the existing Go adapter, not Git or the domain. Protect actual
selected module/workspace/resolver/source-boundary inputs and explicit caller controls. Compare
the union of reached inputs across both complete snapshots. A newly reached but identical declared
replacement is not itself a control edit; inactive fixture metadata is not universally locked.
Adding/removing a nested module boundary that can prune selected source must be detected. Unknown
required influence is incomplete, not guessed away.

TypeScript input knowledge likewise belongs to its facts adapter. Reuse validated selected,
inherited and referenced configs, reached package/workspace manifests and relevant absent
manifest/binding probes. Compare both snapshots' reached-control union so a deleted or newly nearer
manifest cannot disappear from review. Ordinary source targets, source-directory entries and the
changed source roster are not blanket control paths. Unknown required influence stays incomplete.
Existing Git snapshot mode support is unchanged, including safe refusal of unsupported modes.

The repository owner supplies trusted mandatory checking, protected target branches, sufficient
policy/control/workflow/ownership coverage, independent owner review, approval freshness and agent/
bypass credential separation. An agent must not gain policy approval merely by submitting two PRs.
Native path-based review may over-review formatting without changing Valado's semantic
classification. Provider limitations and authorized bypass actors remain explicit; the CLI does not
query approval, configure protections or claim that an approved architecture is necessarily good
design.

`internal/domain/changeguard` owns pure classification and readiness/reviewability invariants.
It evaluates complete facts and derives one decision without Git, Go execution, transport types or
provider authority. The application cannot assert separate readiness flags that contradict it.
`internal/application/changeguard` owns consumed ports, validated requests, cohesive evidence
assessment collaborators and snapshot lifecycle. Native Git/filesystem checks remain in their Git
adapter; reached native Go inputs remain in the Go adapter. `cmd/di` alone composes.

The JSON adapter owns one guard wire DTO graph, reusing existing summary/finding/difference shapes.
Behavior tests decode that graph rather than redeclaring it. Independent wire assertions protect
consumer-visible naming, omission, arrays and canonical output. JSON tags do not belong on domain
values. Each boundary validates its own invariants once; inner code trusts those validated values.
Domain analysis and its stream contract receive no Git/provider concerns or fabricated evidence.
