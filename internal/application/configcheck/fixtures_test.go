package configcheck_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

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
