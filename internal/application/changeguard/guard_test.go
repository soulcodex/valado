package changeguard_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	goadapter "github.com/soulcodex/valado/internal/adapters/analysis/go"
	"github.com/soulcodex/valado/internal/adapters/manifest"
	"github.com/soulcodex/valado/internal/adapters/target"
	"github.com/soulcodex/valado/internal/application/changeguard"
	"github.com/soulcodex/valado/internal/application/check"
	"github.com/soulcodex/valado/internal/application/configcheck"
	"github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	changeguarddomain "github.com/soulcodex/valado/internal/domain/changeguard"
)

const proposalManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  a: { paths: ["internal/a/**"] }
  b: { paths: ["internal/b/**"] }
rules:
  - id: a-deps
    from: a
    allow: { components: [b], kinds: [project] }
  - id: b-leaf
    from: b
    allow: { kinds: [project] }
limits: { max_findings: 10 }
`

type conditionalAdapter struct {
	candidate string
	real      goadapter.Adapter
}

func (a conditionalAdapter) Describe(ctx context.Context) (domainanalysis.AdapterCapabilities, error) {
	return a.real.Describe(ctx)
}

func (a conditionalAdapter) Analyze(
	ctx context.Context,
	request domainanalysis.AnalysisRequest,
	sink port.AnalysisRecordSink,
) (domainanalysis.AnalysisSummary, error) {
	if request.Target().Root() == a.candidate {
		return domainanalysis.AnalysisSummary{}, errors.New("candidate analysis unavailable")
	}
	return a.real.Analyze(ctx, request, sink)
}

type fakeSnapshots struct {
	pair changeguard.SnapshotPair
}

func (f fakeSnapshots) Snapshots(context.Context, changeguard.SnapshotRequest) (changeguard.SnapshotPair, error) {
	return f.pair, nil
}

type fakeContext struct {
	value changeguard.ObservedContext
}

func (f fakeContext) ObserveContext(context.Context, string, string) (changeguard.ObservedContext, error) {
	return f.value, nil
}

type fakeControls struct{}

func (fakeControls) ReachedInputs(context.Context, string) ([]string, error) {
	return nil, nil
}

func TestGuardIncompleteCandidateImpactIsNotReviewable(t *testing.T) {
	baseDir := proposalRepository(t, proposalManifest)
	candidateDir := proposalRepository(t, strings.Replace(
		proposalManifest, "max_findings: 10", "max_findings: 12", 1))
	candidateCanonical, err := filepath.EvalSymlinks(candidateDir)
	require.NoError(t, err)

	adapter := conditionalAdapter{candidate: candidateCanonical, real: goadapter.Adapter{}}
	configChecker, err := configcheck.New(configcheck.Dependencies{
		Targets:   target.ConfigResolver{},
		Manifests: manifest.ConfigCompiler{},
		Adapter:   adapter,
	})
	require.NoError(t, err)
	checker, err := check.New(check.Dependencies{
		Targets:   target.ConfigResolver{},
		Manifests: manifest.ConfigCompiler{},
		Adapter:   adapter,
	})
	require.NoError(t, err)
	expected := changeguard.NewGoExpectedContext(changeguard.GoContext{
		GoVersion: "go1.27.4", GOOS: "darwin", GOARCH: "arm64", CGO: true,
	})
	guard, err := changeguard.New(changeguard.Dependencies{
		Snapshots: fakeSnapshots{pair: changeguard.SnapshotPair{
			Base:            changeguard.Snapshot{Directory: baseDir, Files: policyFiles("a")},
			Candidate:       changeguard.Snapshot{Directory: candidateDir, Files: policyFiles("b")},
			BaseCommit:      strings.Repeat("a", 40),
			CandidateCommit: strings.Repeat("b", 40),
		}},
		Context: fakeContext{value: changeguard.NewGoObservedContext(changeguard.GoContext{
			GoVersion: "go1.27.4", GOOS: "darwin", GOARCH: "arm64", CGO: true,
		})},
		Controls:     fakeControls{},
		ConfigChecks: configChecker,
		Checks:       checker,
		Targets:      target.ConfigResolver{},
		Manifests:    manifest.ConfigCompiler{},
	})
	require.NoError(t, err)

	request, err := changeguard.NewRequest(changeguard.RequestInput{
		Base:      strings.Repeat("a", 40),
		Candidate: strings.Repeat("b", 40),
		Config:    "valado.yaml",
		Expected:  expected,
	})
	require.NoError(t, err)
	result, err := guard.Guard(context.Background(), request)
	require.NoError(t, err)
	require.Equal(t, changeguarddomain.PolicyProposal, result.Classification())
	require.Equal(t, "incomplete", result.State().String())
	require.False(t, result.TechnicalReady())
	require.False(t, result.ProposalReviewable(), "incomplete candidate impact must not be review-ready")
	require.True(t, result.ReviewRequired())
	require.True(t, result.Policy().Comparable)
	require.Equal(t, 1, result.Policy().Count)
	require.Equal(t, 1, result.Impact().CheckSummary.Counts().Incomplete)
	codes := make([]string, 0, len(result.Findings()))
	for _, finding := range result.Findings() {
		codes = append(codes, finding.Code.String())
	}
	require.Contains(t, codes, "guard-candidate-incomplete")
}

func proposalRepository(t *testing.T, manifestText string) string {
	t.Helper()
	root := t.TempDir()
	write := func(name, content string) {
		path := filepath.Join(root, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	}
	write("go.mod", "module example.com/proposal\n\ngo 1.27.4\n")
	write("internal/a/a.go", "package a\n\nimport \"example.com/proposal/internal/b\"\n\nfunc A() string { return b.B() }\n")
	write("internal/b/b.go", "package b\n\nfunc B() string { return \"b\" }\n")
	write("valado.yaml", manifestText)
	return root
}

func policyFiles(policyOID string) []changeguard.SnapshotFile {
	return []changeguard.SnapshotFile{
		{Path: "go.mod", Mode: "100644", OID: strings.Repeat("1", 40)},
		{Path: "valado.yaml", Mode: "100644", OID: policyOID},
	}
}
