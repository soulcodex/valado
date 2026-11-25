package policydiff

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/soulcodex/valado/internal/adapters/manifest"
	appanalysis "github.com/soulcodex/valado/internal/application/analysis"
	"github.com/soulcodex/valado/internal/application/configcheck"
	"github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

var testEvaluationTime = time.Date(2026, 11, 24, 12, 0, 0, 0, time.UTC)

const basePolicy = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  application: {paths: ["internal/app/**"]}
  domain: {paths: ["internal/{context}/domain/**"]}
  infrastructure: {paths: ["internal/infrastructure/**"]}
  criteria: {imports: {exact: example.com/criteria}}
  shared: {paths: ["pkg/shared/**"]}
  unused: {paths: ["pkg/unused/**"]}
capabilities:
  shared-utils:
    target: shared
    go: {package: example.com/app/pkg/shared, functions: [Run, Format]}
    reason: Shared utilities are the supported value boundary.
    owner: platform-team
    reference: ARCH-1
  audit-utils:
    target: shared
    go: {package: example.com/app/pkg/shared, functions: [Audit]}
    reason: Audit helpers are reviewed separately.
    owner: platform-team
    reference: ARCH-3
rules:
  - id: app-deps
    from: application
    priority: 10
    allow:
      components: [domain, infrastructure, criteria]
      capabilities: [shared-utils]
      kinds: [project, external, standard-library]
  - id: domain-pure
    from: domain
    priority: 20
    allow:
      components: [{same: domain}]
      kinds: [standard-library]
exceptions:
  - id: legacy-import
    source: application
    dependency: example.com/legacy
    reason: Temporary legacy dependency.
    owner: platform-team
    reference: ARCH-2
    expires_on: "2099-12-31"
contexts: [accounts, identity]
limits: {max_findings: 10}
`

func compilePolicy(t *testing.T, source string) policy.PolicyPlan {
	t.Helper()
	root := t.TempDir()
	config := filepath.Join(root, "valado.yaml")
	if err := os.WriteFile(config, []byte(source), 0o600); err != nil {
		t.Fatalf("write policy: %v", err)
	}
	target, err := policy.NewRepositoryTarget(root, config, "valado.yaml")
	if err != nil {
		t.Fatalf("NewRepositoryTarget: %v", err)
	}
	plan, err := manifest.Compile(t.Context(), target, testEvaluationTime)
	if err != nil {
		t.Fatalf("Compile: %v\n%s", err, source)
	}
	return plan
}

func mutate(t *testing.T, old, replacement string) string {
	t.Helper()
	if !strings.Contains(basePolicy, old) {
		t.Fatalf("base policy does not contain mutation target %q", old)
	}
	return strings.Replace(basePolicy, old, replacement, 1)
}

func TestEquivalentReorderedAndCommentedManifestsHaveNoChanges(t *testing.T) {
	first := compilePolicy(t, `apiVersion: valado.soulcodex.link/v1alpha1
components:
  application: {paths: ["internal/app/**"]}
  domain: {paths: ["internal/domain/**"]}
rules:
  - id: app-deps
    from: application
    allow: {components: [domain], kinds: [project]}
limits: {max_findings: 10}
`)
	second := compilePolicy(t, `# Comments and map order do not change semantics.
limits:
  max_findings: 10
components:
  domain:
    paths:
      - 'internal/domain/**'
  application:
    paths: ["internal/app/**"]
rules:
  - allow:
      kinds:
        - project
      components:
        - domain
    from: application
    id: app-deps
    kind: standard
apiVersion: "valado.soulcodex.link/v1alpha1"
`)
	if first.Hash() != second.Hash() {
		t.Fatalf("equivalent policies hash differently: %s != %s", first.Hash(), second.Hash())
	}
	if changes := comparePlans(first, second); len(changes) != 0 {
		t.Fatalf("equivalent policies produced changes: %+v", changes)
	}
}

func TestSemanticChangesCoverEveryEntityClass(t *testing.T) {
	tests := []struct {
		name        string
		old         string
		replacement string
		entity      EntityType
		action      Action
	}{
		{
			name:        "component path",
			old:         `application: {paths: ["internal/app/**"]}`,
			replacement: `application: {paths: ["cmd/app/**"]}`,
			entity:      EntityComponent,
			action:      ActionChanged,
		},
		{
			name:        "component added",
			old:         "components:\n",
			replacement: "components:\n  extra: {paths: [\"pkg/extra/**\"]}\n",
			entity:      EntityComponent,
			action:      ActionAdded,
		},
		{
			name:        "component removed",
			old:         "  unused: {paths: [\"pkg/unused/**\"]}\n",
			replacement: "",
			entity:      EntityComponent,
			action:      ActionRemoved,
		},
		{
			name:        "rule priority",
			old:         "priority: 10",
			replacement: "priority: 11",
			entity:      EntityRule,
			action:      ActionChanged,
		},
		{
			name:        "allow component added",
			old:         "components: [domain, infrastructure, criteria]",
			replacement: "components: [domain, infrastructure, criteria, unused]",
			entity:      EntityAllowEntry,
			action:      ActionAdded,
		},
		{
			name:        "allow same and component distinction",
			old:         "components: [domain, infrastructure, criteria]",
			replacement: "components: [{same: application}, infrastructure, criteria]",
			entity:      EntityAllowEntry,
			action:      ActionAdded,
		},
		{
			name:        "allow capability added",
			old:         "capabilities: [shared-utils]",
			replacement: "capabilities: [shared-utils, audit-utils]",
			entity:      EntityAllowEntry,
			action:      ActionAdded,
		},
		{
			name:        "allow kind removed",
			old:         "kinds: [project, external, standard-library]",
			replacement: "kinds: [project, external]",
			entity:      EntityAllowEntry,
			action:      ActionRemoved,
		},
		{
			name:        "capability reason",
			old:         "reason: Shared utilities are the supported value boundary.",
			replacement: "reason: Candidate reason metadata.",
			entity:      EntityCapability,
			action:      ActionChanged,
		},
		{
			name:        "exception expiry",
			old:         `expires_on: "2099-12-31"`,
			replacement: `expires_on: "2099-12-30"`,
			entity:      EntityException,
			action:      ActionChanged,
		},
		{
			name:        "contexts",
			old:         "contexts: [accounts, identity]",
			replacement: "contexts: [accounts]",
			entity:      EntityContexts,
			action:      ActionChanged,
		},
		{
			name:        "limits",
			old:         "limits: {max_findings: 10}",
			replacement: "limits: {max_findings: 11}",
			entity:      EntityLimits,
			action:      ActionChanged,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			base := compilePolicy(t, basePolicy)
			candidate := compilePolicy(t, mutate(t, test.old, test.replacement))
			if base.Hash() == candidate.Hash() {
				t.Fatal("mutation did not change the semantic policy hash")
			}
			changes := comparePlans(base, candidate)
			if len(changes) == 0 {
				t.Fatal("semantic hash difference produced no change record")
			}
			found := false
			for _, change := range changes {
				if change.Entity == test.entity && change.Action == test.action {
					found = true
				}
			}
			if !found {
				t.Fatalf("changes = %+v, want %s %s", changes, test.action, test.entity)
			}
		})
	}
}

func TestRuleFragmentDoesNotDuplicateAllowEntries(t *testing.T) {
	base := compilePolicy(t, basePolicy)
	candidate := compilePolicy(t, mutate(t,
		"components: [domain, infrastructure, criteria]",
		"components: [{same: application}, infrastructure, criteria]",
	))
	changes := comparePlans(base, candidate)
	foundSame := false
	for _, change := range changes {
		switch change.Entity {
		case EntityRule:
			if change.Before != nil && change.Before.Rule == nil {
				t.Fatalf("rule change carries a non-rule fragment: %+v", change)
			}
		case EntityAllowEntry:
			if change.After != nil && change.After.AllowEntry != nil &&
				change.After.AllowEntry.Target != nil &&
				change.After.AllowEntry.Target.Same == "application" {
				foundSame = true
			}
		}
	}
	if !foundSame {
		t.Fatalf("changes = %+v, want an added same(application) allow entry", changes)
	}
}

func TestMetadataChangeUsesSafeFingerprint(t *testing.T) {
	base := compilePolicy(t, basePolicy)
	candidate := compilePolicy(t, mutate(t,
		"reason: Shared utilities are the supported value boundary.",
		"reason: /Users/private/secret reason text",
	))
	changes := comparePlans(base, candidate)
	if len(changes) != 1 || changes[0].Entity != EntityCapability || changes[0].Action != ActionChanged {
		t.Fatalf("changes = %+v, want one changed capability", changes)
	}
	before := changes[0].Before.Capability
	after := changes[0].After.Capability
	if before.ReasonHash == "" || after.ReasonHash == "" || before.ReasonHash == after.ReasonHash {
		t.Fatalf("reason fingerprints = %q, %q", before.ReasonHash, after.ReasonHash)
	}
	rendered := before.ReasonHash + after.ReasonHash
	if strings.Contains(rendered, "Users") || strings.Contains(rendered, "secret") {
		t.Fatalf("free text leaked into a fragment: %s", rendered)
	}
}

func TestLimitsChangeRemainsVisibleUnderItsOwnBound(t *testing.T) {
	base := compilePolicy(t, `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app: {paths: ["internal/app/**"]}
  domain: {paths: ["internal/domain/**"]}
rules:
  - id: app-deps
    from: app
    allow: {components: [domain], kinds: [project]}
limits: {max_findings: 1}
`)
	candidate := compilePolicy(t, `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app: {paths: ["cmd/app/**"]}
  domain: {paths: ["pkg/domain/**"]}
rules:
  - id: app-deps
    from: app
    priority: 1
    allow: {components: [domain], kinds: [project, standard-library]}
limits: {max_findings: 5}
`)
	full := comparePlans(base, candidate)
	if len(full) < 4 {
		t.Fatalf("expected several semantic changes, got %d: %+v", len(full), full)
	}
	check := configcheckForPlans(t, map[string]sidePolicy{
		"base":      {plan: base},
		"candidate": {plan: candidate},
	}, &passAdapter{})
	diff, err := New(Dependencies{Checks: check})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	result, err := diff.CompareAt(t.Context(), Request{BaseRoot: "base", CandidateRoot: "candidate"}, testEvaluationTime)
	if err != nil {
		t.Fatalf("CompareAt: %v", err)
	}
	if result.State() != domainanalysis.StatePass {
		t.Fatalf("state = %s, want pass; findings = %+v", result.State(), result.Findings())
	}
	if result.Summary().Changes() != len(full) {
		t.Fatalf("summary changes = %d, want %d", result.Summary().Changes(), len(full))
	}
	if !result.Summary().Truncated() {
		t.Fatal("summary is not truncated under a bound of one")
	}
	changes := result.Changes()
	if len(changes) != 1 || changes[0].Entity != EntityLimits {
		t.Fatalf("retained changes = %+v, want the limits change", changes)
	}
}

func TestComparisonIsDeterministic(t *testing.T) {
	base := compilePolicy(t, basePolicy)
	candidate := compilePolicy(t, mutate(t,
		"components: [domain, infrastructure, criteria]",
		"components: [domain, infrastructure, criteria, unused]",
	))
	first := comparePlans(base, candidate)
	second := comparePlans(base, candidate)
	if len(first) != len(second) {
		t.Fatalf("change counts differ: %d != %d", len(first), len(second))
	}
	for index := range first {
		if first[index].Entity != second[index].Entity ||
			first[index].Identity != second[index].Identity ||
			first[index].Action != second[index].Action {
			t.Fatalf("change %d differs: %+v != %+v", index, first[index], second[index])
		}
	}
	for index := 1; index < len(first); index++ {
		if changeLess(first[index], first[index-1]) {
			t.Fatalf("changes are not sorted at %d: %+v", index, first)
		}
	}
}

type sidePolicy struct {
	plan    policy.PolicyPlan
	failure *configcheck.Failure
	at      time.Time
}

type sideTargetResolver struct {
	targets map[string]policy.RepositoryTarget
}

func (r sideTargetResolver) ResolveRead(
	_ context.Context,
	request port.TargetRequest,
) (policy.RepositoryTarget, *port.Failure) {
	target, ok := r.targets[request.Root]
	if !ok {
		return policy.RepositoryTarget{}, nil
	}
	return target, nil
}

type sideManifestCompiler struct {
	policies map[string]*sidePolicy
	seen     map[string]time.Time
}

func (c sideManifestCompiler) Compile(
	_ context.Context,
	target policy.RepositoryTarget,
	at time.Time,
) (policy.PolicyPlan, *configcheck.Failure) {
	entry, ok := c.policies[target.Root()]
	if !ok {
		return policy.PolicyPlan{}, nil
	}
	entry.at = at
	if c.seen != nil {
		c.seen[target.Root()] = at
	}
	return entry.plan, entry.failure
}

type passAdapter struct {
	describeErr error
	analyzeErr  error
}

func (a *passAdapter) Describe(context.Context) (domainanalysis.AdapterCapabilities, error) {
	if a.describeErr != nil {
		return domainanalysis.AdapterCapabilities{}, a.describeErr
	}
	identity, err := domainanalysis.NewAdapterIdentity("go", "v1")
	if err != nil {
		return domainanalysis.AdapterCapabilities{}, err
	}
	return domainanalysis.NewAdapterCapabilities(identity, true)
}

func (a *passAdapter) Analyze(
	ctx context.Context,
	_ domainanalysis.AnalysisRequest,
	sink port.AnalysisRecordSink,
) (domainanalysis.AnalysisSummary, error) {
	if a.analyzeErr != nil {
		return domainanalysis.AnalysisSummary{}, a.analyzeErr
	}
	start := domainanalysis.NewAnalysisStartRecord(0)
	frame, err := appanalysis.CanonicalFrame(start)
	if err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	hasher := sha256.New()
	if _, err := hasher.Write(frame); err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	digest, err := domainanalysis.ParseRecordDigest(hex.EncodeToString(hasher.Sum(nil)))
	if err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	counts, err := domainanalysis.NewRecordCounts(0, 0, 0, 0, 0)
	if err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	end, err := domainanalysis.NewAnalysisEnd(digest, counts)
	if err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	if err := sink.Write(ctx, start); err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	endRecord, err := domainanalysis.NewAnalysisEndRecord(1, end)
	if err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	if err := sink.Write(ctx, endRecord); err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	return domainanalysis.NewAnalysisSummary(counts, digest)
}

func configcheckForPlans(t *testing.T, policies map[string]sidePolicy, adapter port.Adapter) *configcheck.ConfigCheck {
	t.Helper()
	check, _, _ := configcheckForPlansWithSeen(t, policies, adapter)
	return check
}

func configcheckForPlansWithSeen(t *testing.T, policies map[string]sidePolicy, adapter port.Adapter) (*configcheck.ConfigCheck, map[string]time.Time, map[string]string) {
	t.Helper()
	targets := make(map[string]policy.RepositoryTarget, len(policies))
	compilers := make(map[string]*sidePolicy, len(policies))
	for root := range policies {
		dir := t.TempDir()
		target, err := policy.NewRepositoryTarget(
			dir,
			filepath.Join(dir, "valado.yaml"),
			"valado.yaml",
		)
		if err != nil {
			t.Fatalf("NewRepositoryTarget: %v", err)
		}
		targets[root] = target
		entry := policies[root]
		compilers[target.Root()] = &entry
	}
	seen := make(map[string]time.Time, len(policies))
	targetRoots := make(map[string]string, len(policies))
	for root, target := range targets {
		targetRoots[root] = target.Root()
	}
	check, err := configcheck.New(configcheck.Dependencies{
		Targets:   sideTargetResolver{targets: targets},
		Manifests: sideManifestCompiler{policies: compilers, seen: seen},
		Adapter:   adapter,
	})
	if err != nil {
		t.Fatalf("configcheck.New: %v", err)
	}
	return check, seen, targetRoots
}

func failureFor(t *testing.T, state configcheck.FailureClass, code string) *configcheck.Failure {
	t.Helper()
	parsed, err := domainanalysis.NewCode(code)
	if err != nil {
		t.Fatalf("NewCode: %v", err)
	}
	failure := configcheck.NewFailure(state, parsed, policy.LogicalPath{}, 0, 0)
	return &failure
}

func TestCompareAggregatesSideFailuresAndNeverCompares(t *testing.T) {
	valid := compilePolicy(t, `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app: {paths: ["internal/app/**"]}
rules:
  - id: app-deps
    from: app
    allow: {kinds: [standard-library]}
limits: {max_findings: 10}
`)
	tests := []struct {
		name         string
		base         sidePolicy
		candidate    sidePolicy
		adapter      port.Adapter
		wantState    domainanalysis.ResultState
		wantFindings int
		wantBaseHash bool
		wantCandHash bool
	}{
		{
			name:         "invalid base and incomplete candidate",
			base:         sidePolicy{failure: failureFor(t, configcheck.FailureInvalidPolicy, "invalid-selector")},
			candidate:    sidePolicy{plan: valid},
			adapter:      &passAdapter{analyzeErr: errors.New("source unavailable")},
			wantState:    domainanalysis.StateInvalidPolicy,
			wantFindings: 2,
			wantCandHash: true,
		},
		{
			name:         "incomplete base and invalid candidate",
			base:         sidePolicy{plan: valid},
			candidate:    sidePolicy{failure: failureFor(t, configcheck.FailureInvalidPolicy, "invalid-selector")},
			adapter:      &passAdapter{analyzeErr: errors.New("source unavailable")},
			wantState:    domainanalysis.StateInvalidPolicy,
			wantFindings: 2,
			wantBaseHash: true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			check := configcheckForPlans(t, map[string]sidePolicy{
				"base":      test.base,
				"candidate": test.candidate,
			}, test.adapter)
			diff, err := New(Dependencies{Checks: check})
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			result, err := diff.CompareAt(t.Context(), Request{BaseRoot: "base", CandidateRoot: "candidate"}, testEvaluationTime)
			if err != nil {
				t.Fatalf("CompareAt: %v", err)
			}
			if result.State() != test.wantState {
				t.Fatalf("state = %s, want %s", result.State(), test.wantState)
			}
			if _, ok := result.Equivalent(); ok {
				t.Fatal("non-pass result claimed equivalence")
			}
			if summary := result.Summary(); summary.Changes() != 0 || summary.Truncated() {
				t.Fatalf("summary = %+v, want no comparison", summary)
			}
			if len(result.Changes()) != 0 {
				t.Fatalf("changes = %+v, want none", result.Changes())
			}
			findings := result.Findings()
			if len(findings) != test.wantFindings {
				t.Fatalf("findings = %+v, want %d", findings, test.wantFindings)
			}
			if findings[0].Side != SideBase || findings[len(findings)-1].Side != SideCandidate {
				t.Fatalf("findings lost side identification: %+v", findings)
			}
			if _, ok := result.BasePolicyHash(); ok != test.wantBaseHash {
				t.Fatalf("base hash availability = %t, want %t", ok, test.wantBaseHash)
			}
			if _, ok := result.CandidatePolicyHash(); ok != test.wantCandHash {
				t.Fatalf("candidate hash availability = %t, want %t", ok, test.wantCandHash)
			}
		})
	}
}

func TestCompareAtUsesOneEvaluationInstantForBothSides(t *testing.T) {
	base := sidePolicy{failure: failureFor(t, configcheck.FailureInvalidPolicy, "invalid-selector")}
	candidate := sidePolicy{failure: failureFor(t, configcheck.FailureIncomplete, "cancelled")}
	policies := map[string]sidePolicy{"base": base, "candidate": candidate}
	check, seen, targetRoots := configcheckForPlansWithSeen(t, policies, &passAdapter{})
	diff, err := New(Dependencies{Checks: check})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	midnight := time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)
	result, err := diff.CompareAt(t.Context(), Request{BaseRoot: "base", CandidateRoot: "candidate"}, midnight)
	if err != nil {
		t.Fatalf("CompareAt: %v", err)
	}
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("state = %s, want invalid-policy precedence", result.State())
	}
	for root := range policies {
		at, ok := seen[targetRoots[root]]
		if !ok {
			t.Fatalf("%s manifest was not evaluated", root)
		}
		if !at.Equal(midnight) {
			t.Fatalf("%s manifest evaluated at %s, want %s", root, at, midnight)
		}
	}
}

func TestCompareInvalidInvocation(t *testing.T) {
	check := configcheckForPlans(t, nil, &passAdapter{})
	diff, err := New(Dependencies{Checks: check})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	_, err = diff.CompareAt(t.Context(), Request{BaseRoot: "", CandidateRoot: "candidate"}, testEvaluationTime)
	if !errors.Is(err, port.ErrInvalidInvocation) {
		t.Fatalf("error = %v, want invalid invocation", err)
	}
}

type recordingManifestCompiler struct {
	seen map[string]time.Time
}

func (c recordingManifestCompiler) Compile(
	ctx context.Context,
	target policy.RepositoryTarget,
	at time.Time,
) (policy.PolicyPlan, *configcheck.Failure) {
	c.seen[target.Root()] = at
	return (manifest.ConfigCompiler{}).Compile(ctx, target, at)
}

func TestCompareAtUsesOneInstantForExceptionExpiry(t *testing.T) {
	const expiringPolicy = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app: {paths: ["internal/app/**"]}
rules:
  - id: app-deps
    from: app
    allow: {kinds: [project]}
exceptions:
  - id: legacy-window
    source: app
    dependency: example.com/legacy
    reason: Temporary migration window.
    owner: platform-team
    reference: ARCH-9
    expires_on: "2026-11-24"
limits: {max_findings: 10}
`
	targets := make(map[string]policy.RepositoryTarget, 2)
	for _, root := range []string{"base", "candidate"} {
		dir := t.TempDir()
		config := filepath.Join(dir, "valado.yaml")
		if err := os.WriteFile(config, []byte(expiringPolicy), 0o600); err != nil {
			t.Fatalf("write policy: %v", err)
		}
		target, err := policy.NewRepositoryTarget(dir, config, "valado.yaml")
		if err != nil {
			t.Fatalf("NewRepositoryTarget: %v", err)
		}
		targets[root] = target
	}
	seen := make(map[string]time.Time, 2)
	check, err := configcheck.New(configcheck.Dependencies{
		Targets:   sideTargetResolver{targets: targets},
		Manifests: recordingManifestCompiler{seen: seen},
		Adapter:   &passAdapter{},
	})
	if err != nil {
		t.Fatalf("configcheck.New: %v", err)
	}
	diff, err := New(Dependencies{Checks: check})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	beforeExpiry := time.Date(2026, 11, 24, 23, 59, 59, 0, time.UTC)
	result, err := diff.CompareAt(t.Context(), Request{BaseRoot: "base", CandidateRoot: "candidate"}, beforeExpiry)
	if err != nil {
		t.Fatalf("CompareAt before expiry: %v", err)
	}
	if result.State() != domainanalysis.StatePass {
		t.Fatalf("state before expiry = %s, want pass; findings = %+v", result.State(), result.Findings())
	}
	if equivalent, ok := result.Equivalent(); !ok || !equivalent {
		t.Fatalf("equivalent before expiry = %t, %t, want true", equivalent, ok)
	}

	atExpiry := time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)
	result, err = diff.CompareAt(t.Context(), Request{BaseRoot: "base", CandidateRoot: "candidate"}, atExpiry)
	if err != nil {
		t.Fatalf("CompareAt at expiry: %v", err)
	}
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("state at expiry = %s, want invalid-policy", result.State())
	}
	findings := result.Findings()
	if len(findings) != 2 {
		t.Fatalf("findings at expiry = %+v, want one per side", findings)
	}
	for _, finding := range findings {
		if finding.Code.String() != "exception-expired" {
			t.Fatalf("finding = %+v, want exception-expired", finding)
		}
	}
	for root, target := range targets {
		at, ok := seen[target.Root()]
		if !ok {
			t.Fatalf("%s side was not compiled", root)
		}
		if !at.Equal(atExpiry) {
			t.Fatalf("%s side compiled at %s, want %s", root, at, atExpiry)
		}
	}
}
