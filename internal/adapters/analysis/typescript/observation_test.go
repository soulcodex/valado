package typescript

import (
	"strings"
	"testing"
)

const (
	observationDigestA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	observationDigestB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

func TestControlPathsExcludeOrdinarySourceProbes(t *testing.T) {
	inputs := []collectorInput{
		{Path: "tsconfig.json", Role: "config", State: "file", SHA256: observationDigestA},
		{Path: "package.json", Role: "package-manifest", State: "file", SHA256: observationDigestA},
		{Path: "node_modules/@fixture/lib", Role: "workspace-link", State: "symlink", LinkTarget: "packages/lib"},
		{Path: "src/package.json", Role: "resolution-probe", State: "missing"},
		{Path: "src/missing.ts", Role: "resolution-probe", State: "missing"},
		{Path: "node_modules/@fixture/missing", Role: "resolution-probe", State: "missing"},
		{Path: ".", Role: "source-directory", State: "directory"},
		{Path: "src", Role: "source-directory", State: "directory"},
	}
	got := controlPaths(inputs)
	want := []string{
		"node_modules/@fixture/lib", "node_modules/@fixture/missing",
		"package.json", "src/package.json", "tsconfig.json",
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("control paths = %v, want %v", got, want)
	}
}

func TestObservationDigestsTrackTheirOwnFacts(t *testing.T) {
	stream := observationStream()
	baseline, err := observeSnapshot(stream, observationAdmission())
	if err != nil {
		t.Fatalf("observe baseline: %v", err)
	}
	again, err := observeSnapshot(observationStream(), observationAdmission())
	if err != nil {
		t.Fatalf("observe again: %v", err)
	}
	if baseline.configurationDigest != again.configurationDigest ||
		baseline.requiredSourceDigest != again.requiredSourceDigest ||
		baseline.resolutionInputDigest != again.resolutionInputDigest {
		t.Fatal("observation digests are not deterministic")
	}

	changedSource := observationStream()
	changedSource.sources[0].SHA256 = observationDigestB
	sourceEdit, err := observeSnapshot(changedSource, observationAdmission())
	if err != nil {
		t.Fatalf("observe source edit: %v", err)
	}
	if sourceEdit.requiredSourceDigest == baseline.requiredSourceDigest {
		t.Fatal("source edit did not change the required-source digest")
	}
	if sourceEdit.configurationDigest != baseline.configurationDigest ||
		sourceEdit.resolutionInputDigest != baseline.resolutionInputDigest {
		t.Fatal("source edit changed configuration or resolution digests")
	}
	if strings.Join(sourceEdit.controls, ",") != strings.Join(baseline.controls, ",") {
		t.Fatal("source edit changed reached control paths")
	}

	changedConfig := observationStream()
	changedConfig.contexts[0].ImportConditions = []string{"types", "node"}
	configEdit, err := observeSnapshot(changedConfig, observationAdmission())
	if err != nil {
		t.Fatalf("observe config edit: %v", err)
	}
	if configEdit.configurationDigest == baseline.configurationDigest {
		t.Fatal("config edit did not change the configuration digest")
	}
	if configEdit.requiredSourceDigest != baseline.requiredSourceDigest ||
		configEdit.resolutionInputDigest != baseline.resolutionInputDigest {
		t.Fatal("config edit changed required-source or resolution digests")
	}
}

func observationAdmission() profileAdmission {
	return profileAdmission{executableSHA256: observationDigestA}
}

func observationStream() *collectorStream {
	return &collectorStream{
		start: collectorStart{
			Schema:   protocolName,
			Profile:  profileName,
			BuildID:  "valado-typescript-collector/0.1.0",
			Projects: []string{"tsconfig.json"},
			target:   hostTarget{OS: "darwin", Arch: "arm64"},
		},
		contexts: []collectorContext{{
			ID:                "tsconfig.json",
			References:        []string{},
			Module:            "node16",
			Preset:            "node16",
			ImportConditions:  []string{"types", "node", "import"},
			RequireConditions: []string{"types", "node", "require"},
		}},
		inputs: []collectorInput{
			{Path: "tsconfig.json", Role: "config", State: "file", SHA256: observationDigestA},
			{Path: "package.json", Role: "package-manifest", State: "file", SHA256: observationDigestA},
			{Path: "src/package.json", Role: "resolution-probe", State: "missing"},
			{Path: "src", Role: "source-directory", State: "directory", entries: []collectorEntry{{Name: "main.ts", Type: "file"}}},
		},
		sources: []collectorSource{{
			Path:      "src/main.ts",
			SHA256:    observationDigestA,
			Media:     "script",
			Contexts:  []string{"tsconfig.json"},
			ParseGoal: pointer("unambiguous"),
			Format:    pointer("module"),
		}},
		end: collectorEnd{RequiredSources: 1, CompletedSources: 1, Contexts: 1, Inputs: 4, Sources: 1},
	}
}

func pointer(value string) *string { return &value }
