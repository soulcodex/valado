package cli_test

import "testing"

func TestConfigCheckRootOverlapSingleRuleAndAmbiguity(t *testing.T) {
	t.Run("single rule and additive target", func(t *testing.T) {
		root := rootCheckRepository(t, rootOverlapManifest)
		status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
		if status != 0 || stderr != "" {
			t.Fatalf("status = %d, stderr = %q, stdout = %s", status, stderr, stdout)
		}
		result := decodeResult(t, stdout)
		if result.Result != "pass" || result.Summary.Units != 3 || result.Summary.Edges != 2 {
			t.Fatalf("result = %+v, want pass", result)
		}
		report := decodeReport(t, stdout)
		counts := make(map[string]struct{ sources, targets int })
		for _, component := range report.Components {
			counts[component.Name] = struct{ sources, targets int }{component.SourceUnits, component.TargetUnits}
		}
		if counts["root"] != (struct{ sources, targets int }{1, 1}) ||
			counts["all"] != (struct{ sources, targets int }{3, 2}) {
			t.Fatalf("root/all counts = %+v / %+v", counts["root"], counts["all"])
		}
		foundRootOverlap := false
		for _, overlap := range report.Overlaps.Units {
			if overlap.Unit != "." {
				continue
			}
			foundRootOverlap = true
			if len(overlap.Components) != 2 ||
				overlap.Components[0] != "all" || overlap.Components[1] != "root" {
				t.Fatalf("root overlap components = %v", overlap.Components)
			}
		}
		if !foundRootOverlap {
			t.Fatalf("root overlap missing from %+v", report.Overlaps)
		}
	})

	t.Run("ambiguous overlap is invalid", func(t *testing.T) {
		root := rootCheckRepository(t, rootOverlapAmbiguousManifest)
		status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
		if status != 1 || stderr != "" {
			t.Fatalf("status = %d, stderr = %q, stdout = %s", status, stderr, stdout)
		}
		result := decodeResult(t, stdout)
		if result.Result != "invalid-policy" || len(result.Findings) != 1 ||
			result.Findings[0].Code != "ambiguous-source-rule" {
			t.Fatalf("result = %+v, want one ambiguous source rule", result)
		}
		report := decodeReport(t, stdout)
		if report.Coverage.AmbiguousSourceUnits.Count != 1 ||
			len(report.Coverage.AmbiguousSourceUnits.Units) != 1 ||
			report.Coverage.AmbiguousSourceUnits.Units[0] != "." {
			t.Fatalf("ambiguous units = %+v, want root", report.Coverage.AmbiguousSourceUnits)
		}
	})
}
