package check_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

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
