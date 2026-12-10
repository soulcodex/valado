//go:build valado_dev

package typescript_test

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
)

const guardTypeScriptPolicy = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  main: { paths: ["src/main.ts"] }
  allowed: { paths: ["src/allowed.ts"] }
  forbidden: { paths: ["src/forbidden.ts"] }
rules:
  - id: main-deps
    from: main
    allow: { components: [allowed], kinds: [project] }
  - id: allowed-deps
    from: allowed
    allow: { kinds: [standard-library] }
  - id: forbidden-deps
    from: forbidden
    allow: { kinds: [standard-library] }
limits: { max_findings: 10 }
`

const guardMainAllowed = `import { allowed } from "./allowed.js";

export const value = allowed;
`

const guardRosterPolicy = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app: { paths: ["src/**"] }
rules:
  - id: app-deps
    from: app
    allow: { kinds: [project] }
limits: { max_findings: 10 }
`

const guardMainForbidden = `import { allowed } from "./allowed.js";
import { forbidden } from "./forbidden.js";

export const value = allowed + forbidden;
`

func guardTypeScriptRepository(t *testing.T, mainSource string) (string, string) {
	t.Helper()
	return guardRepository(t, mainSource, guardTypeScriptPolicy)
}

func guardRepository(t *testing.T, mainSource, policy string) (string, string) {
	t.Helper()
	return buildGuardRepository(t, mainSource, policy, true)
}

func guardHooksRepository(t *testing.T, mainSource, policy string) (string, string) {
	t.Helper()
	return buildGuardRepository(t, mainSource, policy, false)
}

func buildGuardRepository(t *testing.T, mainSource, policy string, disableHooks bool) (string, string) {
	t.Helper()
	root := t.TempDir()
	guardGit(t, root, "init", "-q", "-b", "main")
	guardGit(t, root, "config", "user.email", "guard@example.com")
	guardGit(t, root, "config", "user.name", "Guard Test")
	if disableHooks {
		guardGit(t, root, "config", "core.hooksPath", os.DevNull)
	}
	writeProductFile(t, root, "package.json", "{\"type\":\"module\"}\n")
	writeProductFile(t, root, "tsconfig.json",
		"{\"compilerOptions\":{\"module\":\"node16\",\"moduleResolution\":\"node16\"},\"include\":[\"src/**/*.ts\"]}\n")
	writeProductFile(t, root, "valado.yaml", policy)
	writeProductFile(t, root, "src/main.ts", mainSource)
	writeProductFile(t, root, "src/allowed.ts", "export const allowed = 1;\n")
	writeProductFile(t, root, "src/forbidden.ts", "export const forbidden = 1;\n")
	return root, guardCommit(t, root, "base")
}

func guardGit(t *testing.T, root string, args ...string) string {
	t.Helper()
	command := exec.CommandContext(t.Context(), "git", args...)
	command.Dir = root
	command.Env = guardGitEnvironment(t)
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, stderr.String())
	}
	return stdout.String()
}

// guardGitEnvironment rebuilds the trusted Git boundary instead of inheriting
// ambient configuration, global/system files or init templates.
func guardGitEnvironment(t *testing.T) []string {
	t.Helper()
	environment := []string{
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_SYSTEM=" + os.DevNull,
		"GIT_CONFIG_GLOBAL=" + os.DevNull,
		"GIT_CONFIG_COUNT=0",
		"GIT_ATTR_NOSYSTEM=1",
		"GIT_TERMINAL_PROMPT=0",
		"GIT_TEMPLATE_DIR=" + t.TempDir(),
	}
	for _, name := range []string{"PATH", "HOME", "USER", "TMPDIR"} {
		if value := os.Getenv(name); value != "" {
			environment = append(environment, name+"="+value)
		}
	}
	return environment
}

func guardCommit(t *testing.T, root, message string) string {
	t.Helper()
	guardGit(t, root, "add", "-A")
	guardGit(t, root, "commit", "-q", "-m", message)
	return strings.TrimSpace(guardGit(t, root, "rev-parse", "HEAD"))
}

func guardProductEnvironment(checkout string) []string {
	environment := []string{"RUSTUP_AUTO_INSTALL=0"}
	if checkout != "" {
		environment = append(environment, "VALADO_DEVELOPMENT_CHECKOUT="+checkout)
	}
	for _, name := range []string{"PATH", "HOME", "USER", "TMPDIR"} {
		if value := os.Getenv(name); value != "" {
			environment = append(environment, name+"="+value)
		}
	}
	return environment
}

func runTypeScriptGuard(
	t *testing.T,
	environment []string,
	root, base string,
	extra ...string,
) (int, string, string) {
	t.Helper()
	args := []string{
		"guard", root,
		"--base", base,
		"--adapter", "typescript",
		"--project", "tsconfig.json",
		"--format", "json",
	}
	args = append(args, extra...)
	return runProduct(t, environment, args...)
}

type guardProductResult struct {
	Result             string                `json:"result"`
	Classification     string                `json:"classification"`
	TechnicalReady     bool                  `json:"technicalReady"`
	ProposalReviewable bool                  `json:"proposalReviewable"`
	ReviewRequired     bool                  `json:"reviewRequired"`
	Paths              guardProductPathSet   `json:"paths"`
	Controls           guardProductPathSet   `json:"controls"`
	Context            guardProductContext   `json:"context"`
	CandidateImpact    *guardProductImpact   `json:"candidateImpact"`
	Findings           []guardProductFinding `json:"findings"`
}

type guardProductPathSet struct {
	Count     int      `json:"count"`
	Truncated bool     `json:"truncated"`
	Paths     []string `json:"paths"`
}

type guardProductContext struct {
	Expected map[string]any  `json:"expected"`
	Observed json.RawMessage `json:"observed"`
	Verified bool            `json:"verified"`
}

type guardProductObservation struct {
	Adapter          string               `json:"adapter"`
	Protocol         string               `json:"protocol"`
	Profile          string               `json:"profile"`
	Projects         []string             `json:"projects"`
	BuildID          string               `json:"buildId"`
	LockSHA256       string               `json:"lockSha256"`
	Target           string               `json:"target"`
	ExecutableSHA256 string               `json:"executableSha256"`
	Baseline         guardProductSnapshot `json:"baseline"`
	Candidate        guardProductSnapshot `json:"candidate"`
}

type guardProductSnapshot struct {
	Configuration   string `json:"configuration"`
	RequiredSource  string `json:"requiredSource"`
	ResolutionInput string `json:"resolutionInput"`
}

type guardProductImpact struct {
	Check *struct {
		State    string                `json:"state"`
		Summary  guardProductSummary   `json:"summary"`
		Findings []guardProductFinding `json:"findings"`
	} `json:"check"`
}

type guardProductSummary struct {
	Units         int  `json:"units"`
	Edges         int  `json:"edges"`
	Violations    int  `json:"violations"`
	Incomplete    int  `json:"incomplete"`
	InvalidPolicy int  `json:"invalidPolicy"`
	Truncated     bool `json:"truncated"`
}

type guardProductFinding struct {
	State string `json:"state"`
	Code  string `json:"code"`
}

func decodeTypeScriptGuard(t *testing.T, output string) guardProductResult {
	t.Helper()
	var result guardProductResult
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("decode guard result: %v\n%s", err, output)
	}
	return result
}

func (r guardProductResult) observation(t *testing.T) guardProductObservation {
	t.Helper()
	if len(r.Context.Observed) == 0 {
		t.Fatal("guard result has no TypeScript observation")
	}
	var observation guardProductObservation
	if err := json.Unmarshal(r.Context.Observed, &observation); err != nil {
		t.Fatalf("decode TypeScript observation: %v", err)
	}
	return observation
}

func requireTypeScriptExpectedContext(t *testing.T, result guardProductResult) {
	t.Helper()
	if result.Context.Expected["adapter"] != "typescript/v1" ||
		result.Context.Expected["protocol"] != "valado-typescript-facts/v1" ||
		result.Context.Expected["profile"] != "oxc-static-v1" {
		t.Fatalf("expected context = %+v", result.Context.Expected)
	}
	projects, ok := result.Context.Expected["projects"].([]any)
	if !ok || len(projects) != 1 || projects[0] != "tsconfig.json" {
		t.Fatalf("expected projects = %+v", result.Context.Expected["projects"])
	}
}

func hasGuardFinding(result guardProductResult, code string) bool {
	for _, finding := range result.Findings {
		if finding.Code == code {
			return true
		}
	}
	return false
}

func containsPath(paths []string, want string) bool {
	for _, path := range paths {
		if path == want {
			return true
		}
	}
	return false
}
