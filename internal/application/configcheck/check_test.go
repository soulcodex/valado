package configcheck_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	appanalysis "github.com/soulcodex/valado/internal/application/analysis"
	"github.com/soulcodex/valado/internal/application/configcheck"
	"github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

type targetStub struct {
	target  policy.RepositoryTarget
	failure *configcheck.Failure
}

func (s targetStub) ResolveRead(
	context.Context,
	configcheck.TargetRequest,
) (policy.RepositoryTarget, *configcheck.Failure) {
	return s.target, s.failure
}

type manifestStub struct {
	plan    policy.PolicyPlan
	failure *configcheck.Failure
}

func (s manifestStub) Compile(
	context.Context,
	policy.RepositoryTarget,
	time.Time,
) (policy.PolicyPlan, *configcheck.Failure) {
	return s.plan, s.failure
}

type adapterStub struct {
	capabilityResolution bool
	calls                int
	analyze              func(context.Context, domainanalysis.AnalysisRequest, port.AnalysisRecordSink) (domainanalysis.AnalysisSummary, error)
}

func (a *adapterStub) Describe(context.Context) (domainanalysis.AdapterCapabilities, error) {
	identity, err := domainanalysis.NewAdapterIdentity("go", "v1")
	if err != nil {
		return domainanalysis.AdapterCapabilities{}, err
	}
	return domainanalysis.NewAdapterCapabilities(identity, a.capabilityResolution)
}

func (a *adapterStub) Analyze(
	ctx context.Context,
	request domainanalysis.AnalysisRequest,
	sink port.AnalysisRecordSink,
) (domainanalysis.AnalysisSummary, error) {
	a.calls++
	return a.analyze(ctx, request, sink)
}

func mustCode(t *testing.T, value string) domainanalysis.Code {
	t.Helper()
	code, err := domainanalysis.NewCode(value)
	if err != nil {
		t.Fatalf("NewCode(%q): %v", value, err)
	}
	return code
}

func TestConfigCheckLocationRejectsRootUnit(t *testing.T) {
	if _, err := configcheck.NewLocation(policy.NewRootLogicalPath(), 1, 0); err == nil {
		t.Fatal("config check location accepted the repository root unit")
	}
}

func mustLogicalPath(t *testing.T, value string) policy.LogicalPath {
	t.Helper()
	logical, err := policy.NewLogicalPath(value)
	if err != nil {
		t.Fatalf("NewLogicalPath(%q): %v", value, err)
	}
	return logical
}

func mustDependency(t *testing.T, idValue string, kind domainanalysis.DependencyKind) domainanalysis.Dependency {
	t.Helper()
	id, err := domainanalysis.NewDependencyID(idValue)
	if err != nil {
		t.Fatalf("NewDependencyID(%q): %v", idValue, err)
	}
	dependency, err := domainanalysis.NewDependency(id, kind)
	if err != nil {
		t.Fatalf("NewDependency: %v", err)
	}
	return dependency
}

func repositoryTarget(t *testing.T) policy.RepositoryTarget {
	t.Helper()
	root := t.TempDir()
	target, err := policy.NewRepositoryTarget(
		root,
		filepath.Join(root, "valado.yaml"),
		"valado.yaml",
	)
	if err != nil {
		t.Fatalf("NewRepositoryTarget: %v", err)
	}
	return target
}

func testPlan(t *testing.T, maxFindings int, withCapability bool) policy.PolicyPlan {
	t.Helper()
	selector, err := policy.ParseSelector("internal/**")
	if err != nil {
		t.Fatalf("ParseSelector: %v", err)
	}
	componentName, err := policy.NewComponentName("application")
	if err != nil {
		t.Fatalf("NewComponentName: %v", err)
	}
	component, err := policy.NewPathComponent(componentName, []policy.Selector{selector})
	if err != nil {
		t.Fatalf("NewPathComponent: %v", err)
	}
	limits, err := policy.NewLimits(maxFindings)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	ruleID, err := policy.NewRuleID("application-deps")
	if err != nil {
		t.Fatalf("NewRuleID: %v", err)
	}
	allow, err := policy.NewAllow(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewAllow: %v", err)
	}
	rule, err := policy.NewRule(ruleID, componentName, 0, policy.RuleKindStandard, allow)
	if err != nil {
		t.Fatalf("NewRule: %v", err)
	}
	input := policy.PolicyPlanInput{
		Components: []policy.Component{component},
		Rules:      []policy.Rule{rule},
		Limits:     limits,
	}
	if withCapability {
		capabilityName, err := policy.NewCapabilityName("run-entrypoint")
		if err != nil {
			t.Fatalf("NewCapabilityName: %v", err)
		}
		packagePath, err := policy.NewDependencyRef("example.com/app/internal/app")
		if err != nil {
			t.Fatalf("NewDependencyRef: %v", err)
		}
		capability, err := policy.NewCapability(
			capabilityName,
			componentName,
			packagePath,
			[]string{"Run"},
			"Invoke the contained entrypoint.",
			"platform-team",
			"ARCH-123",
		)
		if err != nil {
			t.Fatalf("NewCapability: %v", err)
		}
		input.Capabilities = []policy.Capability{capability}
	}
	plan, err := policy.NewPolicyPlan(input)
	if err != nil {
		t.Fatalf("NewPolicyPlan: %v", err)
	}
	return plan
}

func failurePointer(failure configcheck.Failure) *configcheck.Failure {
	return &failure
}

func newCheck(t *testing.T, targets configcheck.TargetResolver, manifests configcheck.ManifestCompiler, adapter port.Adapter) *configcheck.ConfigCheck {
	t.Helper()
	check, err := configcheck.New(configcheck.Dependencies{
		Targets:   targets,
		Manifests: manifests,
		Adapter:   adapter,
	})
	if err != nil {
		t.Fatalf("configcheck.New: %v", err)
	}
	return check
}

func mustCapabilityMember(
	t *testing.T,
	name string,
	kind domainanalysis.CapabilityObjectKind,
) domainanalysis.CapabilityMember {
	t.Helper()
	member, err := domainanalysis.NewCapabilityMember(name, kind)
	if err != nil {
		t.Fatalf("NewCapabilityMember(%q): %v", name, err)
	}
	return member
}

func capabilityPackageRecord(
	t *testing.T,
	sequence domainanalysis.RecordSequence,
	packagePath string,
	kind domainanalysis.DependencyKind,
	target string,
	members ...domainanalysis.CapabilityMember,
) domainanalysis.AnalysisRecord {
	t.Helper()
	dependency := mustDependency(t, packagePath, kind)
	parsed, err := policy.NewDependencyRef(packagePath)
	if err != nil {
		t.Fatalf("NewDependencyRef(%q): %v", packagePath, err)
	}
	targetUnit := policy.LogicalPath{}
	if target != "" {
		targetUnit = mustLogicalPath(t, target)
	}
	capabilityPackage, err := domainanalysis.NewCapabilityPackage(parsed, dependency, targetUnit, members)
	if err != nil {
		t.Fatalf("NewCapabilityPackage: %v", err)
	}
	record, err := domainanalysis.NewCapabilityPackageRecord(sequence, capabilityPackage)
	if err != nil {
		t.Fatalf("NewCapabilityPackageRecord: %v", err)
	}
	return record
}

func TestValidateAtReturnsTheExactValidatedPlanOnlyForPass(t *testing.T) {
	target := repositoryTarget(t)
	plan := testPlan(t, 10, false)
	adapter := &adapterStub{analyze: func(ctx context.Context, _ domainanalysis.AnalysisRequest, sink port.AnalysisRecordSink) (domainanalysis.AnalysisSummary, error) {
		return writeVerifiedStream(ctx, sink, []domainanalysis.AnalysisRecord{
			domainanalysis.NewAnalysisStartRecord(0),
		})
	}}
	check := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, adapter)
	at := time.Date(2026, 11, 24, 12, 0, 0, 0, time.UTC)

	validation, err := check.ValidateAt(t.Context(), configcheck.Request{}, at)
	if err != nil {
		t.Fatalf("ValidateAt: %v", err)
	}
	if validation.Result().State() != domainanalysis.StatePass {
		t.Fatalf("State() = %q, want pass", validation.Result().State())
	}
	validated, ok := validation.Plan()
	if !ok {
		t.Fatal("pass validation did not return its plan")
	}
	if validated.Hash() != plan.Hash() {
		t.Fatalf("plan hash = %s, want %s", validated.Hash(), plan.Hash())
	}

	code := mustCode(t, "invalid-selector")
	failure := configcheck.NewFailure(configcheck.FailureInvalidPolicy, code, policy.LogicalPath{}, 0, 0)
	failing := newCheck(t, targetStub{target: target}, manifestStub{failure: &failure}, &adapterStub{})
	validation, err = failing.ValidateAt(t.Context(), configcheck.Request{}, at)
	if err != nil {
		t.Fatalf("ValidateAt failure: %v", err)
	}
	if validation.Result().State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("State() = %q, want invalid-policy", validation.Result().State())
	}
	if _, ok := validation.Plan(); ok {
		t.Fatal("non-pass validation returned a plan")
	}
}

func TestCheckMapsTargetFailureToSafeCompletedResult(t *testing.T) {
	code := mustCode(t, "root-missing")
	targets := targetStub{failure: failurePointer(configcheck.NewFailure(
		configcheck.FailureIncomplete, code, policy.LogicalPath{}, 0, 0,
	))}
	check := newCheck(t, targets, manifestStub{}, &adapterStub{})

	result, err := check.Check(t.Context(), configcheck.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateIncomplete {
		t.Fatalf("State() = %q, want incomplete", result.State())
	}
	if _, ok := result.PolicyHash(); ok {
		t.Fatal("target failure exposed a policy hash")
	}
	if _, ok := result.Config(); ok {
		t.Fatal("target failure exposed config provenance")
	}
	if _, ok := result.Report(); ok {
		t.Fatal("target failure exposed a report")
	}
	counts := result.Summary().Counts()
	if counts.Units != 0 || counts.Edges != 0 || counts.Incomplete != 1 || counts.InvalidPolicy != 0 {
		t.Fatalf("summary counts = %+v, want zero units/edges and one incomplete", counts)
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "root-missing" {
		t.Fatalf("findings = %+v, want one root-missing finding", findings)
	}
	if strings.Contains(findings[0].Message().String(), "/") {
		t.Fatalf("message contains a path: %q", findings[0].Message())
	}
}

func TestCheckMapsManifestFailureWithSafeLocation(t *testing.T) {
	target := repositoryTarget(t)
	code := mustCode(t, "invalid-selector")
	location := mustLogicalPath(t, "valado.yaml")
	targets := targetStub{target: target}
	manifests := manifestStub{failure: failurePointer(configcheck.NewFailure(
		configcheck.FailureInvalidPolicy, code, location, 4, 12,
	))}
	check := newCheck(t, targets, manifests, &adapterStub{})

	result, err := check.Check(t.Context(), configcheck.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("State() = %q, want invalid-policy", result.State())
	}
	if _, ok := result.PolicyHash(); ok {
		t.Fatal("manifest failure exposed a policy hash")
	}
	config, ok := result.Config()
	if !ok || config.String() != "valado.yaml" {
		t.Fatalf("Config() = %q, %v, want valado.yaml", config, ok)
	}
	if _, ok := result.Report(); ok {
		t.Fatal("manifest failure exposed a report")
	}
	counts := result.Summary().Counts()
	if counts.InvalidPolicy != 1 || counts.Incomplete != 0 {
		t.Fatalf("summary counts = %+v, want one invalid-policy", counts)
	}
	findings := result.Findings()
	if len(findings) != 1 {
		t.Fatalf("findings = %+v, want one finding", findings)
	}
	findingLocation, ok := findings[0].Location()
	if !ok || findingLocation.Path().String() != "valado.yaml" ||
		findingLocation.Line() != 4 || findingLocation.Column() != 12 {
		t.Fatalf("finding location = %+v, %v, want valado.yaml:4:12", findingLocation, ok)
	}
	if strings.Contains(findings[0].Message().String(), "absolute") {
		t.Fatalf("message leaked selector text: %q", findings[0].Message())
	}
}

func TestCheckMapsCancelledManifestToIncomplete(t *testing.T) {
	target := repositoryTarget(t)
	code := mustCode(t, "cancelled")
	targets := targetStub{target: target}
	manifests := manifestStub{failure: failurePointer(configcheck.NewFailure(
		configcheck.FailureIncomplete, code, target.ConfigProvenance(), 0, 0,
	))}
	check := newCheck(t, targets, manifests, &adapterStub{})

	result, err := check.Check(t.Context(), configcheck.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateIncomplete {
		t.Fatalf("State() = %q, want incomplete", result.State())
	}
	if counts := result.Summary().Counts(); counts.Incomplete != 1 || counts.InvalidPolicy != 0 {
		t.Fatalf("summary counts = %+v, want one incomplete", counts)
	}
}

func TestCheckRejectsUnsupportedDeclaredCapabilityBeforeAnalysis(t *testing.T) {
	target := repositoryTarget(t)
	plan := testPlan(t, 10, true)
	adapter := &adapterStub{capabilityResolution: false}
	check := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, adapter)

	result, err := check.Check(t.Context(), configcheck.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("State() = %q, want invalid-policy", result.State())
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "adapter-capability-unavailable" {
		t.Fatalf("findings = %+v, want adapter-capability-unavailable", findings)
	}
	if adapter.calls != 0 {
		t.Fatalf("Analyze called %d times, want 0", adapter.calls)
	}
	if hash, ok := result.PolicyHash(); !ok || hash != plan.Hash() {
		t.Fatalf("PolicyHash() = %q, %v, want compiled hash", hash, ok)
	}
	if config, ok := result.Config(); !ok || config != target.ConfigProvenance() {
		t.Fatalf("Config() = %q, %v, want target provenance", config, ok)
	}
	if counts := result.Summary().Counts(); counts.InvalidPolicy != 1 {
		t.Fatalf("summary counts = %+v, want one invalid-policy", counts)
	}
}

func TestCheckRunsCapabilityAwareAdapterWithTypedRequests(t *testing.T) {
	target := repositoryTarget(t)
	plan := testPlan(t, 10, true)
	adapter := &adapterStub{capabilityResolution: true}
	var requests []domainanalysis.CapabilityRequest
	adapter.analyze = func(ctx context.Context, request domainanalysis.AnalysisRequest, sink port.AnalysisRecordSink) (domainanalysis.AnalysisSummary, error) {
		requests = request.Capabilities()
		capability := capabilityPackageRecord(
			t,
			1,
			"example.com/app/internal/app",
			domainanalysis.DependencyProject,
			"internal/app",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
		)
		return writeVerifiedStream(ctx, sink, []domainanalysis.AnalysisRecord{
			domainanalysis.NewAnalysisStartRecord(0),
			capability,
		})
	}
	check := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, adapter)

	result, err := check.Check(t.Context(), configcheck.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StatePass {
		t.Fatalf("State() = %q, want pass (%+v)", result.State(), result.Findings())
	}
	if len(requests) != 1 || requests[0].Name().String() != "run-entrypoint" {
		t.Fatalf("capability requests = %+v, want run-entrypoint", requests)
	}
	if got := requests[0].Functions(); len(got) != 1 || got[0] != "Run" {
		t.Fatalf("capability functions = %v, want [Run]", got)
	}
}

func runCapabilityConfigCheck(
	t *testing.T,
	records ...domainanalysis.AnalysisRecord,
) configcheck.Result {
	t.Helper()
	return runConfigCheckWithPlan(t, testPlan(t, 10, true), records...)
}

func runConfigCheckWithPlan(
	t *testing.T,
	plan policy.PolicyPlan,
	records ...domainanalysis.AnalysisRecord,
) configcheck.Result {
	t.Helper()
	target := repositoryTarget(t)
	adapter := &adapterStub{capabilityResolution: true}
	adapter.analyze = func(
		ctx context.Context,
		_ domainanalysis.AnalysisRequest,
		sink port.AnalysisRecordSink,
	) (domainanalysis.AnalysisSummary, error) {
		body := append(
			[]domainanalysis.AnalysisRecord{domainanalysis.NewAnalysisStartRecord(0)},
			records...,
		)
		return writeVerifiedStream(ctx, sink, body)
	}
	check := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, adapter)
	result, err := check.Check(t.Context(), configcheck.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	return result
}

func externalCapabilityPlan(
	t *testing.T,
	targetComponent, packagePath string,
) policy.PolicyPlan {
	t.Helper()
	selector, err := policy.ParseSelector("internal/**")
	if err != nil {
		t.Fatalf("ParseSelector: %v", err)
	}
	applicationName, err := policy.NewComponentName("application")
	if err != nil {
		t.Fatalf("NewComponentName: %v", err)
	}
	application, err := policy.NewPathComponent(applicationName, []policy.Selector{selector})
	if err != nil {
		t.Fatalf("NewPathComponent: %v", err)
	}
	libraryName, err := policy.NewComponentName("library")
	if err != nil {
		t.Fatalf("NewComponentName: %v", err)
	}
	libraryImport, err := policy.NewDependencyRef("example.com/library")
	if err != nil {
		t.Fatalf("NewDependencyRef: %v", err)
	}
	library, err := policy.NewExactImportComponent(libraryName, libraryImport)
	if err != nil {
		t.Fatalf("NewExactImportComponent: %v", err)
	}
	otherName, err := policy.NewComponentName("other")
	if err != nil {
		t.Fatalf("NewComponentName: %v", err)
	}
	otherImport, err := policy.NewDependencyRef("example.com/other")
	if err != nil {
		t.Fatalf("NewDependencyRef: %v", err)
	}
	other, err := policy.NewExactImportComponent(otherName, otherImport)
	if err != nil {
		t.Fatalf("NewExactImportComponent: %v", err)
	}
	capabilityName, err := policy.NewCapabilityName("library-functions")
	if err != nil {
		t.Fatalf("NewCapabilityName: %v", err)
	}
	target, err := policy.NewComponentName(targetComponent)
	if err != nil {
		t.Fatalf("NewComponentName: %v", err)
	}
	capabilityPackage, err := policy.NewDependencyRef(packagePath)
	if err != nil {
		t.Fatalf("NewDependencyRef: %v", err)
	}
	capability, err := policy.NewCapability(
		capabilityName,
		target,
		capabilityPackage,
		[]string{"Run"},
		"Invoke the shared library function.",
		"platform-team",
		"ARCH-10",
	)
	if err != nil {
		t.Fatalf("NewCapability: %v", err)
	}
	limits, err := policy.NewLimits(10)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	plan, err := policy.NewPolicyPlan(policy.PolicyPlanInput{
		Components:   []policy.Component{application, library, other},
		Capabilities: []policy.Capability{capability},
		Limits:       limits,
	})
	if err != nil {
		t.Fatalf("NewPolicyPlan: %v", err)
	}
	return plan
}

func TestCheckAcceptsExactImportExternalCapability(t *testing.T) {
	plan := externalCapabilityPlan(t, "library", "example.com/library")
	result := runConfigCheckWithPlan(t, plan,
		capabilityPackageRecord(
			t, 1,
			"example.com/library",
			domainanalysis.DependencyExternal,
			"",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
		),
	)
	if result.State() != domainanalysis.StatePass {
		t.Fatalf("State() = %q (%+v)", result.State(), result.Findings())
	}
	if counts := result.Summary().Counts(); counts.InvalidPolicy != 0 || counts.Incomplete != 0 {
		t.Fatalf("counts = %+v", counts)
	}
}

func TestCheckRejectsExternalCapabilityTargetMismatch(t *testing.T) {
	plan := externalCapabilityPlan(t, "library", "example.com/other")
	result := runConfigCheckWithPlan(t, plan,
		capabilityPackageRecord(
			t, 1,
			"example.com/other",
			domainanalysis.DependencyExternal,
			"",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
		),
	)
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("State() = %q", result.State())
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "capability-target-mismatch" {
		t.Fatalf("findings = %+v, want capability-target-mismatch", findings)
	}
}

func TestCheckRejectsDuplicateExternalCapabilityCandidates(t *testing.T) {
	plan := externalCapabilityPlan(t, "library", "example.com/library")
	result := runConfigCheckWithPlan(t, plan,
		capabilityPackageRecord(
			t, 1,
			"example.com/library",
			domainanalysis.DependencyExternal,
			"",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
		),
		capabilityPackageRecord(
			t, 2,
			"example.com/library",
			domainanalysis.DependencyExternal,
			"",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
		),
	)
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("State() = %q", result.State())
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "capability-package-ambiguous" {
		t.Fatalf("findings = %+v, want capability-package-ambiguous", findings)
	}
}

func TestCheckRejectsMissingCapabilityFunction(t *testing.T) {
	result := runCapabilityConfigCheck(t,
		capabilityPackageRecord(
			t, 1,
			"example.com/app/internal/app",
			domainanalysis.DependencyProject,
			"internal/app",
		),
	)
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("State() = %q, want invalid-policy", result.State())
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "capability-function-missing" {
		t.Fatalf("findings = %+v, want capability-function-missing", findings)
	}
	if counts := result.Summary().Counts(); counts.InvalidPolicy != 1 {
		t.Fatalf("counts = %+v, want one invalid-policy", counts)
	}
}

func TestCheckRejectsNonFunctionCapabilityMember(t *testing.T) {
	result := runCapabilityConfigCheck(t,
		capabilityPackageRecord(
			t, 1,
			"example.com/app/internal/app",
			domainanalysis.DependencyProject,
			"internal/app",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectType),
		),
	)
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("State() = %q, want invalid-policy", result.State())
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "capability-member-not-function" {
		t.Fatalf("findings = %+v, want capability-member-not-function", findings)
	}
}

func TestCheckRejectsCapabilityTargetMismatch(t *testing.T) {
	result := runCapabilityConfigCheck(t,
		capabilityPackageRecord(
			t, 1,
			"example.com/app/internal/app",
			domainanalysis.DependencyProject,
			"app",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
		),
	)
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("State() = %q, want invalid-policy", result.State())
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "capability-target-mismatch" {
		t.Fatalf("findings = %+v, want capability-target-mismatch", findings)
	}
}

func TestCheckRejectsMissingCapabilityPackage(t *testing.T) {
	result := runCapabilityConfigCheck(t)
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("State() = %q, want invalid-policy", result.State())
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "capability-package-missing" {
		t.Fatalf("findings = %+v, want capability-package-missing", findings)
	}
}

func TestCheckRejectsAmbiguousCapabilityPackage(t *testing.T) {
	result := runCapabilityConfigCheck(t,
		capabilityPackageRecord(
			t, 1,
			"example.com/app/internal/app",
			domainanalysis.DependencyProject,
			"internal/app",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
		),
		capabilityPackageRecord(
			t, 2,
			"example.com/app/internal/app",
			domainanalysis.DependencyProject,
			"internal/util",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
		),
	)
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("State() = %q, want invalid-policy", result.State())
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "capability-package-ambiguous" {
		t.Fatalf("findings = %+v, want capability-package-ambiguous", findings)
	}
}

func TestCheckCapabilityResolutionFailureRemainsIncomplete(t *testing.T) {
	result := runCapabilityConfigCheck(t,
		mustDiagnosticRecord(
			t, 1,
			"package-type-check-failed",
			"A Go package could not be type checked",
			"internal/app/app.go",
			3,
		),
	)
	if result.State() != domainanalysis.StateIncomplete {
		t.Fatalf("State() = %q, want incomplete", result.State())
	}
	if counts := result.Summary().Counts(); counts.Incomplete != 1 || counts.InvalidPolicy != 0 {
		t.Fatalf("counts = %+v, want one incomplete and no invalid-policy", counts)
	}
}

func TestCheckPassUsesOnlyVerifiedSummary(t *testing.T) {
	target := repositoryTarget(t)
	plan := testPlan(t, 10, false)
	adapter := &adapterStub{analyze: func(ctx context.Context, _ domainanalysis.AnalysisRequest, sink port.AnalysisRecordSink) (domainanalysis.AnalysisSummary, error) {
		unit, err := domainanalysis.NewUnit(mustLogicalPath(t, "internal/app"))
		if err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		dependency := mustDependency(t, "fmt", domainanalysis.DependencyStandardLibrary)
		location, err := domainanalysis.NewLocation(mustLogicalPath(t, "internal/app/app.go"), 3)
		if err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		edge, err := domainanalysis.NewDependencyEdge(
			unit.LogicalPath(),
			dependency,
			policy.LogicalPath{},
			location,
		)
		if err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		unitRecord, err := domainanalysis.NewUnitRecord(1, unit)
		if err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		edgeRecord, err := domainanalysis.NewDependencyEdgeRecord(2, edge)
		if err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		return writeVerifiedStream(ctx, sink, []domainanalysis.AnalysisRecord{
			domainanalysis.NewAnalysisStartRecord(0),
			unitRecord,
			edgeRecord,
		})
	}}
	check := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, adapter)

	result, err := check.Check(t.Context(), configcheck.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StatePass {
		t.Fatalf("State() = %q, want pass", result.State())
	}
	counts := result.Summary().Counts()
	if counts.Units != 1 || counts.Edges != 1 || counts.Incomplete != 0 || counts.InvalidPolicy != 0 {
		t.Fatalf("summary counts = %+v, want one unit and one edge", counts)
	}
	findings := result.Findings()
	if findings == nil || len(findings) != 0 {
		t.Fatalf("Findings() = %#v, want an empty non-nil slice", findings)
	}
}

func TestCheckRetainsBoundedDiagnosticsAndExactCount(t *testing.T) {
	target := repositoryTarget(t)
	plan := testPlan(t, 1, false)
	adapter := &adapterStub{analyze: func(ctx context.Context, _ domainanalysis.AnalysisRequest, sink port.AnalysisRecordSink) (domainanalysis.AnalysisSummary, error) {
		first := mustDiagnosticRecord(t, 1, "first-code", "First diagnostic.", "internal/app/app.go", 3)
		second := mustDiagnosticRecord(t, 2, "second-code", "Second diagnostic.", "internal/app/app.go", 4)
		return writeVerifiedStream(ctx, sink, []domainanalysis.AnalysisRecord{
			domainanalysis.NewAnalysisStartRecord(0),
			first,
			second,
		})
	}}
	check := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, adapter)

	result, err := check.Check(t.Context(), configcheck.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateIncomplete {
		t.Fatalf("State() = %q, want incomplete", result.State())
	}
	counts := result.Summary().Counts()
	if counts.Incomplete != 2 || counts.Units != 0 || counts.Edges != 0 {
		t.Fatalf("summary counts = %+v, want two incomplete diagnostics", counts)
	}
	if !result.Summary().Truncated() {
		t.Fatal("Truncated() = false, want true")
	}
	if _, ok := result.Report(); ok {
		t.Fatal("diagnostic result exposed a report")
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "first-code" {
		t.Fatalf("findings = %+v, want one retained first-code finding", findings)
	}
}

func TestCheckSortsVerifiedDiagnostics(t *testing.T) {
	target := repositoryTarget(t)
	plan := testPlan(t, 10, false)
	adapter := &adapterStub{analyze: func(ctx context.Context, _ domainanalysis.AnalysisRequest, sink port.AnalysisRecordSink) (domainanalysis.AnalysisSummary, error) {
		first := mustDiagnosticRecord(t, 1, "z-code", "Zulu.", "internal/app/app.go", 3)
		second := mustDiagnosticRecord(t, 2, "a-code", "Alpha.", "internal/app/app.go", 4)
		return writeVerifiedStream(ctx, sink, []domainanalysis.AnalysisRecord{
			domainanalysis.NewAnalysisStartRecord(0),
			first,
			second,
		})
	}}
	check := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, adapter)

	result, err := check.Check(t.Context(), configcheck.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	findings := result.Findings()
	if len(findings) != 2 || findings[0].Code().String() != "a-code" || findings[1].Code().String() != "z-code" {
		t.Fatalf("findings = %+v, want sorted a-code then z-code", findings)
	}
}

func TestCheckDiscardsPartialStreamAfterVerificationFailure(t *testing.T) {
	target := repositoryTarget(t)
	plan := testPlan(t, 10, false)
	adapter := &adapterStub{analyze: func(ctx context.Context, _ domainanalysis.AnalysisRequest, sink port.AnalysisRecordSink) (domainanalysis.AnalysisSummary, error) {
		unit, err := domainanalysis.NewUnit(mustLogicalPath(t, "internal/app"))
		if err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		if err := sink.Write(ctx, domainanalysis.NewAnalysisStartRecord(0)); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		record, err := domainanalysis.NewUnitRecord(1, unit)
		if err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		if err := sink.Write(ctx, record); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		if err := sink.Write(ctx, mustDiagnosticRecord(t, 2, "import-unresolved", "A diagnostic.", "internal/app/app.go", 3)); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		return domainanalysis.AnalysisSummary{}, nil
	}}
	check := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, adapter)

	result, err := check.Check(t.Context(), configcheck.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateIncomplete {
		t.Fatalf("State() = %q, want incomplete", result.State())
	}
	counts := result.Summary().Counts()
	if counts.Units != 0 || counts.Edges != 0 || counts.Incomplete != 1 || counts.InvalidPolicy != 0 {
		t.Fatalf("summary counts = %+v, want no partial evidence", counts)
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "analysis-incomplete" {
		t.Fatalf("findings = %+v, want one analysis-incomplete finding", findings)
	}
	if hash, ok := result.PolicyHash(); !ok || hash != plan.Hash() {
		t.Fatalf("PolicyHash() = %q, %v, want compiled hash", hash, ok)
	}
}

func TestCheckMapsTargetInvalidInvocationToError(t *testing.T) {
	code := mustCode(t, "invalid-destination")
	targets := targetStub{failure: failurePointer(configcheck.NewFailure(
		configcheck.FailureInvalidInvocation, code, policy.LogicalPath{}, 0, 0,
	))}
	check := newCheck(t, targets, manifestStub{}, &adapterStub{})

	_, err := check.Check(t.Context(), configcheck.Request{})
	if !errors.Is(err, configcheck.ErrInvalidInvocation) {
		t.Fatalf("Check error = %v, want ErrInvalidInvocation", err)
	}
}

func writeVerifiedStream(
	ctx context.Context,
	sink port.AnalysisRecordSink,
	body []domainanalysis.AnalysisRecord,
) (domainanalysis.AnalysisSummary, error) {
	hasher := sha256.New()
	units, edges, diagnostics := 0, 0, 0
	capabilityPackages, capabilityUses := 0, 0
	for _, record := range body {
		frame, err := appanalysis.CanonicalFrame(record)
		if err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		if _, err := hasher.Write(frame); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		switch record.Kind() {
		case domainanalysis.RecordUnit:
			units++
		case domainanalysis.RecordDependencyEdge:
			edges++
		case domainanalysis.RecordCapabilityPackage:
			capabilityPackages++
		case domainanalysis.RecordCapabilityUse:
			capabilityUses++
		case domainanalysis.RecordDiagnostic:
			diagnostics++
		default:
		}
		if err := sink.Write(ctx, record); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
	}
	digest, err := domainanalysis.ParseRecordDigest(hex.EncodeToString(hasher.Sum(nil)))
	if err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	counts, err := domainanalysis.NewRecordCounts(units, edges, capabilityPackages, capabilityUses, diagnostics)
	if err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	end, err := domainanalysis.NewAnalysisEnd(digest, counts)
	if err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	endRecord, err := domainanalysis.NewAnalysisEndRecord(domainanalysis.RecordSequence(len(body)), end)
	if err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	if err := sink.Write(ctx, endRecord); err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	summary, err := domainanalysis.NewAnalysisSummary(counts, digest)
	if err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	return summary, nil
}

func mustDiagnosticRecord(
	t *testing.T,
	sequence domainanalysis.RecordSequence,
	codeValue, messageValue, pathValue string,
	line int,
) domainanalysis.AnalysisRecord {
	t.Helper()
	code := mustCode(t, codeValue)
	message, err := domainanalysis.NewMessage(messageValue)
	if err != nil {
		t.Fatalf("NewMessage(%q): %v", messageValue, err)
	}
	location, err := domainanalysis.NewLocation(mustLogicalPath(t, pathValue), line)
	if err != nil {
		t.Fatalf("NewLocation: %v", err)
	}
	diagnostic, err := domainanalysis.NewDiagnostic(code, message, &location)
	if err != nil {
		t.Fatalf("NewDiagnostic: %v", err)
	}
	record, err := domainanalysis.NewDiagnosticRecord(sequence, diagnostic)
	if err != nil {
		t.Fatalf("NewDiagnosticRecord: %v", err)
	}
	return record
}
