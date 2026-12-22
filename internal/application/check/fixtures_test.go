package check_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	applicationcheck "github.com/soulcodex/valado/internal/application/check"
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
	describeErr          error
	analyze              func(context.Context, domainanalysis.AnalysisRequest, applicationpolicy.AnalysisRecordSink) (domainanalysis.AnalysisSummary, error)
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
	sink applicationpolicy.AnalysisRecordSink,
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

func newCheck(t *testing.T, targets applicationpolicy.TargetResolver, manifests applicationpolicy.ManifestCompiler, adapter applicationpolicy.Adapter) *applicationcheck.Check {
	t.Helper()
	checker, err := applicationcheck.New(applicationcheck.Dependencies{
		Targets:   targets,
		Manifests: manifests,
		Adapter:   adapter,
	})
	if err != nil {
		t.Fatalf("check.New: %v", err)
	}
	return checker
}

func failurePointer(failure applicationpolicy.Failure) *applicationpolicy.Failure { return &failure }
