package changeguard_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	applicationchangeguard "github.com/soulcodex/valado/internal/application/changeguard"
)

const (
	digestA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	digestB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	digestC = "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
)

func TestTypeScriptStableVerificationIgnoresSnapshotDigests(t *testing.T) {
	expected, err := applicationchangeguard.NewTypeScriptExpectedContext(applicationchangeguard.TypeScriptContext{
		Protocol:         "valado-typescript-facts/v1",
		Profile:          applicationchangeguard.TypeScriptProfile,
		Projects:         []string{"tsconfig.json"},
		LockSHA256:       digestA,
		Target:           "darwin/arm64",
		ExecutableSHA256: digestB,
	})
	require.NoError(t, err)
	observed, err := applicationchangeguard.NewTypeScriptObservedContext(applicationchangeguard.TypeScriptObservation{
		Protocol:         "valado-typescript-facts/v1",
		Profile:          applicationchangeguard.TypeScriptProfile,
		Projects:         []string{"tsconfig.json"},
		BuildID:          "valado-typescript-collector/0.1.0",
		LockSHA256:       digestA,
		Target:           "darwin/arm64",
		ExecutableSHA256: digestB,
		Baseline:         applicationchangeguard.TypeScriptSnapshotObservation{ConfigurationDigest: digestA, RequiredSourceDigest: digestB, ResolutionInputDigest: digestC},
		Candidate:        applicationchangeguard.TypeScriptSnapshotObservation{ConfigurationDigest: digestC, RequiredSourceDigest: digestA, ResolutionInputDigest: digestB},
	})
	require.NoError(t, err)
	require.True(t, observed.Verify(expected), "changing snapshot digests must not change stable verification")

	changed, err := applicationchangeguard.NewTypeScriptObservedContext(applicationchangeguard.TypeScriptObservation{
		Protocol:         "valado-typescript-facts/v1",
		Profile:          applicationchangeguard.TypeScriptProfile,
		Projects:         []string{"tsconfig.json"},
		BuildID:          "valado-typescript-collector/0.1.0",
		LockSHA256:       digestA,
		Target:           "darwin/arm64",
		ExecutableSHA256: digestB,
		Baseline:         applicationchangeguard.TypeScriptSnapshotObservation{ConfigurationDigest: digestB, RequiredSourceDigest: digestC, ResolutionInputDigest: digestA},
		Candidate:        applicationchangeguard.TypeScriptSnapshotObservation{ConfigurationDigest: digestA, RequiredSourceDigest: digestB, ResolutionInputDigest: digestC},
	})
	require.NoError(t, err)
	require.True(t, changed.Verify(expected))

	selection, err := applicationchangeguard.NewTypeScriptObservedContext(applicationchangeguard.TypeScriptObservation{
		Protocol:         "valado-typescript-facts/v1",
		Profile:          applicationchangeguard.TypeScriptProfile,
		Projects:         []string{"src/tsconfig.json", "tsconfig.json"},
		BuildID:          "valado-typescript-collector/0.1.0",
		LockSHA256:       digestA,
		Target:           "darwin/arm64",
		ExecutableSHA256: digestB,
		Baseline:         applicationchangeguard.TypeScriptSnapshotObservation{ConfigurationDigest: digestA, RequiredSourceDigest: digestB, ResolutionInputDigest: digestC},
		Candidate:        applicationchangeguard.TypeScriptSnapshotObservation{ConfigurationDigest: digestA, RequiredSourceDigest: digestB, ResolutionInputDigest: digestC},
	})
	require.NoError(t, err)
	require.False(t, selection.Verify(expected), "changed project selection must not verify")

	installed, err := applicationchangeguard.NewTypeScriptExpectedContext(applicationchangeguard.TypeScriptContext{
		Protocol:         "valado-typescript-facts/v1",
		Profile:          applicationchangeguard.TypeScriptProfile,
		Projects:         []string{"tsconfig.json"},
		BuildID:          "valado-typescript-collector/0.2.0",
		LockSHA256:       digestA,
		Target:           "darwin/arm64",
		ExecutableSHA256: digestB,
	})
	require.NoError(t, err)
	require.False(t, changed.Verify(installed), "installed build must pin its exact build id")
}

func TestTypeScriptExpectedContextRejectsMalformedSelection(t *testing.T) {
	_, err := applicationchangeguard.NewTypeScriptExpectedContext(applicationchangeguard.TypeScriptContext{
		Protocol: "valado-typescript-facts/v1",
		Profile:  applicationchangeguard.TypeScriptProfile,
		Projects: []string{"tsconfig.json", "tsconfig.json"},
	})
	require.Error(t, err)
	_, err = applicationchangeguard.NewTypeScriptExpectedContext(applicationchangeguard.TypeScriptContext{
		Protocol: "valado-typescript-facts/v1",
		Profile:  applicationchangeguard.TypeScriptProfile,
		Projects: []string{"../tsconfig.json"},
	})
	require.Error(t, err)
	_, err = applicationchangeguard.NewTypeScriptExpectedContext(applicationchangeguard.TypeScriptContext{
		Protocol: "valado-typescript-facts/v1",
		Profile:  applicationchangeguard.TypeScriptProfile,
		Projects: []string{"tsconfig.json"},
		Target:   "darwin",
	})
	require.Error(t, err)
}

func TestGoStableVerificationComparesExactContext(t *testing.T) {
	expected := applicationchangeguard.NewGoExpectedContext(applicationchangeguard.GoContext{
		GoVersion: "go1.27.4", GOOS: "darwin", GOARCH: "arm64", CGO: true,
	})
	observed := applicationchangeguard.NewGoObservedContext(applicationchangeguard.GoContext{
		GoVersion: "go1.27.4", GOOS: "darwin", GOARCH: "arm64", CGO: true,
	})
	require.True(t, observed.Verify(expected))
	require.False(t, applicationchangeguard.NewGoObservedContext(applicationchangeguard.GoContext{
		GoVersion: "go1.27.4", GOOS: "linux", GOARCH: "arm64", CGO: true,
	}).Verify(expected))
	require.True(t, observed.Expected().Equal(expected))
}
