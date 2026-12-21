package configcheck_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	applicationconfigcheck "github.com/soulcodex/valado/internal/application/configcheck"
	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

type targetStub struct {
	target  domainpolicy.RepositoryTarget
	failure *applicationpolicy.Failure
}

func (s targetStub) ResolveRead(
	context.Context,
	applicationpolicy.TargetRequest,
) (domainpolicy.RepositoryTarget, *applicationpolicy.Failure) {
	return s.target, s.failure
}

type manifestStub struct {
	plan    domainpolicy.PolicyPlan
	failure *applicationpolicy.Failure
}

func (s manifestStub) Compile(
	context.Context,
	domainpolicy.RepositoryTarget,
	time.Time,
) (domainpolicy.PolicyPlan, *applicationpolicy.Failure) {
	return s.plan, s.failure
}

type adapterStub struct {
	capabilityResolution bool
	calls                int
	analyze              func(context.Context, domainanalysis.AnalysisRequest, applicationpolicy.AnalysisRecordSink) (domainanalysis.AnalysisSummary, error)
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
	sink applicationpolicy.AnalysisRecordSink,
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

func mustLogicalPath(t *testing.T, value string) domainpolicy.LogicalPath {
	t.Helper()
	logical, err := domainpolicy.NewLogicalPath(value)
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

func repositoryTarget(t *testing.T) domainpolicy.RepositoryTarget {
	t.Helper()
	root := t.TempDir()
	target, err := domainpolicy.NewRepositoryTarget(
		root,
		filepath.Join(root, "valado.yaml"),
		"valado.yaml",
	)
	if err != nil {
		t.Fatalf("NewRepositoryTarget: %v", err)
	}
	return target
}

func testPlan(t *testing.T, maxFindings int, withCapability bool) domainpolicy.PolicyPlan {
	t.Helper()
	selector, err := domainpolicy.ParseSelector("internal/**")
	if err != nil {
		t.Fatalf("ParseSelector: %v", err)
	}
	componentName, err := domainpolicy.NewComponentName("application")
	if err != nil {
		t.Fatalf("NewComponentName: %v", err)
	}
	component, err := domainpolicy.NewPathComponent(componentName, []domainpolicy.Selector{selector})
	if err != nil {
		t.Fatalf("NewPathComponent: %v", err)
	}
	limits, err := domainpolicy.NewLimits(maxFindings)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	ruleID, err := domainpolicy.NewRuleID("application-deps")
	if err != nil {
		t.Fatalf("NewRuleID: %v", err)
	}
	allow, err := domainpolicy.NewAllow(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewAllow: %v", err)
	}
	rule, err := domainpolicy.NewRule(ruleID, componentName, domainpolicy.RuleKindStandard, allow)
	if err != nil {
		t.Fatalf("NewRule: %v", err)
	}
	input := domainpolicy.PolicyPlanInput{
		Components: []domainpolicy.Component{component},
		Rules:      []domainpolicy.Rule{rule},
		Limits:     limits,
	}
	if withCapability {
		capabilityName, err := domainpolicy.NewCapabilityName("run-entrypoint")
		if err != nil {
			t.Fatalf("NewCapabilityName: %v", err)
		}
		packagePath, err := domainpolicy.NewDependencyRef("example.com/app/internal/app")
		if err != nil {
			t.Fatalf("NewDependencyRef: %v", err)
		}
		capability, err := domainpolicy.NewCapability(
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
		input.Capabilities = []domainpolicy.Capability{capability}
	}
	plan, err := domainpolicy.NewPolicyPlan(input)
	if err != nil {
		t.Fatalf("NewPolicyPlan: %v", err)
	}
	return plan
}

func failurePointer(failure applicationpolicy.Failure) *applicationpolicy.Failure {
	return &failure
}

func newCheck(t *testing.T, targets applicationpolicy.TargetResolver, manifests applicationpolicy.ManifestCompiler, adapter applicationpolicy.Adapter) *applicationconfigcheck.ConfigCheck {
	t.Helper()
	check, err := applicationconfigcheck.New(applicationconfigcheck.Dependencies{
		Targets:   targets,
		Manifests: manifests,
		Adapter:   adapter,
	})
	if err != nil {
		t.Fatalf("configcheck.New: %v", err)
	}
	return check
}

func runConfigCheckWithPlan(
	t *testing.T,
	plan domainpolicy.PolicyPlan,
	records ...domainanalysis.AnalysisRecord,
) applicationconfigcheck.Result {
	t.Helper()
	target := repositoryTarget(t)
	adapter := &adapterStub{capabilityResolution: true}
	adapter.analyze = func(
		ctx context.Context,
		_ domainanalysis.AnalysisRequest,
		sink applicationpolicy.AnalysisRecordSink,
	) (domainanalysis.AnalysisSummary, error) {
		body := append(
			[]domainanalysis.AnalysisRecord{domainanalysis.NewAnalysisStartRecord(0)},
			records...,
		)
		return writeVerifiedStream(ctx, sink, body)
	}
	check := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, adapter)
	result, err := check.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	return result
}
