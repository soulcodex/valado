package changeguard_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/soulcodex/valado/internal/application/changeguard"
)

const (
	digestA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	digestB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	digestC = "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
)

func TestTypeScriptStableVerificationIgnoresSnapshotDigests(t *testing.T) {
	expected, err := changeguard.NewTypeScriptExpectedContext(changeguard.TypeScriptContext{
		Protocol:         "valado-typescript-facts/v1",
		Profile:          changeguard.TypeScriptProfile,
		Projects:         []string{"tsconfig.json"},
		LockSHA256:       digestA,
		Target:           "darwin/arm64",
		ExecutableSHA256: digestB,
	})
	require.NoError(t, err)
	observed, err := changeguard.NewTypeScriptObservedContext(changeguard.TypeScriptObservation{
		Protocol:         "valado-typescript-facts/v1",
		Profile:          changeguard.TypeScriptProfile,
		Projects:         []string{"tsconfig.json"},
		BuildID:          "valado-typescript-collector/0.1.0",
		LockSHA256:       digestA,
		Target:           "darwin/arm64",
		ExecutableSHA256: digestB,
		Baseline:         changeguard.TypeScriptSnapshotObservation{ConfigurationDigest: digestA, RequiredSourceDigest: digestB, ResolutionInputDigest: digestC},
		Candidate:        changeguard.TypeScriptSnapshotObservation{ConfigurationDigest: digestC, RequiredSourceDigest: digestA, ResolutionInputDigest: digestB},
	})
	require.NoError(t, err)
	require.True(t, observed.Verify(expected), "changing snapshot digests must not change stable verification")

	changed, err := changeguard.NewTypeScriptObservedContext(changeguard.TypeScriptObservation{
		Protocol:         "valado-typescript-facts/v1",
		Profile:          changeguard.TypeScriptProfile,
		Projects:         []string{"tsconfig.json"},
		BuildID:          "valado-typescript-collector/0.1.0",
		LockSHA256:       digestA,
		Target:           "darwin/arm64",
		ExecutableSHA256: digestB,
		Baseline:         changeguard.TypeScriptSnapshotObservation{ConfigurationDigest: digestB, RequiredSourceDigest: digestC, ResolutionInputDigest: digestA},
		Candidate:        changeguard.TypeScriptSnapshotObservation{ConfigurationDigest: digestA, RequiredSourceDigest: digestB, ResolutionInputDigest: digestC},
	})
	require.NoError(t, err)
	require.True(t, changed.Verify(expected))

	selection, err := changeguard.NewTypeScriptObservedContext(changeguard.TypeScriptObservation{
		Protocol:         "valado-typescript-facts/v1",
		Profile:          changeguard.TypeScriptProfile,
		Projects:         []string{"src/tsconfig.json", "tsconfig.json"},
		BuildID:          "valado-typescript-collector/0.1.0",
		LockSHA256:       digestA,
		Target:           "darwin/arm64",
		ExecutableSHA256: digestB,
		Baseline:         changeguard.TypeScriptSnapshotObservation{ConfigurationDigest: digestA, RequiredSourceDigest: digestB, ResolutionInputDigest: digestC},
		Candidate:        changeguard.TypeScriptSnapshotObservation{ConfigurationDigest: digestA, RequiredSourceDigest: digestB, ResolutionInputDigest: digestC},
	})
	require.NoError(t, err)
	require.False(t, selection.Verify(expected), "changed project selection must not verify")

	installed, err := changeguard.NewTypeScriptExpectedContext(changeguard.TypeScriptContext{
		Protocol:         "valado-typescript-facts/v1",
		Profile:          changeguard.TypeScriptProfile,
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
	_, err := changeguard.NewTypeScriptExpectedContext(changeguard.TypeScriptContext{
		Protocol: "valado-typescript-facts/v1",
		Profile:  changeguard.TypeScriptProfile,
		Projects: []string{"tsconfig.json", "tsconfig.json"},
	})
	require.Error(t, err)
	_, err = changeguard.NewTypeScriptExpectedContext(changeguard.TypeScriptContext{
		Protocol: "valado-typescript-facts/v1",
		Profile:  changeguard.TypeScriptProfile,
		Projects: []string{"../tsconfig.json"},
	})
	require.Error(t, err)
	_, err = changeguard.NewTypeScriptExpectedContext(changeguard.TypeScriptContext{
		Protocol: "valado-typescript-facts/v1",
		Profile:  changeguard.TypeScriptProfile,
		Projects: []string{"tsconfig.json"},
		Target:   "darwin",
	})
	require.Error(t, err)
}

func TestGoStableVerificationComparesExactContext(t *testing.T) {
	expected := changeguard.NewGoExpectedContext(changeguard.GoContext{
		GoVersion: "go1.27.4", GOOS: "darwin", GOARCH: "arm64", CGO: true,
	})
	observed := changeguard.NewGoObservedContext(changeguard.GoContext{
		GoVersion: "go1.27.4", GOOS: "darwin", GOARCH: "arm64", CGO: true,
	})
	require.True(t, observed.Verify(expected))
	require.False(t, changeguard.NewGoObservedContext(changeguard.GoContext{
		GoVersion: "go1.27.4", GOOS: "linux", GOARCH: "arm64", CGO: true,
	}).Verify(expected))
	require.True(t, observed.Expected().Equal(expected))
}
