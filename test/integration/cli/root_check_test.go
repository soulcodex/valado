package cli_test

import (
	"strings"
	"testing"
)

func TestCheckRootSourceAndTargetAllowedAndDenied(t *testing.T) {
	t.Run("allowed", func(t *testing.T) {
		root := rootCheckRepository(t, rootCoverageManifest)
		status, stdout, stderr := run(t, "check", root, "--format", "json")
		if status != 0 || stderr != "" {
			t.Fatalf("status = %d, stderr = %q, stdout = %s", status, stderr, stdout)
		}
		result := decodeResult(t, stdout)
		if result.Result != "pass" || result.Summary.Units != 3 ||
			result.Summary.Edges != 2 || len(result.Findings) != 0 {
			t.Fatalf("result = %+v, want pass without findings", result)
		}
	})

	t.Run("denied", func(t *testing.T) {
		root := rootCheckRepository(t, rootDeniedManifest)
		status, stdout, stderr := run(t, "check", root, "--format", "json")
		if status != 1 {
			t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
		}
		if stderr != "" {
			t.Fatalf("stderr = %q, want empty", stderr)
		}
		result := decodeResult(t, stdout)
		if result.Result != "violation" || result.Summary.Violations != 2 ||
			result.Summary.Units != 3 || result.Summary.Edges != 2 {
			t.Fatalf("result = %+v, want two violations", result)
		}
		if len(result.Findings) != 2 {
			t.Fatalf("findings = %+v, want two", result.Findings)
		}
		rootSourceIndex, rootTargetIndex := -1, -1
		for index := range result.Findings {
			finding := &result.Findings[index]
			if finding.Source == nil || finding.Dependency == nil || finding.Location == nil {
				t.Fatalf("finding = %+v", finding)
			}
			switch {
			case finding.Source.Unit == "." && finding.Dependency.ID == "example.com/app/leaf":
				rootSourceIndex = index
			case finding.Source.Unit == "app" && finding.Dependency.ID == "example.com/app":
				rootTargetIndex = index
			}
		}
		if rootSourceIndex < 0 || rootTargetIndex < 0 {
			t.Fatalf("findings = %+v, want root source and root target", result.Findings)
		}
		rootSource := result.Findings[rootSourceIndex]
		rootTarget := result.Findings[rootTargetIndex]
		if rootSource.Rule != "root-deps" || rootSource.Dependency.Kind != "project" ||
			rootSource.Location.Path != "root.go" || rootSource.Location.Line != 3 ||
			!strings.HasPrefix(rootSource.ID, "f1_") {
			t.Fatalf("root source finding = %+v", rootSource)
		}
		if rootTarget.Rule != "app-deps" || rootTarget.Dependency.Kind != "project" ||
			rootTarget.Location.Path != "app/app.go" || rootTarget.Location.Line != 3 ||
			!strings.HasPrefix(rootTarget.ID, "f1_") {
			t.Fatalf("root target finding = %+v", rootTarget)
		}

		secondStatus, secondOutput, secondStderr := run(t, "check", root, "--format", "json")
		if secondStatus != 1 || secondStderr != "" || secondOutput != stdout {
			t.Fatalf("root check is not deterministic: status=%d stderr=%q\n%s\n%s",
				secondStatus, secondStderr, stdout, secondOutput)
		}

		status, text, stderr := run(t, "check", root, "--format", "text")
		if status != 1 || stderr != "" {
			t.Fatalf("text status = %d, stderr = %q", status, stderr)
		}
		if !strings.Contains(text, "  source: . (root)\n") ||
			!strings.Contains(text, "  source: app (app)\n") {
			t.Fatalf("text output lacks root source or target evidence: %s", text)
		}
		if strings.Contains(text, root) {
			t.Fatalf("text exposed the absolute root: %s", text)
		}

		status, explainOutput, stderr := run(t, "explain", rootSource.ID, root, "--format", "json")
		if status != 1 || stderr != "" {
			t.Fatalf("root source explain status = %d, stderr = %q, stdout = %s", status, stderr, explainOutput)
		}
		explained := decodeResult(t, explainOutput)
		if explained.Explanation == nil || explained.Explanation.Source == nil ||
			explained.Explanation.Source.Unit != "." ||
			explained.Explanation.Target == nil || explained.Explanation.Target.Unit != "leaf" ||
			explained.Explanation.Decision == nil || explained.Explanation.Decision.Verdict != "denied" {
			t.Fatalf("root source explanation = %+v", explained.Explanation)
		}
		if len(explained.Findings) != 1 || explained.Findings[0].ID != rootSource.ID {
			t.Fatalf("root source explained findings = %+v", explained.Findings)
		}

		status, explainOutput, stderr = run(t, "explain", rootTarget.ID, root, "--format", "text")
		if status != 1 || stderr != "" {
			t.Fatalf("root target explain status = %d, stderr = %q, stdout = %s", status, stderr, explainOutput)
		}
		if !strings.Contains(explainOutput, "  source: app components=[app]\n") ||
			!strings.Contains(explainOutput, "  target: . kind=project components=[root]\n") ||
			!strings.Contains(explainOutput, "  decision: denied\n") {
			t.Fatalf("root target explain text = %s", explainOutput)
		}

		status, explainOutput, stderr = run(t, "explain", rootTarget.ID, root, "--format", "json")
		if status != 1 || stderr != "" {
			t.Fatalf("root target explain JSON status = %d, stderr = %q", status, stderr)
		}
		explained = decodeResult(t, explainOutput)
		if len(explained.Findings) != 1 || explained.Findings[0].ID != rootTarget.ID {
			t.Fatalf("root target explained findings = %+v", explained.Findings)
		}
		if explained.Explanation == nil || explained.Explanation.Target == nil ||
			explained.Explanation.Target.Unit != "." ||
			len(explained.Explanation.Target.Components) != 1 ||
			explained.Explanation.Target.Components[0] != "root" {
			t.Fatalf("root target explanation = %+v", explained.Explanation)
		}
	})
}
