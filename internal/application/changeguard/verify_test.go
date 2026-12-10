package changeguard_test

import (
	"context"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	goadapter "github.com/soulcodex/valado/internal/adapters/analysis/go"
	"github.com/soulcodex/valado/internal/adapters/manifest"
	"github.com/soulcodex/valado/internal/adapters/target"
	"github.com/soulcodex/valado/internal/application/changeguard"
	"github.com/soulcodex/valado/internal/application/check"
	"github.com/soulcodex/valado/internal/application/configcheck"
)

func TestGuardVerifyFailureIsNonPass(t *testing.T) {
	baseDir := proposalRepository(t, proposalManifest)
	candidateDir := proposalRepository(t, proposalManifest)
	expected := observedContext(t)
	goContext, ok := expected.Go()
	require.True(t, ok)
	adapter := goadapter.Adapter{}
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
	guard, err := changeguard.New(changeguard.Dependencies{
		Snapshots: fakeSnapshots{pair: changeguard.SnapshotPair{
			Base:            changeguard.Snapshot{Directory: baseDir, Files: policyFiles("a")},
			Candidate:       changeguard.Snapshot{Directory: candidateDir, Files: policyFiles("a")},
			BaseCommit:      strings.Repeat("a", 40),
			CandidateCommit: strings.Repeat("b", 40),
			Verify:          func() error { return changeguard.ErrSnapshotUnsafe },
		}},
		Context:      fakeContext{value: changeguard.NewGoObservedContext(goContext)},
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
	require.Equal(t, "incomplete", result.State().String())
	require.False(t, result.TechnicalReady())
	require.False(t, result.ProposalReviewable())
	require.Equal(t, "guard-snapshot-rejected", result.Findings()[0].Code.String())
}

func observedContext(t *testing.T) changeguard.ExpectedContext {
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
	return changeguard.NewGoExpectedContext(changeguard.GoContext{
		GoVersion: values.GoVersion,
		GOOS:      values.GOOS,
		GOARCH:    values.GOARCH,
		CGO:       values.CGOEnabled == "1",
	})
}
