//go:build integration

package typescript_test

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProductGuardTypeScriptSourceEditKeepsControls(t *testing.T) {
	family := prepareDevFamily(t)
	root, base := guardTypeScriptRepository(t, guardMainAllowed)
	writeProductFile(t, root, "src/main.ts", "export { allowed } from \"./allowed.js\";\n")
	candidate := guardCommit(t, root, "source edit")

	status, stdout, stderr := runTypeScriptGuard(t, productEnvironment(t, family.xdg), root, base,
		"--candidate", candidate)
	if status != 0 || stderr != "" {
		t.Fatalf("source edit status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	result := decodeTypeScriptGuard(t, stdout)
	if result.Result != "pass" || result.Classification != "implementation" ||
		!result.TechnicalReady || result.ReviewRequired || result.Controls.Count != 0 {
		t.Fatalf("source edit result = %+v", result)
	}
	requireTypeScriptExpectedContext(t, result)
	observation := result.observation(t)
	if observation.Adapter != "typescript/v1" ||
		observation.Protocol != "valado-typescript-facts/v1" ||
		observation.Profile != "oxc-static-v2" || observation.BuildID == "" ||
		observation.LockSHA256 == "" || observation.ExecutableSHA256 == "" ||
		observation.Target == "" {
		t.Fatalf("observation identity = %+v", observation)
	}
	if observation.Baseline.Configuration != observation.Candidate.Configuration ||
		observation.Baseline.ResolutionInput != observation.Candidate.ResolutionInput {
		t.Fatalf("source edit changed configuration or resolution: %+v", observation)
	}
	if observation.Baseline.RequiredSource == observation.Candidate.RequiredSource {
		t.Fatal("source edit did not change the required-source digest")
	}
}

func TestProductGuardTypeScriptSourceRosterAdditionKeepsControls(t *testing.T) {
	family := prepareDevFamily(t)
	root, base := guardRepository(t, "export const value = 1;\n", guardRosterPolicy)
	writeProductFile(t, root, "src/extra.ts", "export const extra = 2;\n")
	candidate := guardCommit(t, root, "add source")
	before := treeDigests(t, root)

	status, stdout, stderr := runTypeScriptGuard(t, productEnvironment(t, family.xdg), root, base,
		"--candidate", candidate)
	if status != 0 || stderr != "" {
		t.Fatalf("roster addition status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	after := treeDigests(t, root)
	if len(before) != len(after) {
		t.Fatalf("source or Git file count changed: before=%d after=%d", len(before), len(after))
	}
	for path, digest := range before {
		if after[path] != digest {
			t.Fatalf("selected guard mutated original source or Git bytes: %s", path)
		}
	}
	result := decodeTypeScriptGuard(t, stdout)
	if result.Result != "pass" || result.Classification != "implementation" ||
		!result.TechnicalReady || result.ReviewRequired || result.Controls.Count != 0 {
		t.Fatalf("roster addition result = %+v", result)
	}
	if result.Paths.Count != 1 || len(result.Paths.Paths) != 1 || result.Paths.Paths[0] != "src/extra.ts" {
		t.Fatalf("roster addition paths = %+v", result.Paths)
	}
	if result.CandidateImpact == nil || result.CandidateImpact.Check == nil ||
		result.CandidateImpact.Check.Summary.Units != 4 || result.CandidateImpact.Check.Summary.Edges != 0 ||
		result.CandidateImpact.Check.Summary.Violations != 0 || result.CandidateImpact.Check.Summary.Incomplete != 0 {
		t.Fatalf("roster addition candidate check = %+v", result.CandidateImpact)
	}
	observation := result.observation(t)
	if observation.Baseline.RequiredSource == observation.Candidate.RequiredSource {
		t.Fatal("roster addition did not change the required-source digest")
	}
	if observation.Baseline.Configuration != observation.Candidate.Configuration ||
		observation.Baseline.ResolutionInput != observation.Candidate.ResolutionInput {
		t.Fatalf("roster addition changed configuration or resolution: %+v", observation)
	}
	requireTypeScriptExpectedContext(t, result)
}

func TestProductGuardTypeScriptForbiddenDependencyIsNonPass(t *testing.T) {
	family := prepareDevFamily(t)
	root, base := guardTypeScriptRepository(t, guardMainAllowed)
	writeProductFile(t, root, "src/main.ts", guardMainForbidden)
	candidate := guardCommit(t, root, "forbidden dependency")

	status, stdout, stderr := runTypeScriptGuard(t, productEnvironment(t, family.xdg), root, base,
		"--candidate", candidate)
	if status != 1 || stderr != "" {
		t.Fatalf("forbidden status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	result := decodeTypeScriptGuard(t, stdout)
	if result.Result != "violation" || result.Classification != "implementation" ||
		result.TechnicalReady || result.ReviewRequired || result.CandidateImpact == nil {
		t.Fatalf("forbidden result = %+v", result)
	}
	if result.CandidateImpact.Check == nil || len(result.CandidateImpact.Check.Findings) == 0 ||
		result.CandidateImpact.Check.Findings[0].Code != "dependency-not-allowed" {
		t.Fatalf("candidate check impact = %+v", result.CandidateImpact)
	}
	if !hasGuardFinding(result, "guard-candidate-not-ready") {
		t.Fatalf("guard findings = %+v", result.Findings)
	}
}

func TestProductGuardTypeScriptNearerManifestChangeRequiresReview(t *testing.T) {
	family := prepareDevFamily(t)

	t.Run("added", func(t *testing.T) {
		root, base := guardTypeScriptRepository(t, guardMainAllowed)
		writeProductFile(t, root, "src/package.json", "{\"type\":\"module\"}\n")
		candidate := guardCommit(t, root, "add nearer manifest")
		result := requireTypeScriptControlChange(t, productEnvironment(t, family.xdg), root, base, candidate, "src/package.json")
		observation := result.observation(t)
		if observation.Baseline.ResolutionInput == observation.Candidate.ResolutionInput {
			t.Fatal("added nearer manifest did not change the resolution digest")
		}
		if observation.Baseline.Configuration != observation.Candidate.Configuration {
			t.Fatal("added nearer manifest changed the configuration digest")
		}
	})

	t.Run("removed", func(t *testing.T) {
		root, _ := guardTypeScriptRepository(t, guardMainAllowed)
		writeProductFile(t, root, "src/package.json", "{\"type\":\"module\"}\n")
		base := guardCommit(t, root, "base nearer manifest")
		if err := os.Remove(filepath.Join(root, "src", "package.json")); err != nil {
			t.Fatalf("remove nearer manifest: %v", err)
		}
		candidate := guardCommit(t, root, "remove nearer manifest")
		result := requireTypeScriptControlChange(t, productEnvironment(t, family.xdg), root, base, candidate, "src/package.json")
		observation := result.observation(t)
		if observation.Baseline.ResolutionInput == observation.Candidate.ResolutionInput {
			t.Fatal("removed nearer manifest did not change the resolution digest")
		}
	})
}

func TestProductGuardTypeScriptConfigChangeRequiresReview(t *testing.T) {
	family := prepareDevFamily(t)
	root, base := guardTypeScriptRepository(t, guardMainAllowed)
	writeProductFile(t, root, "tsconfig.json",
		"{\"compilerOptions\":{\"module\":\"node16\",\"moduleResolution\":\"node16\",\"noEmit\":true},\"include\":[\"src/**/*.ts\"]}\n")
	candidate := guardCommit(t, root, "config edit")

	result := requireTypeScriptControlChange(t, productEnvironment(t, family.xdg), root, base, candidate, "tsconfig.json")
	observation := result.observation(t)
	if observation.Baseline.Configuration == observation.Candidate.Configuration {
		t.Fatal("config edit did not change the configuration digest")
	}
	if observation.Baseline.ResolutionInput != observation.Candidate.ResolutionInput {
		t.Fatal("config edit changed the resolution digest")
	}
}

func TestProductGuardTypeScriptUnavailablePreparationIsIncomplete(t *testing.T) {
	root, base := guardTypeScriptRepository(t, guardMainAllowed)
	status, stdout, stderr := runTypeScriptGuard(t, unavailableEnvironment(t), root, base,
		"--candidate", base)
	if status != 1 || stderr != "" {
		t.Fatalf("unavailable status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	result := decodeTypeScriptGuard(t, stdout)
	if result.Result != "incomplete" || result.TechnicalReady || result.Context.Verified ||
		len(result.Context.Observed) != 0 {
		t.Fatalf("unavailable result = %+v", result)
	}
	requireTypeScriptExpectedContext(t, result)
}

func TestProductGuardTypeScriptRejectsGoOnlyFlags(t *testing.T) {
	family := prepareDevFamily(t)
	root, base := guardTypeScriptRepository(t, guardMainAllowed)
	status, stdout, stderr := runTypeScriptGuard(t, productEnvironment(t, family.xdg), root, base,
		"--candidate", base,
		"--go-version=", "--goos=", "--goarch=", "--cgo=")
	if status != 2 || stdout != "" || stderr != "valado: invalid invocation\n" {
		t.Fatalf("go-only flags status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
}

func requireTypeScriptControlChange(
	t *testing.T,
	environment []string, root, base, candidate, control string,
) guardProductResult {
	t.Helper()
	status, stdout, stderr := runTypeScriptGuard(t, environment, root, base,
		"--candidate", candidate)
	if status != 0 || stderr != "" {
		t.Fatalf("control change status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	result := decodeTypeScriptGuard(t, stdout)
	if result.Result != "pass" || result.Classification != "control-change" ||
		!result.TechnicalReady || !result.ReviewRequired || result.ProposalReviewable {
		t.Fatalf("control change result = %+v", result)
	}
	if !containsPath(result.Controls.Paths, control) {
		t.Fatalf("changed controls = %+v, want %s", result.Controls, control)
	}
	if !containsPath(result.Paths.Paths, control) {
		t.Fatalf("changed paths = %+v, want %s", result.Paths, control)
	}
	requireTypeScriptExpectedContext(t, result)
	return result
}
