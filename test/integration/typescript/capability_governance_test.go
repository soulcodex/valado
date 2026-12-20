//go:build integration

package typescript_test

import (
	"encoding/json"
	"testing"
)

const mixedGovernanceManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  backend:
    paths: ["backend", "backend/**"]
  app:
    paths: ["src/**"]
capabilities:
  backend-api:
    target: backend
    go:
      package: example.com/missing/backend
      functions: [Run]
    reason: Use the backend entrypoint.
    owner: platform-team
    reference: MIX-3
rules:
  - id: backend-run
    from: backend
    allow:
      capabilities: [backend-api]
      kinds: [project]
  - id: app-deps
    from: app
    allow:
      components: [app]
      kinds: [project]
limits: {max_findings: 10}
`

const mixedGovernanceManifestChanged = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  backend:
    paths: ["backend", "backend/**"]
  app:
    paths: ["src/**"]
capabilities:
  backend-api:
    target: backend
    go:
      package: example.com/missing/backend
      functions: [Run]
    reason: Use the revised backend entrypoint.
    owner: platform-team
    reference: MIX-3
rules:
  - id: backend-run
    from: backend
    allow:
      capabilities: [backend-api]
      kinds: [project]
  - id: app-deps
    from: app
    allow:
      components: [app]
      kinds: [project]
limits: {max_findings: 10}
`

type mixedPolicyChange struct {
	Action   string `json:"action"`
	Entity   string `json:"entity"`
	Identity string `json:"identity"`
}

type mixedPolicyComparison struct {
	Comparable  bool                `json:"comparable"`
	Equivalent  *bool               `json:"equivalent"`
	ChangeCount int                 `json:"changeCount"`
	Changes     []mixedPolicyChange `json:"changes"`
}

type mixedGuardOutcome struct {
	Result             string                 `json:"result"`
	Classification     string                 `json:"classification"`
	TechnicalReady     bool                   `json:"technicalReady"`
	ProposalReviewable bool                   `json:"proposalReviewable"`
	ReviewRequired     bool                   `json:"reviewRequired"`
	Paths              guardProductPathSet    `json:"paths"`
	Policy             *mixedPolicyComparison `json:"policy"`
}

type mixedDiffOutcome struct {
	Result     string `json:"result"`
	Equivalent *bool  `json:"equivalent"`
	Base       *struct {
		PolicyHash string `json:"policyHash"`
	} `json:"base"`
	Candidate *struct {
		PolicyHash string `json:"policyHash"`
	} `json:"candidate"`
	Changes []mixedPolicyChange `json:"changes"`
}

func requireCapabilityPolicyChange(t *testing.T, policy *mixedPolicyComparison) {
	t.Helper()
	if policy == nil || !policy.Comparable || policy.Equivalent == nil || *policy.Equivalent {
		t.Fatalf("policy comparison = %+v", policy)
	}
	if policy.ChangeCount == 0 {
		t.Fatalf("policy change count = %d, want capability change", policy.ChangeCount)
	}
	for _, change := range policy.Changes {
		if change.Entity == "capability" && change.Identity == "backend-api" &&
			change.Action == "changed" {
			return
		}
	}
	t.Fatalf("policy changes = %+v, want changed capability backend-api", policy.Changes)
}

func mixedDiffRepository(t *testing.T, policy string) string {
	t.Helper()
	root := t.TempDir()
	writeProductFile(t, root, "package.json", "{\"type\":\"module\"}\n")
	writeProductFile(t, root, "tsconfig.json",
		"{\"compilerOptions\":{\"module\":\"node16\",\"moduleResolution\":\"node16\"},\"include\":[\"src/**/*.ts\"]}\n")
	writeProductFile(t, root, "src/main.ts",
		"import { dep } from \"./dep.js\";\nexport const value = dep;\n")
	writeProductFile(t, root, "src/dep.ts", "export const dep = 1;\n")
	writeProductFile(t, root, "valado.yaml", policy)
	return root
}

func TestProductPolicyDiffIncludesGoCapabilityChangeForTypeScript(t *testing.T) {
	family := prepareDevFamily(t)
	base := mixedDiffRepository(t, mixedGovernanceManifest)
	candidate := mixedDiffRepository(t, mixedGovernanceManifestChanged)
	status, stdout, stderr := runProduct(t, productEnvironment(t, family.xdg),
		"policy", "diff", base, candidate,
		"--adapter", "typescript", "--format", "json")
	if status != 0 || stderr != "" {
		t.Fatalf("policy diff status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	var outcome mixedDiffOutcome
	if err := json.Unmarshal([]byte(stdout), &outcome); err != nil {
		t.Fatalf("decode policy diff: %v\n%s", err, stdout)
	}
	if outcome.Result != "pass" || outcome.Equivalent == nil || *outcome.Equivalent ||
		outcome.Base == nil || outcome.Candidate == nil ||
		len(outcome.Base.PolicyHash) != 64 || len(outcome.Candidate.PolicyHash) != 64 ||
		outcome.Base.PolicyHash == outcome.Candidate.PolicyHash {
		t.Fatalf("policy diff outcome = %+v", outcome)
	}
	found := false
	for _, change := range outcome.Changes {
		if change.Entity == "capability" && change.Identity == "backend-api" &&
			change.Action == "changed" {
			found = true
		}
	}
	if !found {
		t.Fatalf("policy changes = %+v, want capability backend-api change", outcome.Changes)
	}
}

func TestProductGuardShowsCumulativeCapabilityPolicyAndSourceChange(t *testing.T) {
	family := prepareDevFamily(t)
	environment := productEnvironment(t, family.xdg)
	root, base := guardRepository(t, guardMainAllowed, mixedGovernanceManifest)
	writeProductFile(t, root, "src/main.ts", "export const value = 2;\n")
	writeProductFile(t, root, "valado.yaml", mixedGovernanceManifestChanged)
	candidate := guardCommit(t, root, "source and capability policy edit")

	status, stdout, stderr := runTypeScriptGuard(t, environment, root, base,
		"--candidate", candidate)
	if status != 1 || stderr != "" {
		t.Fatalf("guard status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	var outcome mixedGuardOutcome
	if err := json.Unmarshal([]byte(stdout), &outcome); err != nil {
		t.Fatalf("decode guard result: %v\n%s", err, stdout)
	}
	if outcome.Classification != "mixed-change" || outcome.TechnicalReady ||
		outcome.ProposalReviewable || !containsPath(outcome.Paths.Paths, "valado.yaml") ||
		!containsPath(outcome.Paths.Paths, "src/main.ts") {
		t.Fatalf("mixed guard outcome = %+v", outcome)
	}
	requireCapabilityPolicyChange(t, outcome.Policy)
}

func TestProductGuardPolicyOnlyGoCapabilityChangeIsComparable(t *testing.T) {
	family := prepareDevFamily(t)
	environment := productEnvironment(t, family.xdg)
	root, base := guardRepository(t, guardMainAllowed, mixedGovernanceManifest)
	writeProductFile(t, root, "valado.yaml", mixedGovernanceManifestChanged)
	candidate := guardCommit(t, root, "capability policy edit")

	status, stdout, stderr := runTypeScriptGuard(t, environment, root, base,
		"--candidate", candidate)
	if status != 0 || stderr != "" {
		t.Fatalf("guard status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	var outcome mixedGuardOutcome
	if err := json.Unmarshal([]byte(stdout), &outcome); err != nil {
		t.Fatalf("decode guard result: %v\n%s", err, stdout)
	}
	if outcome.Result != "pass" || outcome.Classification != "policy-proposal" ||
		!outcome.TechnicalReady || !outcome.ProposalReviewable || !outcome.ReviewRequired ||
		len(outcome.Paths.Paths) != 1 || outcome.Paths.Paths[0] != "valado.yaml" {
		t.Fatalf("policy proposal outcome = %+v", outcome)
	}
	requireCapabilityPolicyChange(t, outcome.Policy)
}
