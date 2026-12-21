package policydiff

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"

	adaptermanifest "github.com/soulcodex/valado/internal/adapters/manifest"
	applicationanalysis "github.com/soulcodex/valado/internal/application/analysis"
	applicationconfigcheck "github.com/soulcodex/valado/internal/application/configcheck"
	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

var testEvaluationTime = time.Date(2026, 11, 24, 12, 0, 0, 0, time.UTC)

func compilePolicy(t *testing.T, source string) domainpolicy.PolicyPlan {
	t.Helper()
	root := t.TempDir()
	config := filepath.Join(root, "valado.yaml")
	if err := os.WriteFile(config, []byte(source), 0o600); err != nil {
		t.Fatalf("write policy: %v", err)
	}
	target, err := domainpolicy.NewRepositoryTarget(root, config, "valado.yaml")
	if err != nil {
		t.Fatalf("NewRepositoryTarget: %v", err)
	}
	plan, err := adaptermanifest.Compile(t.Context(), target, testEvaluationTime)
	if err != nil {
		t.Fatalf("Compile: %v\n%s", err, source)
	}
	return plan
}

type sidePolicy struct {
	plan    domainpolicy.PolicyPlan
	failure *applicationpolicy.Failure
	at      time.Time
}

type sideTargetResolver struct {
	targets map[string]domainpolicy.RepositoryTarget
}

func (r sideTargetResolver) ResolveRead(
	_ context.Context,
	request applicationpolicy.TargetRequest,
) (domainpolicy.RepositoryTarget, *applicationpolicy.Failure) {
	target, ok := r.targets[request.Root]
	if !ok {
		return domainpolicy.RepositoryTarget{}, nil
	}
	return target, nil
}

type sideManifestCompiler struct {
	policies map[string]*sidePolicy
	seen     map[string]time.Time
}

func (c sideManifestCompiler) Compile(
	_ context.Context,
	target domainpolicy.RepositoryTarget,
	at time.Time,
) (domainpolicy.PolicyPlan, *applicationpolicy.Failure) {
	entry, ok := c.policies[target.Root()]
	if !ok {
		return domainpolicy.PolicyPlan{}, nil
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
	sink applicationpolicy.AnalysisRecordSink,
) (domainanalysis.AnalysisSummary, error) {
	if a.analyzeErr != nil {
		return domainanalysis.AnalysisSummary{}, a.analyzeErr
	}
	start := domainanalysis.NewAnalysisStartRecord(0)
	frame, err := applicationanalysis.CanonicalFrame(start)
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

func configcheckForPlans(t *testing.T, policies map[string]sidePolicy, adapter applicationpolicy.Adapter) *applicationconfigcheck.ConfigCheck {
	t.Helper()
	check, _, _ := configcheckForPlansWithSeen(t, policies, adapter)
	return check
}

func configcheckForPlansWithSeen(t *testing.T, policies map[string]sidePolicy, adapter applicationpolicy.Adapter) (*applicationconfigcheck.ConfigCheck, map[string]time.Time, map[string]string) {
	t.Helper()
	targets := make(map[string]domainpolicy.RepositoryTarget, len(policies))
	compilers := make(map[string]*sidePolicy, len(policies))
	for root := range policies {
		dir := t.TempDir()
		target, err := domainpolicy.NewRepositoryTarget(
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
	check, err := applicationconfigcheck.New(applicationconfigcheck.Dependencies{
		Targets:   sideTargetResolver{targets: targets},
		Manifests: sideManifestCompiler{policies: compilers, seen: seen},
		Adapter:   adapter,
	})
	if err != nil {
		t.Fatalf("configcheck.New: %v", err)
	}
	return check, seen, targetRoots
}

func failureFor(t *testing.T, state applicationpolicy.FailureClass, code string) *applicationpolicy.Failure {
	t.Helper()
	parsed, err := domainanalysis.NewCode(code)
	if err != nil {
		t.Fatalf("NewCode: %v", err)
	}
	failure := applicationpolicy.NewFailure(state, parsed, domainpolicy.LogicalPath{}, 0, 0)
	return &failure
}

type recordingManifestCompiler struct {
	seen map[string]time.Time
}

func (c recordingManifestCompiler) Compile(
	ctx context.Context,
	target domainpolicy.RepositoryTarget,
	at time.Time,
) (domainpolicy.PolicyPlan, *applicationpolicy.Failure) {
	c.seen[target.Root()] = at
	return (adaptermanifest.ConfigCompiler{}).Compile(ctx, target, at)
}
