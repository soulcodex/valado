package cli_test

import (
	"strings"
	"testing"
)

func explainFindingID(t *testing.T, output string) string {
	t.Helper()
	result := decodeResult(t, output)
	if len(result.Findings) != 1 || result.Findings[0].ID == "" {
		t.Fatalf("findings = %+v, want one stable finding", result.Findings)
	}
	return result.Findings[0].ID
}

func TestExplainReplaysFullAnalysisAndReturnsTargetedEvidence(t *testing.T) {
	root := checkRepository(t, checkViolationManifest)
	checkStatus, checkOutput, checkStderr := run(t, "check", root, "--format", "json")
	if checkStatus != 1 || checkStderr != "" {
		t.Fatalf("check status = %d, stderr = %q", checkStatus, checkStderr)
	}
	checkResult := decodeResult(t, checkOutput)
	targetID := explainFindingID(t, checkOutput)

	status, stdout, stderr := run(t, "explain", targetID, root, "--format", "json")
	if status != 1 {
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.APIVersion != "valado.soulcodex.link/v1alpha1" ||
		result.Kind != "ExplainResult" || result.Result != "violation" {
		t.Fatalf("result envelope = %+v", result)
	}
	if result.PolicyHash != checkResult.PolicyHash || result.PolicyHash == "" {
		t.Fatalf("policyHash = %q, want the check hash %q", result.PolicyHash, checkResult.PolicyHash)
	}
	if result.Config == nil || result.Config.Path != "valado.yaml" {
		t.Fatalf("config = %+v, want valado.yaml", result.Config)
	}
	if result.Summary != checkResult.Summary {
		t.Fatalf("summary = %+v, want the full check summary %+v", result.Summary, checkResult.Summary)
	}
	if len(result.Findings) != 1 || result.Findings[0].ID != targetID ||
		result.Findings[0].Code != "dependency-not-allowed" {
		t.Fatalf("findings = %+v", result.Findings)
	}
	explanation := result.Explanation
	if explanation == nil {
		t.Fatal("explanation is missing")
	}
	if explanation.Rule == nil || explanation.Rule.ID != "app-deps" ||
		explanation.Rule.Component != "app" || explanation.Rule.Kind != "standard" {
		t.Fatalf("rule = %+v", explanation.Rule)
	}
	if len(explanation.Rule.AllowedTargets) != 0 ||
		len(explanation.Rule.AllowedKinds) != 1 ||
		explanation.Rule.AllowedKinds[0] != "standard-library" {
		t.Fatalf("rule permission surface = %+v", explanation.Rule)
	}
	if explanation.Target == nil || explanation.Target.Unit != "internal/domain" ||
		explanation.Target.Kind != "project" ||
		len(explanation.Target.Components) != 1 ||
		explanation.Target.Components[0] != "domain" {
		t.Fatalf("target = %+v", explanation.Target)
	}
	if explanation.Decision == nil || explanation.Decision.Verdict != "denied" {
		t.Fatalf("decision = %+v", explanation.Decision)
	}
	if explanation.Source == nil || explanation.Source.Unit != "internal/app" ||
		len(explanation.Source.Components) != 1 || explanation.Source.Components[0] != "app" {
		t.Fatalf("source = %+v", explanation.Source)
	}
	for _, forbidden := range []string{root, "accepted", "accept", "reason", "owner", "reference"} {
		if strings.Contains(stdout, forbidden) {
			t.Fatalf("JSON contains forbidden evidence %q: %s", forbidden, stdout)
		}
	}

	secondStatus, secondOutput, secondStderr := run(t, "explain", targetID, root, "--format", "json")
	if secondStatus != 1 || secondStderr != "" {
		t.Fatalf("second status = %d, stderr = %q", secondStatus, secondStderr)
	}
	if secondOutput != stdout {
		t.Fatalf("explain JSON is not deterministic:\n%s\n%s", stdout, secondOutput)
	}
}

func TestExplainTextRendersTheSameTypedEvidence(t *testing.T) {
	root := checkRepository(t, checkViolationManifest)
	_, checkOutput, _ := run(t, "check", root, "--format", "json")
	targetID := explainFindingID(t, checkOutput)
	status, stdout, stderr := run(t, "explain", targetID, root, "--format", "text")
	if status != 1 {
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	for _, want := range []string{
		"explain: violation\n",
		"config: valado.yaml\n",
		"summary: units=2 edges=2 violations=1",
		"findings:\n- violation dependency-not-allowed: the dependency is not allowed\n",
		"  id: " + targetID + "\n",
		"  source: internal/app (app)\n",
		"  dependency: example.com/app/internal/domain (project)\n",
		"  rule: app-deps\n",
		"explanation:\n",
		"  source: internal/app components=[app]\n",
		"  target: internal/domain kind=project components=[domain]\n",
		"  decision: denied\n",
	} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("text output lacks %q:\n%s", want, stdout)
		}
	}
	if strings.Contains(stdout, root) || strings.Contains(stdout, "accepted") {
		t.Fatalf("text exposed unsafe evidence: %s", stdout)
	}
}

func TestExplainNoMatchReturnsFindingNotObserved(t *testing.T) {
	root := checkRepository(t, checkPassManifest)
	targetID := "f1_" + strings.Repeat("0", 64)
	status, stdout, stderr := run(t, "explain", targetID, root, "--format", "json")
	if status != 1 {
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Kind != "ExplainResult" || result.Result != "incomplete" {
		t.Fatalf("result = %+v, want incomplete ExplainResult", result)
	}
	if result.Explanation != nil {
		t.Fatal("no-match result synthesized an explanation")
	}
	if result.PolicyHash == "" || result.Config == nil || result.Config.Path != "valado.yaml" {
		t.Fatalf("result lacks current provenance: %+v", result)
	}
	if result.Summary.Incomplete != 1 {
		t.Fatalf("summary = %+v, want one explain-level incomplete finding", result.Summary)
	}
	if len(result.Findings) != 1 || result.Findings[0].Code != "finding-not-observed" ||
		result.Findings[0].ID != "" || result.Findings[0].State != "incomplete" {
		t.Fatalf("findings = %+v, want fixed finding-not-observed", result.Findings)
	}
	if strings.Contains(stdout, root) {
		t.Fatalf("JSON exposed the absolute root: %s", stdout)
	}
}

func TestExplainMalformedFindingIDAndArgumentsExitTwo(t *testing.T) {
	root := checkRepository(t, checkPassManifest)
	valid := "f1_" + strings.Repeat("0", 64)
	for _, args := range [][]string{
		{"explain"},
		{"explain", "f1_" + strings.Repeat("0", 63), root},
		{"explain", "f1_" + strings.Repeat("A", 64), root},
		{"explain", "f2_" + strings.Repeat("0", 64), root},
		{"explain", "not-a-finding", "/Users/example/secret"},
		{"explain", valid, root, root},
		{"explain", valid, root, "--format", "yaml"},
		{"explain", valid, root, "--unknown=/Users/example/secret"},
	} {
		status, stdout, stderr := run(t, args...)
		if status != 2 {
			t.Fatalf("%v status = %d, want 2; stdout=%s stderr=%s", args, status, stdout, stderr)
		}
		if stdout != "" {
			t.Fatalf("%v stdout = %q, want empty", args, stdout)
		}
		if stderr != "valado: invalid invocation\n" {
			t.Fatalf("%v stderr = %q, want safe invocation error", args, stderr)
		}
		if strings.Contains(stderr, "/Users/example") {
			t.Fatalf("%v stderr echoed user input: %q", args, stderr)
		}
	}
}
