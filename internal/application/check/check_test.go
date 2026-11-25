package check_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"path/filepath"
	"testing"
	"time"

	appanalysis "github.com/soulcodex/valado/internal/application/analysis"
	"github.com/soulcodex/valado/internal/application/check"
	"github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

type targetStub struct {
	target  policy.RepositoryTarget
	failure *port.Failure
}

func (s targetStub) ResolveRead(
	context.Context,
	port.TargetRequest,
) (policy.RepositoryTarget, *port.Failure) {
	return s.target, s.failure
}

type manifestStub struct {
	plan    policy.PolicyPlan
	failure *port.Failure
}

func (s manifestStub) Compile(
	context.Context,
	policy.RepositoryTarget,
	time.Time,
) (policy.PolicyPlan, *port.Failure) {
	return s.plan, s.failure
}

type adapterStub struct {
	capabilityResolution bool
	describeErr          error
	analyze              func(context.Context, domainanalysis.AnalysisRequest, port.AnalysisRecordSink) (domainanalysis.AnalysisSummary, error)
}

func (a *adapterStub) Describe(context.Context) (domainanalysis.AdapterCapabilities, error) {
	if a.describeErr != nil {
		return domainanalysis.AdapterCapabilities{}, a.describeErr
	}
	return domainanalysis.NewAdapterCapabilities(adapterIdentity(), a.capabilityResolution)
}

func (a *adapterStub) Analyze(
	ctx context.Context,
	request domainanalysis.AnalysisRequest,
	sink port.AnalysisRecordSink,
) (domainanalysis.AnalysisSummary, error) {
	return a.analyze(ctx, request, sink)
}

func adapterIdentity() domainanalysis.AdapterIdentity {
	identity, err := domainanalysis.NewAdapterIdentity("go", "v1")
	if err != nil {
		panic(err)
	}
	return identity
}

func mustCode(t *testing.T, value string) domainanalysis.Code {
	t.Helper()
	code, err := domainanalysis.NewCode(value)
	if err != nil {
		t.Fatalf("NewCode(%q): %v", value, err)
	}
	return code
}

func TestCheckLocationRejectsRootUnit(t *testing.T) {
	if _, err := check.NewLocation(policy.NewRootLogicalPath(), 1, 0); err == nil {
		t.Fatal("check location accepted the repository root unit")
	}
}

func mustLogicalPath(t *testing.T, value string) policy.LogicalPath {
	t.Helper()
	path, err := policy.NewLogicalPath(value)
	if err != nil {
		t.Fatalf("NewLogicalPath(%q): %v", value, err)
	}
	return path
}

func mustComponentName(t *testing.T, value string) policy.ComponentName {
	t.Helper()
	name, err := policy.NewComponentName(value)
	if err != nil {
		t.Fatalf("NewComponentName(%q): %v", value, err)
	}
	return name
}

func mustRuleID(t *testing.T, value string) policy.RuleID {
	t.Helper()
	id, err := policy.NewRuleID(value)
	if err != nil {
		t.Fatalf("NewRuleID(%q): %v", value, err)
	}
	return id
}

func mustPathComponent(t *testing.T, name string, selectors ...string) policy.Component {
	t.Helper()
	parsed := make([]policy.Selector, 0, len(selectors))
	for _, value := range selectors {
		selector, err := policy.ParseSelector(value)
		if err != nil {
			t.Fatalf("ParseSelector(%q): %v", value, err)
		}
		parsed = append(parsed, selector)
	}
	component, err := policy.NewPathComponent(mustComponentName(t, name), parsed)
	if err != nil {
		t.Fatalf("NewPathComponent(%q): %v", name, err)
	}
	return component
}

func mustExactImportComponent(t *testing.T, name, importPath string) policy.Component {
	t.Helper()
	dependency, err := policy.NewDependencyRef(importPath)
	if err != nil {
		t.Fatalf("NewDependencyRef(%q): %v", importPath, err)
	}
	component, err := policy.NewExactImportComponent(mustComponentName(t, name), dependency)
	if err != nil {
		t.Fatalf("NewExactImportComponent(%q): %v", name, err)
	}
	return component
}

func mustRule(
	t *testing.T,
	id, from string,
	components []policy.TargetRef,
	kinds []policy.AllowedKind,
) policy.Rule {
	t.Helper()
	allow, err := policy.NewAllow(components, nil, kinds)
	if err != nil {
		t.Fatalf("NewAllow: %v", err)
	}
	rule, err := policy.NewRule(
		mustRuleID(t, id),
		mustComponentName(t, from),
		0,
		policy.RuleKindStandard,
		allow,
	)
	if err != nil {
		t.Fatalf("NewRule: %v", err)
	}
	return rule
}

func mustCapabilityRule(
	t *testing.T,
	id, from string,
	capabilities []string,
	kinds []policy.AllowedKind,
) policy.Rule {
	t.Helper()
	names := make([]policy.CapabilityName, 0, len(capabilities))
	for _, capability := range capabilities {
		name, err := policy.NewCapabilityName(capability)
		if err != nil {
			t.Fatalf("NewCapabilityName(%q): %v", capability, err)
		}
		names = append(names, name)
	}
	allow, err := policy.NewAllow(nil, names, kinds)
	if err != nil {
		t.Fatalf("NewAllow: %v", err)
	}
	rule, err := policy.NewRule(
		mustRuleID(t, id),
		mustComponentName(t, from),
		0,
		policy.RuleKindStandard,
		allow,
	)
	if err != nil {
		t.Fatalf("NewRule: %v", err)
	}
	return rule
}

func mustCapability(
	t *testing.T,
	name, target, packagePath string,
	functions []string,
) policy.Capability {
	t.Helper()
	capabilityName, err := policy.NewCapabilityName(name)
	if err != nil {
		t.Fatalf("NewCapabilityName(%q): %v", name, err)
	}
	dependency, err := policy.NewDependencyRef(packagePath)
	if err != nil {
		t.Fatalf("NewDependencyRef(%q): %v", packagePath, err)
	}
	capability, err := policy.NewCapability(
		capabilityName,
		mustComponentName(t, target),
		dependency,
		functions,
		"Invoke the declared capability.",
		"platform-team",
		"ARCH-10",
	)
	if err != nil {
		t.Fatalf("NewCapability: %v", err)
	}
	return capability
}

func mustPlan(
	t *testing.T,
	maxFindings int,
	components []policy.Component,
	rules []policy.Rule,
	capabilities []policy.Capability,
) policy.PolicyPlan {
	t.Helper()
	limits, err := policy.NewLimits(maxFindings)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	plan, err := policy.NewPolicyPlan(policy.PolicyPlanInput{
		Components:   components,
		Rules:        rules,
		Capabilities: capabilities,
		Limits:       limits,
	})
	if err != nil {
		t.Fatalf("NewPolicyPlan: %v", err)
	}
	return plan
}

func denyPlan(t *testing.T, maxFindings int) policy.PolicyPlan {
	t.Helper()
	return mustPlan(t, maxFindings,
		[]policy.Component{
			mustPathComponent(t, "app", "internal/app/**"),
			mustPathComponent(t, "domain", "internal/domain/**"),
		},
		[]policy.Rule{
			mustRule(t, "app-deps", "app", nil, nil),
			mustRule(t, "domain-pure", "domain", nil, nil),
		},
		nil,
	)
}

func allowPlan(t *testing.T, maxFindings int) policy.PolicyPlan {
	t.Helper()
	return mustPlan(t, maxFindings,
		[]policy.Component{
			mustPathComponent(t, "app", "internal/app/**"),
			mustPathComponent(t, "domain", "internal/domain/**"),
		},
		[]policy.Rule{
			mustRule(t, "app-deps", "app",
				[]policy.TargetRef{policy.NewComponentTargetRef(mustComponentName(t, "domain"))},
				[]policy.AllowedKind{policy.AllowedKindProject}),
			mustRule(t, "domain-pure", "domain", nil, nil),
		},
		nil,
	)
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

func newCheck(t *testing.T, targets port.TargetResolver, manifests port.ManifestCompiler, adapter port.Adapter) *check.Check {
	t.Helper()
	checker, err := check.New(check.Dependencies{
		Targets:   targets,
		Manifests: manifests,
		Adapter:   adapter,
	})
	if err != nil {
		t.Fatalf("check.New: %v", err)
	}
	return checker
}

func failurePointer(failure port.Failure) *port.Failure { return &failure }

func mustUnitRecord(t *testing.T, sequence domainanalysis.RecordSequence, path string) domainanalysis.AnalysisRecord {
	t.Helper()
	unit, err := domainanalysis.NewUnit(mustLogicalPath(t, path))
	if err != nil {
		t.Fatalf("NewUnit: %v", err)
	}
	record, err := domainanalysis.NewUnitRecord(sequence, unit)
	if err != nil {
		t.Fatalf("NewUnitRecord: %v", err)
	}
	return record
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

func edgeRecord(
	t *testing.T,
	sequence domainanalysis.RecordSequence,
	source, dependencyID string,
	kind domainanalysis.DependencyKind,
	target string,
) domainanalysis.AnalysisRecord {
	t.Helper()
	dependency := mustDependency(t, dependencyID, kind)
	targetUnit := policy.LogicalPath{}
	if target != "" {
		targetUnit = mustLogicalPath(t, target)
	}
	location, err := domainanalysis.NewLocation(mustLogicalPath(t, "internal/app/service.go"), 7)
	if err != nil {
		t.Fatalf("NewLocation: %v", err)
	}
	edge, err := domainanalysis.NewDependencyEdge(
		mustLogicalPath(t, source),
		dependency,
		targetUnit,
		location,
	)
	if err != nil {
		t.Fatalf("NewDependencyEdge: %v", err)
	}
	record, err := domainanalysis.NewDependencyEdgeRecord(sequence, edge)
	if err != nil {
		t.Fatalf("NewDependencyEdgeRecord: %v", err)
	}
	return record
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
	target string,
	members ...domainanalysis.CapabilityMember,
) domainanalysis.AnalysisRecord {
	t.Helper()
	dependency := mustDependency(t, packagePath, domainanalysis.DependencyProject)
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

func capabilityExternalPackageRecord(
	t *testing.T,
	sequence domainanalysis.RecordSequence,
	packagePath string,
	members ...domainanalysis.CapabilityMember,
) domainanalysis.AnalysisRecord {
	t.Helper()
	dependency := mustDependency(t, packagePath, domainanalysis.DependencyExternal)
	parsed, err := policy.NewDependencyRef(packagePath)
	if err != nil {
		t.Fatalf("NewDependencyRef(%q): %v", packagePath, err)
	}
	capabilityPackage, err := domainanalysis.NewCapabilityPackage(parsed, dependency, policy.LogicalPath{}, members)
	if err != nil {
		t.Fatalf("NewCapabilityPackage: %v", err)
	}
	record, err := domainanalysis.NewCapabilityPackageRecord(sequence, capabilityPackage)
	if err != nil {
		t.Fatalf("NewCapabilityPackageRecord: %v", err)
	}
	return record
}

func capabilityUseRecord(
	t *testing.T,
	sequence domainanalysis.RecordSequence,
	source, packagePath, location string,
	line int,
	name string,
	kind domainanalysis.CapabilityObjectKind,
) domainanalysis.AnalysisRecord {
	t.Helper()
	dependency, err := policy.NewDependencyRef(packagePath)
	if err != nil {
		t.Fatalf("NewDependencyRef(%q): %v", packagePath, err)
	}
	useLocation, err := domainanalysis.NewLocation(mustLogicalPath(t, location), line)
	if err != nil {
		t.Fatalf("NewLocation: %v", err)
	}
	capabilityUse, err := domainanalysis.NewCapabilityUse(
		mustLogicalPath(t, source),
		dependency,
		useLocation,
		name,
		kind,
	)
	if err != nil {
		t.Fatalf("NewCapabilityUse: %v", err)
	}
	record, err := domainanalysis.NewCapabilityUseRecord(sequence, capabilityUse)
	if err != nil {
		t.Fatalf("NewCapabilityUseRecord: %v", err)
	}
	return record
}

func diagnosticRecord(
	t *testing.T,
	sequence domainanalysis.RecordSequence,
	codeValue, messageValue string,
) domainanalysis.AnalysisRecord {
	t.Helper()
	message, err := domainanalysis.NewMessage(messageValue)
	if err != nil {
		t.Fatalf("NewMessage(%q): %v", messageValue, err)
	}
	diagnostic, err := domainanalysis.NewDiagnostic(mustCode(t, codeValue), message, nil)
	if err != nil {
		t.Fatalf("NewDiagnostic: %v", err)
	}
	record, err := domainanalysis.NewDiagnosticRecord(sequence, diagnostic)
	if err != nil {
		t.Fatalf("NewDiagnosticRecord: %v", err)
	}
	return record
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
	return domainanalysis.NewAnalysisSummary(counts, digest)
}

func staticAdapter(body []domainanalysis.AnalysisRecord) *adapterStub {
	return &adapterStub{
		capabilityResolution: true,
		analyze: func(ctx context.Context, _ domainanalysis.AnalysisRequest, sink port.AnalysisRecordSink) (domainanalysis.AnalysisSummary, error) {
			return writeVerifiedStream(ctx, sink, body)
		},
	}
}

func findingID(t *testing.T, finding check.Finding) domainanalysis.FindingID {
	t.Helper()
	id, ok := finding.ID()
	if !ok {
		t.Fatal("finding has no ID")
	}
	return id
}

func TestCheckTargetFailureIsSafeBaseline(t *testing.T) {
	failure := port.NewFailure(
		port.FailureIncomplete,
		mustCode(t, "root-missing"),
		policy.LogicalPath{},
		0, 0,
	)
	checker := newCheck(t, targetStub{failure: failurePointer(failure)}, manifestStub{}, &adapterStub{})

	result, err := checker.Check(t.Context(), port.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateIncomplete {
		t.Fatalf("state = %q, want incomplete", result.State())
	}
	if _, ok := result.PolicyHash(); ok {
		t.Fatal("target failure exposed a policy hash")
	}
	if _, ok := result.Config(); ok {
		t.Fatal("target failure exposed config provenance")
	}
	counts := result.Summary().Counts()
	if counts.Incomplete != 1 || counts.Units != 0 || counts.Edges != 0 {
		t.Fatalf("counts = %+v", counts)
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "root-missing" {
		t.Fatalf("findings = %+v", findings)
	}
	if _, ok := findings[0].ID(); ok {
		t.Fatal("pre-compilation finding carried an ID")
	}
}

func TestCheckManifestFailureIsSafeBaseline(t *testing.T) {
	target := repositoryTarget(t)
	failure := port.NewFailure(
		port.FailureInvalidPolicy,
		mustCode(t, "invalid-selector"),
		target.ConfigProvenance(),
		4, 12,
	)
	checker := newCheck(t, targetStub{target: target}, manifestStub{failure: failurePointer(failure)}, &adapterStub{})

	result, err := checker.Check(t.Context(), port.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("state = %q", result.State())
	}
	if _, ok := result.PolicyHash(); ok {
		t.Fatal("manifest failure exposed a policy hash")
	}
	config, ok := result.Config()
	if !ok || config.String() != "valado.yaml" {
		t.Fatalf("config = %v, %v", config, ok)
	}
	findings := result.Findings()
	if len(findings) != 1 {
		t.Fatalf("findings = %+v", findings)
	}
	location, ok := findings[0].Location()
	if !ok || location.Line() != 4 || location.Column() != 12 {
		t.Fatalf("location = %+v, %v", location, ok)
	}
	if _, ok := findings[0].ID(); ok {
		t.Fatal("manifest failure finding carried an ID")
	}
}

func TestCheckDescriptionFailureIsSafeIncomplete(t *testing.T) {
	target := repositoryTarget(t)
	plan := denyPlan(t, 10)
	adapter := &adapterStub{describeErr: errors.New("adapter unavailable")}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, adapter)

	result, err := checker.Check(t.Context(), port.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateIncomplete {
		t.Fatalf("state = %q", result.State())
	}
	if _, ok := result.PolicyHash(); ok {
		t.Fatal("description failure exposed a policy hash without an adapter identity")
	}
	config, ok := result.Config()
	if !ok || config.String() != "valado.yaml" {
		t.Fatalf("config = %v, %v", config, ok)
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "analysis-incomplete" {
		t.Fatalf("findings = %+v", findings)
	}
	if _, ok := findings[0].ID(); ok {
		t.Fatal("description failure finding carried an ID without adapter identity")
	}
}

func TestCheckCapabilityDeclarationsFailClosedWithID(t *testing.T) {
	target := repositoryTarget(t)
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
		mustComponentName(t, "app"),
		packagePath,
		[]string{"Run"},
		"Invoke the entrypoint.",
		"platform-team",
		"ARCH-9",
	)
	if err != nil {
		t.Fatalf("NewCapability: %v", err)
	}
	plan := mustPlan(t, 10,
		[]policy.Component{mustPathComponent(t, "app", "internal/app/**")},
		nil,
		[]policy.Capability{capability},
	)
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, &adapterStub{})

	result, err := checker.Check(t.Context(), port.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("state = %q", result.State())
	}
	if counts := result.Summary().Counts(); counts.InvalidPolicy != 1 {
		t.Fatalf("counts = %+v", counts)
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "adapter-capability-unavailable" {
		t.Fatalf("findings = %+v", findings)
	}
	if _, ok := findings[0].ID(); !ok {
		t.Fatal("compiled capability gap finding has no ID")
	}
}

func capabilityCheckPlan(t *testing.T) policy.PolicyPlan {
	t.Helper()
	return mustPlan(t, 10,
		[]policy.Component{
			mustPathComponent(t, "app", "internal/app/**"),
			mustPathComponent(t, "other", "internal/other/**"),
			mustPathComponent(t, "cmd", "cmd/**"),
		},
		[]policy.Rule{
			mustCapabilityRule(t, "cmd-run", "cmd",
				[]string{"run-entrypoint"},
				[]policy.AllowedKind{policy.AllowedKindProject}),
		},
		[]policy.Capability{
			mustCapability(t, "run-entrypoint", "app",
				"example.com/app/internal/app", []string{"Run"}),
		},
	)
}

func externalCapabilityCheckPlan(t *testing.T) policy.PolicyPlan {
	t.Helper()
	return mustPlan(t, 10,
		[]policy.Component{
			mustPathComponent(t, "app", "internal/app/**"),
			mustPathComponent(t, "cmd", "cmd/**"),
			mustExactImportComponent(t, "library", "example.com/library"),
			mustExactImportComponent(t, "other", "example.com/other"),
		},
		[]policy.Rule{
			mustCapabilityRule(t, "cmd-external", "cmd",
				[]string{"library-functions"},
				[]policy.AllowedKind{policy.AllowedKindExternal}),
		},
		[]policy.Capability{
			mustCapability(t, "library-functions", "library",
				"example.com/library", []string{"Run"}),
		},
	)
}

func capabilityPassBody(t *testing.T) []domainanalysis.AnalysisRecord {
	t.Helper()
	return []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "cmd"),
		capabilityPackageRecord(
			t, 2,
			"example.com/app/internal/app",
			"internal/app",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
		),
		capabilityUseRecord(
			t, 3,
			"cmd",
			"example.com/app/internal/app",
			"cmd/main.go",
			5,
			"Run",
			domainanalysis.CapabilityObjectFunction,
		),
		edgeRecord(t, 4, "cmd", "example.com/app/internal/app",
			domainanalysis.DependencyProject, "internal/app"),
	}
}

func TestCheckAllowsExactCapabilityFunctionUse(t *testing.T) {
	target := repositoryTarget(t)
	plan := capabilityCheckPlan(t)
	body := capabilityPassBody(t)
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))

	result, err := checker.Check(t.Context(), port.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StatePass {
		t.Fatalf("state = %q (%+v)", result.State(), result.Findings())
	}
	counts := result.Summary().Counts()
	if counts.Units != 1 || counts.Edges != 1 || counts.Violations != 0 ||
		counts.Incomplete != 0 || counts.InvalidPolicy != 0 {
		t.Fatalf("counts = %+v", counts)
	}
}

func TestCheckAllowsExactExternalCapabilityFunctionUse(t *testing.T) {
	target := repositoryTarget(t)
	plan := externalCapabilityCheckPlan(t)
	body := []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "cmd"),
		capabilityExternalPackageRecord(
			t, 2,
			"example.com/library",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
		),
		capabilityUseRecord(
			t, 3,
			"cmd",
			"example.com/library",
			"cmd/main.go",
			5,
			"Run",
			domainanalysis.CapabilityObjectFunction,
		),
		edgeRecord(t, 4, "cmd", "example.com/library",
			domainanalysis.DependencyExternal, ""),
	}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))

	result, err := checker.Check(t.Context(), port.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StatePass {
		t.Fatalf("state = %q (%+v)", result.State(), result.Findings())
	}
	counts := result.Summary().Counts()
	if counts.Units != 1 || counts.Edges != 1 || counts.Violations != 0 ||
		counts.Incomplete != 0 || counts.InvalidPolicy != 0 {
		t.Fatalf("counts = %+v", counts)
	}
}

func TestCheckRejectsNonGrantableExternalCapabilityReferences(t *testing.T) {
	cases := []struct {
		name string
		use  string
		kind domainanalysis.CapabilityObjectKind
	}{
		{name: "undeclared function", use: "Other", kind: domainanalysis.CapabilityObjectFunction},
		{name: "type", use: "Thing", kind: domainanalysis.CapabilityObjectType},
		{name: "method", use: "Method", kind: domainanalysis.CapabilityObjectMethod},
		{name: "variable", use: "Value", kind: domainanalysis.CapabilityObjectVariable},
		{name: "constant", use: "Constant", kind: domainanalysis.CapabilityObjectConstant},
		{name: "blank import", use: "_", kind: domainanalysis.CapabilityObjectPackage},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			target := repositoryTarget(t)
			plan := externalCapabilityCheckPlan(t)
			members := []domainanalysis.CapabilityMember{
				mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
			}
			if testCase.kind != domainanalysis.CapabilityObjectPackage {
				members = append(members, mustCapabilityMember(t, testCase.use, testCase.kind))
			}
			body := []domainanalysis.AnalysisRecord{
				domainanalysis.NewAnalysisStartRecord(0),
				mustUnitRecord(t, 1, "cmd"),
				capabilityExternalPackageRecord(t, 2, "example.com/library", members...),
				capabilityUseRecord(
					t, 3,
					"cmd",
					"example.com/library",
					"cmd/main.go",
					5,
					testCase.use,
					testCase.kind,
				),
				edgeRecord(t, 4, "cmd", "example.com/library",
					domainanalysis.DependencyExternal, ""),
			}
			checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))

			result, err := checker.Check(t.Context(), port.Request{})
			if err != nil {
				t.Fatalf("Check: %v", err)
			}
			if result.State() != domainanalysis.StateViolation {
				t.Fatalf("state = %q (%+v)", result.State(), result.Findings())
			}
			findings := result.Findings()
			if len(findings) != 1 || findings[0].Code().String() != "dependency-not-allowed" {
				t.Fatalf("findings = %+v, want dependency-not-allowed", findings)
			}
		})
	}
}

func TestCheckRejectsMismatchedExternalCapabilityTarget(t *testing.T) {
	target := repositoryTarget(t)
	plan := mustPlan(t, 10,
		[]policy.Component{
			mustPathComponent(t, "app", "internal/app/**"),
			mustPathComponent(t, "cmd", "cmd/**"),
			mustExactImportComponent(t, "library", "example.com/library"),
			mustExactImportComponent(t, "other", "example.com/other"),
		},
		[]policy.Rule{
			mustCapabilityRule(t, "cmd-external", "cmd",
				[]string{"library-functions"},
				[]policy.AllowedKind{policy.AllowedKindExternal}),
		},
		[]policy.Capability{
			mustCapability(t, "library-functions", "other",
				"example.com/library", []string{"Run"}),
		},
	)
	body := []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "cmd"),
		capabilityExternalPackageRecord(
			t, 2,
			"example.com/library",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
		),
		edgeRecord(t, 3, "cmd", "example.com/library",
			domainanalysis.DependencyExternal, ""),
	}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))

	result, err := checker.Check(t.Context(), port.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("state = %q (%+v)", result.State(), result.Findings())
	}
	codes := make(map[string]bool)
	for _, finding := range result.Findings() {
		codes[finding.Code().String()] = true
	}
	if !codes["capability-target-mismatch"] || !codes["dependency-not-allowed"] {
		t.Fatalf("findings = %+v, want invalid target and denied edge", result.Findings())
	}
}

func TestCheckRejectsDuplicateExternalCapabilityCandidates(t *testing.T) {
	target := repositoryTarget(t)
	plan := externalCapabilityCheckPlan(t)
	body := []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		capabilityExternalPackageRecord(
			t, 1,
			"example.com/library",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
		),
		capabilityExternalPackageRecord(
			t, 2,
			"example.com/library",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
		),
	}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))

	result, err := checker.Check(t.Context(), port.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("state = %q (%+v)", result.State(), result.Findings())
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "capability-package-ambiguous" {
		t.Fatalf("findings = %+v, want capability-package-ambiguous", findings)
	}
}

func TestCheckRejectsNonGrantableCapabilityReferences(t *testing.T) {
	cases := []struct {
		name string
		use  string
		kind domainanalysis.CapabilityObjectKind
	}{
		{name: "undeclared function", use: "Other", kind: domainanalysis.CapabilityObjectFunction},
		{name: "type", use: "Thing", kind: domainanalysis.CapabilityObjectType},
		{name: "method", use: "Method", kind: domainanalysis.CapabilityObjectMethod},
		{name: "variable", use: "Value", kind: domainanalysis.CapabilityObjectVariable},
		{name: "constant", use: "Constant", kind: domainanalysis.CapabilityObjectConstant},
		{name: "blank import", use: "_", kind: domainanalysis.CapabilityObjectPackage},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			target := repositoryTarget(t)
			plan := capabilityCheckPlan(t)
			members := []domainanalysis.CapabilityMember{
				mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
			}
			if testCase.kind != domainanalysis.CapabilityObjectPackage {
				members = append(members, mustCapabilityMember(t, testCase.use, testCase.kind))
			}
			body := []domainanalysis.AnalysisRecord{
				domainanalysis.NewAnalysisStartRecord(0),
				mustUnitRecord(t, 1, "cmd"),
				capabilityPackageRecord(
					t, 2,
					"example.com/app/internal/app",
					"internal/app",
					members...,
				),
				capabilityUseRecord(
					t, 3,
					"cmd",
					"example.com/app/internal/app",
					"cmd/main.go",
					5,
					testCase.use,
					testCase.kind,
				),
				edgeRecord(t, 4, "cmd", "example.com/app/internal/app",
					domainanalysis.DependencyProject, "internal/app"),
			}
			checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))

			result, err := checker.Check(t.Context(), port.Request{})
			if err != nil {
				t.Fatalf("Check: %v", err)
			}
			if result.State() != domainanalysis.StateViolation {
				t.Fatalf("state = %q (%+v)", result.State(), result.Findings())
			}
			findings := result.Findings()
			if len(findings) != 1 || findings[0].Code().String() != "dependency-not-allowed" {
				t.Fatalf("findings = %+v, want dependency-not-allowed", findings)
			}
			capability, ok := findings[0].Subject().Capability()
			if !ok || capability.String() != "run-entrypoint" {
				t.Fatalf("finding capability = %q, %v, want run-entrypoint", capability, ok)
			}
		})
	}
}

func TestCheckRejectsSiblingAndSameNamePackages(t *testing.T) {
	cases := []struct {
		name       string
		dependency string
		target     string
	}{
		{
			name:       "sibling package",
			dependency: "example.com/app/internal/app/sub",
			target:     "internal/app/sub",
		},
		{
			name:       "same function name in another package",
			dependency: "example.com/app/internal/other",
			target:     "internal/other",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			target := repositoryTarget(t)
			plan := capabilityCheckPlan(t)
			body := []domainanalysis.AnalysisRecord{
				domainanalysis.NewAnalysisStartRecord(0),
				mustUnitRecord(t, 1, "cmd"),
				capabilityPackageRecord(
					t, 2,
					"example.com/app/internal/app",
					"internal/app",
					mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
				),
				edgeRecord(t, 3, "cmd", testCase.dependency,
					domainanalysis.DependencyProject, testCase.target),
			}
			checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))

			result, err := checker.Check(t.Context(), port.Request{})
			if err != nil {
				t.Fatalf("Check: %v", err)
			}
			if result.State() != domainanalysis.StateViolation {
				t.Fatalf("state = %q (%+v)", result.State(), result.Findings())
			}
			findings := result.Findings()
			if len(findings) != 1 || findings[0].Code().String() != "dependency-not-allowed" {
				t.Fatalf("findings = %+v, want dependency-not-allowed", findings)
			}
		})
	}
}

func TestCheckRejectsInvalidCapabilityDeclarations(t *testing.T) {
	cases := []struct {
		name string
		body func(t *testing.T) []domainanalysis.AnalysisRecord
		code string
	}{
		{
			name: "missing function",
			body: func(t *testing.T) []domainanalysis.AnalysisRecord {
				return []domainanalysis.AnalysisRecord{
					domainanalysis.NewAnalysisStartRecord(0),
					capabilityPackageRecord(
						t, 1,
						"example.com/app/internal/app",
						"internal/app",
					),
				}
			},
			code: "capability-function-missing",
		},
		{
			name: "target mismatch",
			body: func(t *testing.T) []domainanalysis.AnalysisRecord {
				return []domainanalysis.AnalysisRecord{
					domainanalysis.NewAnalysisStartRecord(0),
					capabilityPackageRecord(
						t, 1,
						"example.com/app/internal/app",
						"cmd",
						mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
					),
				}
			},
			code: "capability-target-mismatch",
		},
		{
			name: "ambiguous package",
			body: func(t *testing.T) []domainanalysis.AnalysisRecord {
				return []domainanalysis.AnalysisRecord{
					domainanalysis.NewAnalysisStartRecord(0),
					capabilityPackageRecord(
						t, 1,
						"example.com/app/internal/app",
						"internal/app",
						mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
					),
					capabilityPackageRecord(
						t, 2,
						"example.com/app/internal/app",
						"internal/other",
						mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
					),
				}
			},
			code: "capability-package-ambiguous",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			target := repositoryTarget(t)
			plan := capabilityCheckPlan(t)
			checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan},
				staticAdapter(testCase.body(t)))

			result, err := checker.Check(t.Context(), port.Request{})
			if err != nil {
				t.Fatalf("Check: %v", err)
			}
			if result.State() != domainanalysis.StateInvalidPolicy {
				t.Fatalf("state = %q (%+v)", result.State(), result.Findings())
			}
			findings := result.Findings()
			if len(findings) != 1 || findings[0].Code().String() != testCase.code {
				t.Fatalf("findings = %+v, want %s", findings, testCase.code)
			}
		})
	}
}

func TestCheckCapabilityResolutionFailureRemainsIncomplete(t *testing.T) {
	target := repositoryTarget(t)
	plan := capabilityCheckPlan(t)
	body := []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		diagnosticRecord(t, 1, "package-type-check-failed", "a Go package could not be type checked"),
	}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))

	result, err := checker.Check(t.Context(), port.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateIncomplete {
		t.Fatalf("state = %q (%+v)", result.State(), result.Findings())
	}
	counts := result.Summary().Counts()
	if counts.Incomplete != 1 || counts.InvalidPolicy != 0 {
		t.Fatalf("counts = %+v, want one incomplete and no invalid-policy", counts)
	}
}

func TestCheckPassUsesVerifiedCountsAndNoFindings(t *testing.T) {
	target := repositoryTarget(t)
	plan := allowPlan(t, 10)
	body := []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "internal/app"),
		mustUnitRecord(t, 2, "internal/domain"),
		edgeRecord(t, 3, "internal/app", "example.com/module/internal/domain",
			domainanalysis.DependencyProject, "internal/domain"),
	}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))

	result, err := checker.Check(t.Context(), port.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StatePass {
		t.Fatalf("state = %q (%+v)", result.State(), result.Findings())
	}
	counts := result.Summary().Counts()
	if counts.Units != 2 || counts.Edges != 1 || counts.Violations != 0 ||
		counts.Incomplete != 0 || counts.InvalidPolicy != 0 {
		t.Fatalf("counts = %+v", counts)
	}
	if findings := result.Findings(); len(findings) != 0 {
		t.Fatalf("pass findings = %+v", findings)
	}
}

func TestCheckDiagnosticsAndViolationsUseStatePrecedence(t *testing.T) {
	target := repositoryTarget(t)
	plan := denyPlan(t, 10)
	body := []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "internal/app"),
		mustUnitRecord(t, 2, "internal/domain"),
		edgeRecord(t, 3, "internal/app", "example.com/module/internal/domain",
			domainanalysis.DependencyProject, "internal/domain"),
		diagnosticRecord(t, 4, "source-parse-failed", "a Go source file could not be parsed"),
	}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))

	result, err := checker.Check(t.Context(), port.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateIncomplete {
		t.Fatalf("state = %q, want incomplete", result.State())
	}
	counts := result.Summary().Counts()
	if counts.Violations != 1 || counts.Incomplete != 1 || counts.Units != 2 || counts.Edges != 1 {
		t.Fatalf("counts = %+v", counts)
	}
	findings := result.Findings()
	if len(findings) != 2 {
		t.Fatalf("findings = %+v", findings)
	}
	if findingID(t, findings[0]).String() >= findingID(t, findings[1]).String() {
		t.Fatalf("findings are not sorted by ID: %s, %s", findingID(t, findings[0]), findingID(t, findings[1]))
	}
}

func TestCheckVerifierFailureDiscardsPartialEvaluation(t *testing.T) {
	target := repositoryTarget(t)
	plan := denyPlan(t, 10)
	adapter := &adapterStub{analyze: func(ctx context.Context, _ domainanalysis.AnalysisRequest, sink port.AnalysisRecordSink) (domainanalysis.AnalysisSummary, error) {
		if err := sink.Write(ctx, domainanalysis.NewAnalysisStartRecord(0)); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		if err := sink.Write(ctx, mustUnitRecord(t, 1, "internal/app")); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		return domainanalysis.AnalysisSummary{}, errors.New("adapter stopped")
	}}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, adapter)

	result, err := checker.Check(t.Context(), port.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateIncomplete {
		t.Fatalf("state = %q", result.State())
	}
	counts := result.Summary().Counts()
	if counts.Units != 0 || counts.Edges != 0 || counts.Violations != 0 || counts.Incomplete != 1 {
		t.Fatalf("partial evaluation leaked into counts: %+v", counts)
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "analysis-incomplete" {
		t.Fatalf("findings = %+v", findings)
	}
	if _, ok := findings[0].ID(); !ok {
		t.Fatal("analysis-incomplete finding has no ID")
	}
}

func TestCheckRetainsBoundedSmallestIDsAndExactCounts(t *testing.T) {
	target := repositoryTarget(t)
	plan := denyPlan(t, 1)
	build := func(order []int) []domainanalysis.AnalysisRecord {
		t.Helper()
		body := make([]domainanalysis.AnalysisRecord, 0, len(order)+1)
		body = append(body, domainanalysis.NewAnalysisStartRecord(0))
		sequence := domainanalysis.RecordSequence(1)
		for _, item := range order {
			var record domainanalysis.AnalysisRecord
			switch item {
			case 0:
				record = mustUnitRecord(t, sequence, "internal/app")
			case 1:
				record = mustUnitRecord(t, sequence, "internal/domain")
			case 2:
				record = edgeRecord(t, sequence, "internal/app", "example.com/module/internal/domain",
					domainanalysis.DependencyProject, "internal/domain")
			case 3:
				record = edgeRecord(t, sequence, "internal/app", "example.com/module/internal/other",
					domainanalysis.DependencyProject, "internal/domain")
			case 4:
				record = edgeRecord(t, sequence, "internal/app", "example.com/module/internal/third",
					domainanalysis.DependencyProject, "internal/domain")
			}
			body = append(body, record)
			sequence++
		}
		return body
	}
	run := func(order []int) check.Result {
		t.Helper()
		checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(build(order)))
		result, err := checker.Check(t.Context(), port.Request{})
		if err != nil {
			t.Fatalf("Check: %v", err)
		}
		return result
	}

	first := run([]int{0, 1, 2, 3, 4})
	if first.State() != domainanalysis.StateViolation {
		t.Fatalf("state = %q", first.State())
	}
	counts := first.Summary().Counts()
	if counts.Violations != 3 {
		t.Fatalf("violations = %d, want 3 exact", counts.Violations)
	}
	if !first.Summary().Truncated() {
		t.Fatal("truncated = false, want true")
	}
	findings := first.Findings()
	if len(findings) != 1 {
		t.Fatalf("retained findings = %d, want 1", len(findings))
	}

	second := run([]int{4, 2, 3, 0, 1})
	if !second.Summary().Truncated() {
		t.Fatal("permuted result lost truncation")
	}
	secondFindings := second.Findings()
	if len(secondFindings) != 1 {
		t.Fatalf("permuted result retained %d findings", len(secondFindings))
	}
	if findingID(t, secondFindings[0]) != findingID(t, findings[0]) {
		t.Fatalf("retention depends on evidence order: %s != %s", findingID(t, secondFindings[0]), findingID(t, findings[0]))
	}
}

func TestCheckUnclassifiedSourceSuppressesEdgeDecisions(t *testing.T) {
	target := repositoryTarget(t)
	plan := mustPlan(t, 10,
		[]policy.Component{
			mustPathComponent(t, "app", "internal/app/**"),
			mustPathComponent(t, "domain", "internal/domain/**"),
		},
		nil,
		nil,
	)
	body := []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "internal/app"),
		edgeRecord(t, 2, "internal/app", "example.com/module/internal/domain",
			domainanalysis.DependencyProject, "internal/domain"),
	}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))

	result, err := checker.Check(t.Context(), port.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateViolation {
		t.Fatalf("state = %q", result.State())
	}
	counts := result.Summary().Counts()
	if counts.Violations != 1 {
		t.Fatalf("violations = %d, want one unclassified-unit finding only", counts.Violations)
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "unclassified-first-party-unit" {
		t.Fatalf("findings = %+v", findings)
	}
}

func TestCheckPriorityTiePrecedesOtherStates(t *testing.T) {
	target := repositoryTarget(t)
	plan := mustPlan(t, 10,
		[]policy.Component{
			mustPathComponent(t, "app", "internal/**"),
			mustPathComponent(t, "infra", "internal/app/**"),
		},
		[]policy.Rule{
			mustRule(t, "app-deps", "app", nil, nil),
			mustRule(t, "infra-deps", "infra", nil, nil),
		},
		nil,
	)
	body := []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "internal/app"),
		diagnosticRecord(t, 2, "source-parse-failed", "a Go source file could not be parsed"),
	}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))

	result, err := checker.Check(t.Context(), port.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("state = %q, want invalid-policy", result.State())
	}
	counts := result.Summary().Counts()
	if counts.InvalidPolicy != 1 || counts.Incomplete != 1 {
		t.Fatalf("counts = %+v", counts)
	}
	foundTie := false
	for _, finding := range result.Findings() {
		if finding.Code().String() == "priority-tie" {
			foundTie = true
		}
	}
	if !foundTie {
		t.Fatalf("findings = %+v, want priority-tie", result.Findings())
	}
}

func expectedFindingID(
	t *testing.T,
	plan policy.PolicyPlan,
	state domainanalysis.ResultState,
	codeValue string,
	subject domainanalysis.Subject,
) domainanalysis.FindingID {
	t.Helper()
	message, err := domainanalysis.NewMessage("test message")
	if err != nil {
		t.Fatalf("NewMessage: %v", err)
	}
	finding, err := domainanalysis.NewFinding(domainanalysis.FindingInput{
		Adapter:    adapterIdentity(),
		PolicyHash: plan.Hash(),
		State:      state,
		Code:       mustCode(t, codeValue),
		Subject:    subject,
		Message:    &message,
	})
	if err != nil {
		t.Fatalf("NewFinding: %v", err)
	}
	return finding.ID()
}

func expectedEdgeFindingID(
	t *testing.T,
	plan policy.PolicyPlan,
	sourceUnit, sourceComponent, dependencyID string,
	kind domainanalysis.DependencyKind,
	ruleID, codeValue string,
) domainanalysis.FindingID {
	t.Helper()
	unit := mustLogicalPath(t, sourceUnit)
	component := mustComponentName(t, sourceComponent)
	dependency := mustDependency(t, dependencyID, kind)
	rule := mustRuleID(t, ruleID)
	subject := domainanalysis.NewSubject(domainanalysis.SubjectInput{
		SourceUnit:      &unit,
		SourceComponent: &component,
		Dependency:      &dependency,
		Rule:            &rule,
	})
	return expectedFindingID(t, plan, domainanalysis.StateViolation, codeValue, subject)
}

func edgeRecordAt(
	t *testing.T,
	sequence domainanalysis.RecordSequence,
	source, dependencyID string,
	kind domainanalysis.DependencyKind,
	target, locationPath string,
	line int,
) domainanalysis.AnalysisRecord {
	t.Helper()
	dependency := mustDependency(t, dependencyID, kind)
	targetUnit := policy.LogicalPath{}
	if target != "" {
		targetUnit = mustLogicalPath(t, target)
	}
	location, err := domainanalysis.NewLocation(mustLogicalPath(t, locationPath), line)
	if err != nil {
		t.Fatalf("NewLocation: %v", err)
	}
	edge, err := domainanalysis.NewDependencyEdge(
		mustLogicalPath(t, source),
		dependency,
		targetUnit,
		location,
	)
	if err != nil {
		t.Fatalf("NewDependencyEdge: %v", err)
	}
	record, err := domainanalysis.NewDependencyEdgeRecord(sequence, edge)
	if err != nil {
		t.Fatalf("NewDependencyEdgeRecord: %v", err)
	}
	return record
}

func TestCheckObserveFindsTargetBeyondRetentionLimit(t *testing.T) {
	target := repositoryTarget(t)
	plan := denyPlan(t, 1)
	body := []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "internal/app"),
		edgeRecord(t, 2, "internal/app", "example.com/module/internal/domain",
			domainanalysis.DependencyProject, "internal/domain"),
		edgeRecord(t, 3, "internal/app", "example.com/module/internal/third",
			domainanalysis.DependencyProject, "internal/domain"),
	}
	first := expectedEdgeFindingID(t, plan, "internal/app", "app",
		"example.com/module/internal/domain", domainanalysis.DependencyProject,
		"app-deps", "dependency-not-allowed")
	second := expectedEdgeFindingID(t, plan, "internal/app", "app",
		"example.com/module/internal/third", domainanalysis.DependencyProject,
		"app-deps", "dependency-not-allowed")
	// The retained set keeps the smallest ID, so requesting the larger one
	// proves observation happens before bounded retention.
	targetID := first
	if second.String() > first.String() {
		targetID = second
	}

	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))
	result, err := checker.Check(t.Context(), port.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(result.Findings()) != 1 || findingID(t, result.Findings()[0]) == targetID {
		t.Fatalf("retained findings = %+v, want the other ID", result.Findings())
	}
	if !result.Summary().Truncated() || result.Summary().Counts().Violations != 2 {
		t.Fatalf("summary = %+v, want exact two violations and truncation", result.Summary())
	}

	execution, err := checker.Observe(t.Context(), port.Request{}, targetID)
	if err != nil {
		t.Fatalf("Observe: %v", err)
	}
	observation, ok := execution.Observation()
	if !ok {
		t.Fatal("target beyond the retention limit was not observed")
	}
	if id := findingID(t, observation.Finding()); id != targetID {
		t.Fatalf("observed id = %s, want %s", id, targetID)
	}
	explanation := observation.Explanation()
	rule, ok := explanation.Rule()
	if !ok || rule.ID().String() != "app-deps" || rule.Component().String() != "app" {
		t.Fatalf("rule = %+v, %v", rule, ok)
	}
	targetExplanation, ok := explanation.Target()
	if !ok || targetExplanation.Kind() != domainanalysis.DependencyProject {
		t.Fatalf("target = %+v, %v", targetExplanation, ok)
	}
	if components := targetExplanation.Components(); len(components) != 1 || components[0].String() != "domain" {
		t.Fatalf("target components = %v", components)
	}
	decision, ok := explanation.Decision()
	if !ok || decision.Verdict() != domainanalysis.EdgeDenied {
		t.Fatalf("decision = %+v, %v", decision, ok)
	}
}

func TestCheckObserveUsesCanonicalEarliestDuplicateLocation(t *testing.T) {
	target := repositoryTarget(t)
	plan := denyPlan(t, 10)
	firstBody := []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "internal/app"),
		edgeRecordAt(t, 2, "internal/app", "example.com/module/internal/domain",
			domainanalysis.DependencyProject, "internal/domain", "internal/app/z.go", 9),
		edgeRecordAt(t, 3, "internal/app", "example.com/module/internal/domain",
			domainanalysis.DependencyProject, "internal/domain", "internal/app/a.go", 3),
	}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(firstBody))
	result, err := checker.Check(t.Context(), port.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(result.Findings()) != 1 {
		t.Fatalf("findings = %+v", result.Findings())
	}
	targetID := findingID(t, result.Findings()[0])

	for _, body := range [][]domainanalysis.AnalysisRecord{
		firstBody,
		{
			domainanalysis.NewAnalysisStartRecord(0),
			mustUnitRecord(t, 1, "internal/app"),
			edgeRecordAt(t, 2, "internal/app", "example.com/module/internal/domain",
				domainanalysis.DependencyProject, "internal/domain", "internal/app/a.go", 3),
			edgeRecordAt(t, 3, "internal/app", "example.com/module/internal/domain",
				domainanalysis.DependencyProject, "internal/domain", "internal/app/z.go", 9),
		},
	} {
		execution, err := newCheck(t, targetStub{target: target}, manifestStub{plan: plan},
			staticAdapter(body)).Observe(t.Context(), port.Request{}, targetID)
		if err != nil {
			t.Fatalf("Observe: %v", err)
		}
		observation, ok := execution.Observation()
		if !ok {
			t.Fatal("duplicate target was not observed")
		}
		location, ok := observation.Finding().Location()
		if !ok || location.Path().String() != "internal/app/a.go" || location.Line() != 3 {
			t.Fatalf("location = %+v, %v, want internal/app/a.go:3", location, ok)
		}
	}
}

func TestCheckObserveExplainsUnclassifiedTarget(t *testing.T) {
	target := repositoryTarget(t)
	plan := denyPlan(t, 10)
	body := []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "internal/app"),
		edgeRecord(t, 2, "internal/app", "example.com/module/internal/other",
			domainanalysis.DependencyProject, "internal/other"),
	}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))
	result, err := checker.Check(t.Context(), port.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(result.Findings()) != 1 {
		t.Fatalf("findings = %+v", result.Findings())
	}
	execution, err := checker.Observe(t.Context(), port.Request{}, findingID(t, result.Findings()[0]))
	if err != nil {
		t.Fatalf("Observe: %v", err)
	}
	observation, ok := execution.Observation()
	if !ok {
		t.Fatal("unclassified target was not observed")
	}
	explanation := observation.Explanation()
	rule, ok := explanation.Rule()
	if !ok || rule.ID().String() != "app-deps" {
		t.Fatalf("rule = %+v, %v", rule, ok)
	}
	targetExplanation, ok := explanation.Target()
	if !ok || targetExplanation.Kind() != domainanalysis.DependencyProject {
		t.Fatalf("target = %+v, %v", targetExplanation, ok)
	}
	if components := targetExplanation.Components(); len(components) != 0 {
		t.Fatalf("target components = %v, want none", components)
	}
	decision, ok := explanation.Decision()
	if !ok || decision.Verdict() != domainanalysis.EdgeUnclassifiedTarget {
		t.Fatalf("decision = %+v, %v", decision, ok)
	}
}

func TestCheckObserveExplainsCapabilityDenial(t *testing.T) {
	target := repositoryTarget(t)
	plan := capabilityCheckPlan(t)
	body := []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "cmd"),
		capabilityPackageRecord(
			t, 2,
			"example.com/app/internal/app",
			"internal/app",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
		),
		capabilityUseRecord(
			t, 3,
			"cmd",
			"example.com/app/internal/app",
			"cmd/main.go",
			5,
			"Other",
			domainanalysis.CapabilityObjectFunction,
		),
		edgeRecord(t, 4, "cmd", "example.com/app/internal/app",
			domainanalysis.DependencyProject, "internal/app"),
	}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))
	result, err := checker.Check(t.Context(), port.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(result.Findings()) != 1 {
		t.Fatalf("findings = %+v", result.Findings())
	}
	execution, err := checker.Observe(t.Context(), port.Request{}, findingID(t, result.Findings()[0]))
	if err != nil {
		t.Fatalf("Observe: %v", err)
	}
	observation, ok := execution.Observation()
	if !ok {
		t.Fatal("capability finding was not observed")
	}
	decision, ok := observation.Explanation().Decision()
	if !ok || decision.Verdict() != domainanalysis.EdgeDenied {
		t.Fatalf("decision = %+v, %v", decision, ok)
	}
	capability, ok := decision.Capability()
	if !ok || capability.Name().String() != "run-entrypoint" ||
		capability.Target().String() != "app" ||
		capability.Package().String() != "example.com/app/internal/app" {
		t.Fatalf("capability = %+v, %v", capability, ok)
	}
	if functions := capability.Functions(); len(functions) != 1 || functions[0] != "Run" {
		t.Fatalf("capability functions = %v", functions)
	}
}

func TestCheckObserveExplainsContextAndUnclassifiedSource(t *testing.T) {
	t.Run("undeclared context", func(t *testing.T) {
		target := repositoryTarget(t)
		plan := contextPlan(t, 10, []string{"accounts"})
		body := []domainanalysis.AnalysisRecord{
			domainanalysis.NewAnalysisStartRecord(0),
			mustUnitRecord(t, 1, "internal/other/app"),
		}
		checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))
		result, err := checker.Check(t.Context(), port.Request{})
		if err != nil {
			t.Fatalf("Check: %v", err)
		}
		if len(result.Findings()) != 1 {
			t.Fatalf("findings = %+v", result.Findings())
		}
		execution, err := checker.Observe(t.Context(), port.Request{}, findingID(t, result.Findings()[0]))
		if err != nil {
			t.Fatalf("Observe: %v", err)
		}
		observation, ok := execution.Observation()
		if !ok {
			t.Fatal("context finding was not observed")
		}
		explanation := observation.Explanation()
		unit, ok := explanation.SourceUnit()
		if !ok || unit.String() != "internal/other/app" {
			t.Fatalf("source unit = %v, %v", unit, ok)
		}
		if components := explanation.SourceComponents(); len(components) != 1 || components[0].String() != "app" {
			t.Fatalf("source components = %v", components)
		}
		rule, ok := explanation.Rule()
		if !ok || rule.ID().String() != "app-deps" {
			t.Fatalf("rule = %+v, %v", rule, ok)
		}
		context, ok := explanation.Context()
		if !ok || context.Value().String() != "other" || !context.DeclaredMode() || context.Declared() {
			t.Fatalf("context = %+v, %v", context, ok)
		}
	})

	t.Run("unclassified source", func(t *testing.T) {
		target := repositoryTarget(t)
		plan := mustPlan(t, 10,
			[]policy.Component{mustPathComponent(t, "app", "internal/app/**")},
			nil,
			nil,
		)
		body := []domainanalysis.AnalysisRecord{
			domainanalysis.NewAnalysisStartRecord(0),
			mustUnitRecord(t, 1, "internal/other/service"),
		}
		checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))
		result, err := checker.Check(t.Context(), port.Request{})
		if err != nil {
			t.Fatalf("Check: %v", err)
		}
		if len(result.Findings()) != 1 {
			t.Fatalf("findings = %+v", result.Findings())
		}
		execution, err := checker.Observe(t.Context(), port.Request{}, findingID(t, result.Findings()[0]))
		if err != nil {
			t.Fatalf("Observe: %v", err)
		}
		observation, ok := execution.Observation()
		if !ok {
			t.Fatal("unclassified source was not observed")
		}
		explanation := observation.Explanation()
		if components := explanation.SourceComponents(); len(components) != 0 {
			t.Fatalf("source components = %v, want none", components)
		}
		if _, ok := explanation.Rule(); ok {
			t.Fatal("unclassified source carried a selected rule")
		}
	})
}

func TestCheckObserveSuppressesIncompleteObservationAndContinuesRun(t *testing.T) {
	target := repositoryTarget(t)
	plan := denyPlan(t, 10)
	body := []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "internal/app"),
		edgeRecord(t, 2, "internal/app", "example.com/module/internal/domain",
			domainanalysis.DependencyProject, "internal/domain"),
		diagnosticRecord(t, 3, "source-parse-failed", "a Go source file could not be parsed"),
	}
	first := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))
	result, err := first.Check(t.Context(), port.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	var targetID domainanalysis.FindingID
	for _, finding := range result.Findings() {
		if finding.Code().String() == "dependency-not-allowed" {
			targetID = findingID(t, finding)
		}
	}
	if targetID.IsZero() {
		t.Fatalf("findings = %+v, want a dependency finding", result.Findings())
	}

	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))
	execution, err := checker.Observe(t.Context(), port.Request{}, targetID)
	if err != nil {
		t.Fatalf("Observe: %v", err)
	}
	if _, ok := execution.Observation(); ok {
		t.Fatal("incomplete analysis released a partial observation")
	}
	counts := execution.Result().Summary().Counts()
	if counts.Violations != 1 || counts.Incomplete != 1 || counts.Edges != 1 {
		t.Fatalf("counts = %+v, want the later diagnostic consumed", counts)
	}
}

func TestCheckObserveUsesTheSameAnalysisRequest(t *testing.T) {
	target := repositoryTarget(t)
	plan := mustPlan(t, 10,
		[]policy.Component{mustPathComponent(t, "app", "internal/app/**")},
		nil,
		[]policy.Capability{
			mustCapability(t, "run-entrypoint", "app",
				"example.com/app/internal/app", []string{"Run"}),
		},
	)
	requests := make([]domainanalysis.AnalysisRequest, 0, 2)
	adapter := &adapterStub{
		capabilityResolution: true,
		analyze: func(ctx context.Context, request domainanalysis.AnalysisRequest, sink port.AnalysisRecordSink) (domainanalysis.AnalysisSummary, error) {
			requests = append(requests, request)
			return writeVerifiedStream(ctx, sink, []domainanalysis.AnalysisRecord{
				domainanalysis.NewAnalysisStartRecord(0),
				mustUnitRecord(t, 1, "internal/app"),
				capabilityPackageRecord(
					t, 2,
					"example.com/app/internal/app",
					"internal/app",
					mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
				),
			})
		},
	}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, adapter)

	result, err := checker.Check(t.Context(), port.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(result.Findings()) != 1 {
		t.Fatalf("findings = %+v", result.Findings())
	}
	if _, err := checker.Observe(t.Context(), port.Request{}, findingID(t, result.Findings()[0])); err != nil {
		t.Fatalf("Observe: %v", err)
	}
	if len(requests) != 2 {
		t.Fatalf("analysis requests = %d, want 2", len(requests))
	}
	first, second := requests[0], requests[1]
	if first.Target() != second.Target() || first.PolicyHash() != second.PolicyHash() {
		t.Fatal("observation changed the analysis target or policy hash")
	}
	firstCapabilities := first.Capabilities()
	secondCapabilities := second.Capabilities()
	if len(firstCapabilities) != 1 || len(secondCapabilities) != 1 {
		t.Fatalf("capabilities = %d and %d, want one in both requests",
			len(firstCapabilities), len(secondCapabilities))
	}
	if firstCapabilities[0].Name() != secondCapabilities[0].Name() ||
		firstCapabilities[0].Package() != secondCapabilities[0].Package() {
		t.Fatal("observation changed the capability analysis request")
	}
}
