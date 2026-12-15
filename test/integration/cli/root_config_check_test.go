package cli_test

import (
	"strings"
	"testing"
)

func TestConfigCheckRepresentsRootUnitAndTarget(t *testing.T) {
	root := rootCheckRepository(t, rootCoverageManifest)
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	if status != 0 {
		t.Fatalf("status = %d, want 0, stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "pass" || result.Summary.Units != 3 || result.Summary.Edges != 2 {
		t.Fatalf("result = %+v, want pass with three units and two edges", result)
	}
	report := decodeReport(t, stdout)
	counts := make(map[string]struct{ sources, targets int })
	for _, component := range report.Components {
		counts[component.Name] = struct{ sources, targets int }{component.SourceUnits, component.TargetUnits}
	}
	want := map[string]struct{ sources, targets int }{
		"app":  {sources: 1, targets: 0},
		"leaf": {sources: 1, targets: 1},
		"root": {sources: 1, targets: 1},
	}
	for name, expected := range want {
		if counts[name] != expected {
			t.Fatalf("component %s counts = %+v, want %+v", name, counts[name], expected)
		}
	}
	if report.Coverage.UnclassifiedSourceUnits.Count != 0 ||
		report.Coverage.UnclassifiedTargetUnits.Count != 0 ||
		report.Coverage.AmbiguousSourceUnits.Count != 0 {
		t.Fatalf("coverage = %+v, want none", report.Coverage)
	}
	if strings.Contains(stdout, root) {
		t.Fatalf("JSON exposed the absolute root: %s", stdout)
	}

	status, text, stderr := run(t, "config", "check", root, "--format", "text")
	if status != 0 || stderr != "" {
		t.Fatalf("text status = %d, stderr = %q", status, stderr)
	}
	if !strings.Contains(text, "  - root kind=paths source-units=1 target-units=1") {
		t.Fatalf("text output lacks root coverage: %s", text)
	}
	if strings.Contains(text, root) {
		t.Fatalf("text exposed the absolute root: %s", text)
	}
}

func TestConfigCheckUncoveredRootIsInvalidPolicy(t *testing.T) {
	root := rootCheckRepository(t, rootUncoveredManifest)
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	if status != 1 {
		t.Fatalf("status = %d, want 1, stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "invalid-policy" || len(result.Findings) != 2 {
		t.Fatalf("result = %+v, want invalid-policy with source and target findings", result)
	}
	codes := make(map[string]bool)
	for _, finding := range result.Findings {
		codes[finding.Code] = true
	}
	if !codes["unclassified-first-party-unit"] || !codes["unclassified-first-party-target"] {
		t.Fatalf("finding codes = %v", codes)
	}
	report := decodeReport(t, stdout)
	if report.Coverage.UnclassifiedSourceUnits.Count != 1 ||
		len(report.Coverage.UnclassifiedSourceUnits.Units) != 1 ||
		report.Coverage.UnclassifiedSourceUnits.Units[0] != "." ||
		report.Coverage.UnclassifiedTargetUnits.Count != 1 ||
		len(report.Coverage.UnclassifiedTargetUnits.Units) != 1 ||
		report.Coverage.UnclassifiedTargetUnits.Units[0] != "." {
		t.Fatalf("coverage = %+v, want root source and target", report.Coverage)
	}
	if strings.Contains(stdout, root) {
		t.Fatalf("JSON exposed the absolute root: %s", stdout)
	}
}
