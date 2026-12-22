package changeguard_test

import (
	"context"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	adaptergoanalysis "github.com/soulcodex/valado/internal/adapters/analysis/go"
	adaptermanifest "github.com/soulcodex/valado/internal/adapters/manifest"
	adaptertarget "github.com/soulcodex/valado/internal/adapters/target"
	applicationchangeguard "github.com/soulcodex/valado/internal/application/changeguard"
	applicationcheck "github.com/soulcodex/valado/internal/application/check"
	applicationconfigcheck "github.com/soulcodex/valado/internal/application/configcheck"
)

func TestGuardVerifyFailureIsNonPass(t *testing.T) {
	baseDir := proposalRepository(t, proposalManifest)
	candidateDir := proposalRepository(t, proposalManifest)
	expected := observedContext(t)
	goContext, ok := expected.Go()
	require.True(t, ok)
	adapter := adaptergoanalysis.Adapter{}
	configChecker, err := applicationconfigcheck.New(applicationconfigcheck.Dependencies{
		Targets:   adaptertarget.ConfigResolver{},
		Manifests: adaptermanifest.ConfigCompiler{},
		Adapter:   adapter,
	})
	require.NoError(t, err)
	checker, err := applicationcheck.New(applicationcheck.Dependencies{
		Targets:   adaptertarget.ConfigResolver{},
		Manifests: adaptermanifest.ConfigCompiler{},
		Adapter:   adapter,
	})
	require.NoError(t, err)
	guard, err := applicationchangeguard.New(applicationchangeguard.Dependencies{
		Snapshots: fakeSnapshots{pair: applicationchangeguard.SnapshotPair{
			Base:            applicationchangeguard.Snapshot{Directory: baseDir, Files: policyFiles("a")},
			Candidate:       applicationchangeguard.Snapshot{Directory: candidateDir, Files: policyFiles("a")},
			BaseCommit:      strings.Repeat("a", 40),
			CandidateCommit: strings.Repeat("b", 40),
			Verify:          func() error { return applicationchangeguard.ErrSnapshotUnsafe },
		}},
		Context:      fakeContext{value: applicationchangeguard.NewGoObservedContext(goContext)},
		Controls:     fakeControls{},
		ConfigChecks: configChecker,
		Checks:       checker,
		Targets:      adaptertarget.ConfigResolver{},
		Manifests:    adaptermanifest.ConfigCompiler{},
	})
	require.NoError(t, err)
	request, err := applicationchangeguard.NewRequest(applicationchangeguard.RequestInput{
		Base:      strings.Repeat("a", 40),
		Candidate: strings.Repeat("b", 40),
		Config:    "valado.yaml",
		Expected:  expected,
	})
	require.NoError(t, err)
	result, err := guard.Guard(context.Background(), request)
	require.NoError(t, err)
	require.Equal(t, "incomplete", result.State().String())
	require.False(t, result.TechnicalReady())
	require.False(t, result.ProposalReviewable())
	require.Equal(t, "guard-snapshot-rejected", result.Findings()[0].Code.String())
}

func observedContext(t *testing.T) applicationchangeguard.ExpectedContext {
	t.Helper()
	command := exec.CommandContext(t.Context(), "go", "env", "-json",
		"GOVERSION", "GOOS", "GOARCH", "CGO_ENABLED")
	output, err := command.Output()
	require.NoError(t, err)
	var values struct {
		GoVersion  string `json:"GOVERSION"`
		GOOS       string `json:"GOOS"`
		GOARCH     string `json:"GOARCH"`
		CGOEnabled string `json:"CGO_ENABLED"`
	}
	require.NoError(t, json.Unmarshal(output, &values))
	return applicationchangeguard.NewGoExpectedContext(applicationchangeguard.GoContext{
		GoVersion: values.GoVersion,
		GOOS:      values.GOOS,
		GOARCH:    values.GOARCH,
		CGO:       values.CGOEnabled == "1",
	})
}
