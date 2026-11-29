package di_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/soulcodex/valado/cmd/di"
)

const validManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  application:
    paths: ["internal/**"]
rules:
  - id: application-deps
    from: application
    allow:
      kinds: [project, external, standard-library]
limits: {max_findings: 10}
`

const absoluteSelectorManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  application:
    paths: ["/absolute/private/root"]
rules: []
limits: {max_findings: 10}
`

const capabilityManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  application:
    paths: ["internal/**"]
capabilities:
  run-entrypoint:
    target: application
    go:
      package: example.com/app/internal/app
      functions: [Run]
    reason: Invoke the contained entrypoint.
    owner: platform-team
    reference: ARCH-123
rules:
  - id: application-deps
    from: application
    allow:
      kinds: [standard-library]
limits: {max_findings: 10}
`

type checkResult struct {
	APIVersion  string              `json:"apiVersion"`
	Kind        string              `json:"kind"`
	Result      string              `json:"result"`
	PolicyHash  string              `json:"policyHash"`
	Explanation *decodedExplanation `json:"explanation"`
	Config      *struct {
		Path string `json:"path"`
	} `json:"config"`
	Summary struct {
		Units         int  `json:"units"`
		Edges         int  `json:"edges"`
		Violations    int  `json:"violations"`
		Incomplete    int  `json:"incomplete"`
		InvalidPolicy int  `json:"invalidPolicy"`
		Truncated     bool `json:"truncated"`
	} `json:"summary"`
	Findings []struct {
		ID      string `json:"id"`
		State   string `json:"state"`
		Code    string `json:"code"`
		Message string `json:"message"`
		Source  *struct {
			Unit      string `json:"unit"`
			Component string `json:"component"`
		} `json:"source"`
		Dependency *struct {
			ID   string `json:"id"`
			Kind string `json:"kind"`
		} `json:"dependency"`
		Rule       string `json:"rule"`
		Capability string `json:"capability"`
		Context    string `json:"context"`
		Location   *struct {
			Path   string `json:"path"`
			Line   int    `json:"line"`
			Column int    `json:"column"`
		} `json:"location"`
	} `json:"findings"`
}

type decodedExplanation struct {
	Source *struct {
		Unit       string   `json:"unit"`
		Components []string `json:"components"`
		Context    *struct {
			Value    string `json:"value"`
			Mode     string `json:"mode"`
			Declared *bool  `json:"declared"`
		} `json:"context"`
	} `json:"source"`
	Rule *struct {
		ID             string   `json:"id"`
		Component      string   `json:"component"`
		Priority       int      `json:"priority"`
		Kind           string   `json:"kind"`
		AllowedTargets []string `json:"allowedTargets"`
		AllowedKinds   []string `json:"allowedKinds"`
	} `json:"rule"`
	Target *struct {
		Unit       string   `json:"unit"`
		Kind       string   `json:"kind"`
		Components []string `json:"components"`
	} `json:"target"`
	Decision *struct {
		Verdict    string `json:"verdict"`
		Capability *struct {
			Name      string   `json:"name"`
			Target    string   `json:"target"`
			Package   string   `json:"package"`
			Functions []string `json:"functions"`
		} `json:"capability"`
		Exception *struct {
			ID        string `json:"id"`
			ExpiresOn string `json:"expiresOn"`
		} `json:"exception"`
	} `json:"decision"`
}

type decodedReport struct {
	Components []struct {
		Name          string `json:"name"`
		Kind          string `json:"kind"`
		SourceUnits   int    `json:"sourceUnits"`
		TargetUnits   int    `json:"targetUnits"`
		ImportMatches int    `json:"importMatches"`
		SelectedRule  string `json:"selectedRule"`
	} `json:"components"`
	Overlaps struct {
		Count int `json:"count"`
		Units []struct {
			Unit       string   `json:"unit"`
			Components []string `json:"components"`
		} `json:"units"`
	} `json:"overlaps"`
	Contexts struct {
		Mode            string   `json:"mode"`
		InferredCount   int      `json:"inferredCount"`
		Inferred        []string `json:"inferred"`
		DeclaredCount   int      `json:"declaredCount"`
		Declared        []string `json:"declared"`
		ObservedCount   int      `json:"observedCount"`
		Observed        []string `json:"observed"`
		DormantCount    int      `json:"dormantCount"`
		Dormant         []string `json:"dormant"`
		UndeclaredCount int      `json:"undeclaredCount"`
		Undeclared      []string `json:"undeclared"`
	} `json:"contexts"`
	Coverage struct {
		UnclassifiedSourceUnits struct {
			Count int      `json:"count"`
			Units []string `json:"units"`
		} `json:"unclassifiedSourceUnits"`
		UnclassifiedTargetUnits struct {
			Count int      `json:"count"`
			Units []string `json:"units"`
		} `json:"unclassifiedTargetUnits"`
		TiedSourceUnits struct {
			Count int      `json:"count"`
			Units []string `json:"units"`
		} `json:"tiedSourceUnits"`
	} `json:"coverage"`
}

const testVersion = "v0.1.0"

func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	status := di.Run(t.Context(), args, &stdout, &stderr, testVersion)
	return status, stdout.String(), stderr.String()
}

func decodeResult(t *testing.T, output string) checkResult {
	t.Helper()
	var result checkResult
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("decode JSON result: %v\n%s", err, output)
	}
	return result
}

func decodeReport(t *testing.T, output string) decodedReport {
	t.Helper()
	var envelope struct {
		Report decodedReport `json:"report"`
	}
	if err := json.Unmarshal([]byte(output), &envelope); err != nil {
		t.Fatalf("decode JSON report: %v\n%s", err, output)
	}
	return envelope.Report
}

const initModeline = "# yaml-language-server: $schema=https://raw.githubusercontent.com/soulcodex/valado/v0.1.0/schemas/valado.schema.json" // x-release-please-version

func repositoryFiles(t *testing.T, root string) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path != root && entry.Name() == ".git" {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(relative))
		return nil
	})
	if err != nil {
		t.Fatalf("walk %q: %v", root, err)
	}
	sort.Strings(files)
	return files
}

func TestRootHelpStatesLanguageIndependentCoreAndShippedGoAdapter(t *testing.T) {
	status, stdout, stderr := run(t, "--help")
	if status != 0 {
		t.Fatalf("status = %d, stderr = %q", status, stderr)
	}
	if strings.Contains(stdout, "Advisory Go dependency-boundary CLI") {
		t.Fatalf("root help identifies Valado as Go-only:\n%s", stdout)
	}
	help := strings.ToLower(stdout)
	for _, want := range []string{
		"language-independent policy core",
		"ships one analysis adapter",
		"the go adapter",
	} {
		if !strings.Contains(help, want) {
			t.Errorf("root help does not mention %q:\n%s", want, stdout)
		}
	}
}

func TestInitCreatesEmptyRepositoryStarterAndConfigCheckPasses(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatalf("Mkdir(.git): %v", err)
	}
	writeFile(t, filepath.Join(root, ".git", "HEAD"), "ref: refs/heads/main\n")

	status, stdout, stderr := run(t, "init", root)
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	files := repositoryFiles(t, root)
	if strings.Join(files, "\n") != "valado.yaml" {
		t.Fatalf("created files = %v, want only valado.yaml", files)
	}
	data, err := os.ReadFile(filepath.Join(root, "valado.yaml"))
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	lines := strings.Split(string(data), "\n")
	if len(lines) == 0 || lines[0] != initModeline {
		t.Fatalf("first line = %q, want %q", lines[0], initModeline)
	}
	if !strings.Contains(string(data), "max_findings:") {
		t.Fatalf("starter does not declare limits.max_findings:\n%s", data)
	}
	if !strings.Contains(stdout, "Next steps:") ||
		!strings.Contains(stdout, "https://github.com/soulcodex/valado") {
		t.Fatalf("stdout = %q, want concise next steps and documentation link", stdout)
	}
	if strings.Contains(stdout, root) || strings.Contains(stderr, root) {
		t.Fatalf("init output exposed the absolute root; stdout=%s stderr=%s", stdout, stderr)
	}

	checkStatus, checkOutput, checkStderr := run(t, "config", "check", root, "--format", "json")
	if checkStatus != 0 {
		t.Fatalf("config check status = %d, want 0; stderr=%s stdout=%s", checkStatus, checkStderr, checkOutput)
	}
	if checkStderr != "" {
		t.Fatalf("config check stderr = %q, want empty", checkStderr)
	}
	result := decodeResult(t, checkOutput)
	if result.Result != "pass" || result.Summary.Units != 0 || result.Summary.Edges != 0 ||
		result.Summary.Incomplete != 0 || result.Summary.InvalidPolicy != 0 ||
		result.Summary.Truncated {
		t.Fatalf("config check result = %+v, want an empty-repository pass", result)
	}
	if len(result.Findings) != 0 {
		t.Fatalf("findings = %+v, want none", result.Findings)
	}
	if result.Config == nil || result.Config.Path != "valado.yaml" {
		t.Fatalf("config = %+v, want valado.yaml", result.Config)
	}
}

func TestInitCreatesCustomNestedConfig(t *testing.T) {
	root := filepath.Join(t.TempDir(), "repo")
	if err := os.MkdirAll(filepath.Join(root, "config"), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	status, stdout, stderr := run(t, "init", root, "--config", "config/team.yaml")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	files := repositoryFiles(t, root)
	if strings.Join(files, "\n") != "config/team.yaml" {
		t.Fatalf("created files = %v, want only config/team.yaml", files)
	}
	checkStatus, checkOutput, checkStderr := run(
		t,
		"config", "check", root,
		"--config", "config/team.yaml",
		"--format", "json",
	)
	if checkStatus != 0 {
		t.Fatalf("config check status = %d, want 0; stderr=%s stdout=%s", checkStatus, checkStderr, checkOutput)
	}
	result := decodeResult(t, checkOutput)
	if result.Result != "pass" || result.Config == nil || result.Config.Path != "config/team.yaml" {
		t.Fatalf("config check result = %+v, want pass with config provenance", result)
	}
	if strings.Contains(stdout, root) {
		t.Fatalf("init output exposed the absolute root: %s", stdout)
	}
}

func TestInitWithoutRootUsesDiscoveryAndCreatesContainedConfig(t *testing.T) {
	requireGit(t)
	repo := filepath.Join(t.TempDir(), "repo")
	initGitRepository(t, repo)
	service := filepath.Join(repo, "service")
	if err := os.Mkdir(service, 0o755); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	t.Chdir(service)

	status, stdout, stderr := run(t, "init", "--config", "valado.yaml")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	files := repositoryFiles(t, repo)
	if strings.Join(files, "\n") != "service/valado.yaml" {
		t.Fatalf("created files = %v, want only service/valado.yaml", files)
	}
	if strings.Contains(stdout, repo) {
		t.Fatalf("init output exposed the absolute root: %s", stdout)
	}

	checkStatus, checkOutput, checkStderr := run(
		t,
		"config", "check", repo,
		"--config", "service/valado.yaml",
		"--format", "json",
	)
	if checkStatus != 0 {
		t.Fatalf("config check status = %d, want 0; stderr=%s stdout=%s", checkStatus, checkStderr, checkOutput)
	}
	result := decodeResult(t, checkOutput)
	if result.Result != "pass" || result.Config == nil || result.Config.Path != "service/valado.yaml" {
		t.Fatalf("config check result = %+v, want pass with contained provenance", result)
	}
}

func TestInitPreservesExistingFile(t *testing.T) {
	root := t.TempDir()
	destination := filepath.Join(root, "valado.yaml")
	writeFile(t, destination, "existing: true\n")

	status, stdout, stderr := run(t, "init", root)
	if status != 2 {
		t.Fatalf("status = %d, want 2; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q, want empty", stdout)
	}
	if stderr != "valado: invalid invocation\n" {
		t.Fatalf("stderr = %q, want safe invocation error", stderr)
	}
	data, err := os.ReadFile(destination)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(data) != "existing: true\n" {
		t.Fatalf("existing file was modified: %q", data)
	}
}

func TestInitRefusesContainedDanglingAndEscapingSymlinks(t *testing.T) {
	t.Run("contained", func(t *testing.T) {
		root := t.TempDir()
		target := filepath.Join(root, "real.yaml")
		writeFile(t, target, "existing: true\n")
		if err := os.Symlink("real.yaml", filepath.Join(root, "valado.yaml")); err != nil {
			t.Fatalf("Symlink: %v", err)
		}

		status, stdout, stderr := run(t, "init", root)
		if status != 2 || stdout != "" || stderr != "valado: invalid invocation\n" {
			t.Fatalf("status=%d stdout=%q stderr=%q", status, stdout, stderr)
		}
		data, err := os.ReadFile(target)
		if err != nil {
			t.Fatalf("ReadFile: %v", err)
		}
		if string(data) != "existing: true\n" {
			t.Fatalf("symlink target was modified: %q", data)
		}
	})

	t.Run("dangling", func(t *testing.T) {
		root := t.TempDir()
		destination := filepath.Join(root, "valado.yaml")
		if err := os.Symlink("missing.yaml", destination); err != nil {
			t.Fatalf("Symlink: %v", err)
		}

		status, stdout, stderr := run(t, "init", root)
		if status != 2 || stdout != "" || stderr != "valado: invalid invocation\n" {
			t.Fatalf("status=%d stdout=%q stderr=%q", status, stdout, stderr)
		}
		info, err := os.Lstat(destination)
		if err != nil {
			t.Fatalf("Lstat: %v", err)
		}
		if info.Mode()&os.ModeSymlink == 0 {
			t.Fatal("dangling symlink was replaced")
		}
		if _, err := os.Stat(destination); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("dangling symlink target exists: %v", err)
		}
	})

	t.Run("escaping", func(t *testing.T) {
		root := t.TempDir()
		outside := t.TempDir()
		outsideFile := filepath.Join(outside, "outside.yaml")
		writeFile(t, outsideFile, "outside: true\n")
		if err := os.Symlink(outsideFile, filepath.Join(root, "valado.yaml")); err != nil {
			t.Fatalf("Symlink: %v", err)
		}

		status, stdout, stderr := run(t, "init", root)
		if status != 2 || stdout != "" || stderr != "valado: invalid invocation\n" {
			t.Fatalf("status=%d stdout=%q stderr=%q", status, stdout, stderr)
		}
		if strings.Contains(stdout, outside) || strings.Contains(stderr, outside) {
			t.Fatalf("init output exposed an outside path: stdout=%s stderr=%s", stdout, stderr)
		}
		data, err := os.ReadFile(outsideFile)
		if err != nil {
			t.Fatalf("ReadFile: %v", err)
		}
		if string(data) != "outside: true\n" {
			t.Fatalf("outside file was modified: %q", data)
		}
	})
}

func TestInitRejectsMissingParentAndOutsideRoot(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	for _, config := range []string{
		"missing/valado.yaml",
		filepath.Join(outside, "valado.yaml"),
		"../outside.yaml",
	} {
		status, stdout, stderr := run(t, "init", root, "--config", config)
		if status != 2 {
			t.Fatalf("%q status = %d, want 2; stderr=%s stdout=%s", config, status, stderr, stdout)
		}
		if stdout != "" || stderr != "valado: invalid invocation\n" {
			t.Fatalf("%q stdout=%q stderr=%q", config, stdout, stderr)
		}
	}
	if files := repositoryFiles(t, root); len(files) != 0 {
		t.Fatalf("failed init created files: %v", files)
	}
	if _, err := os.Stat(filepath.Join(outside, "valado.yaml")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("init wrote outside the root: %v", err)
	}
}

func TestInitInvalidInvocationIsSafeStatusTwo(t *testing.T) {
	root := t.TempDir()
	for _, args := range [][]string{
		{"init", root, root},
		{"init", ""},
		{"init", root, "--config", "."},
		{"init", root, "--unknown=/Users/example/secret"},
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
	if files := repositoryFiles(t, root); len(files) != 0 {
		t.Fatalf("invalid invocation created files: %v", files)
	}
}

func TestInitCanceledContextDoesNotCreateFile(t *testing.T) {
	root := t.TempDir()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	status := di.Run(ctx, []string{"init", root}, &stdout, &stderr, testVersion)
	if status != 2 {
		t.Fatalf("status = %d, want 2", status)
	}
	if stdout.String() != "" {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	if stderr.String() != "valado: command could not be completed\n" {
		t.Fatalf("stderr = %q, want safe execution error", stderr.String())
	}
	if files := repositoryFiles(t, root); len(files) != 0 {
		t.Fatalf("canceled init created files: %v", files)
	}
}

func TestInitOutputWriteFailureIsSafeStatusTwo(t *testing.T) {
	root := t.TempDir()
	var stderr bytes.Buffer
	status := di.Run(t.Context(), []string{"init", root}, failingWriter{}, &stderr, testVersion)
	if status != 2 {
		t.Fatalf("status = %d, want 2", status)
	}
	if stderr.String() != "valado: output could not be written\n" {
		t.Fatalf("stderr = %q, want safe output error", stderr.String())
	}
	if strings.Contains(stderr.String(), root) {
		t.Fatalf("stderr exposed the absolute root: %s", stderr.String())
	}
}

func containedRepository(t *testing.T, manifest string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/app\n\ngo 1.27.4\n")
	writeFile(t, filepath.Join(root, "internal", "app", "app.go"), `package app

import "fmt"

func Run() string { return fmt.Sprint("run") }
`)
	writeFile(t, filepath.Join(root, "valado.yaml"), manifest)
	return root
}

func writeFile(t *testing.T, name, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatalf("MkdirAll(%q): %v", filepath.Dir(name), err)
	}
	if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile(%q): %v", name, err)
	}
}

func TestConfigCheckPassJSONUsesCanonicalSafeResult(t *testing.T) {
	root := containedRepository(t, validManifest)
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.APIVersion != "valado.soulcodex.link/v1alpha1" ||
		result.Kind != "ConfigCheckResult" || result.Result != "pass" {
		t.Fatalf("result envelope = %+v", result)
	}
	if len(result.PolicyHash) != 64 {
		t.Fatalf("policyHash = %q, want a sha256", result.PolicyHash)
	}
	if result.Config == nil || result.Config.Path != "valado.yaml" {
		t.Fatalf("config = %+v, want valado.yaml", result.Config)
	}
	if result.Summary.Units != 1 || result.Summary.Edges != 1 ||
		result.Summary.Incomplete != 0 || result.Summary.InvalidPolicy != 0 ||
		result.Summary.Truncated {
		t.Fatalf("summary = %+v, want one unit and one edge", result.Summary)
	}
	if result.Findings == nil || len(result.Findings) != 0 {
		t.Fatalf("findings = %+v, want an empty array", result.Findings)
	}
	if !strings.Contains(stdout, `"findings":[]`) {
		t.Fatalf("pass JSON does not contain an empty findings array: %s", stdout)
	}
	report := decodeReport(t, stdout)
	if report.Contexts.Mode != "inferred" || len(report.Contexts.Inferred) != 0 ||
		len(report.Contexts.Observed) != 0 {
		t.Fatalf("report contexts = %+v, want empty inference", report.Contexts)
	}
	if len(report.Components) != 1 || report.Components[0].Name != "application" ||
		report.Components[0].Kind != "paths" || report.Components[0].SourceUnits != 1 ||
		report.Components[0].SelectedRule != "application-deps" {
		t.Fatalf("report components = %+v", report.Components)
	}
	if strings.Contains(stdout, root) {
		t.Fatalf("JSON exposed the absolute repository root: %s", stdout)
	}

	secondStatus, secondOutput, secondStderr := run(t, "config", "check", root, "--format", "json")
	if secondStatus != 0 || secondStderr != "" {
		t.Fatalf("second run status = %d, stderr = %q", secondStatus, secondStderr)
	}
	if secondOutput != stdout {
		t.Fatalf("JSON output is not deterministic:\n%s\n%s", stdout, secondOutput)
	}
}

func TestConfigCheckAcceptsZeroPositionalRoots(t *testing.T) {
	root := containedRepository(t, validManifest)
	t.Chdir(root)
	status, stdout, stderr := run(t, "config", "check", "--format", "json")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	result := decodeResult(t, stdout)
	if result.Result != "pass" || result.Config == nil || result.Config.Path != "valado.yaml" {
		t.Fatalf("result = %+v, want pass with valado.yaml", result)
	}
}

func TestConfigCheckInvalidManifestNeverEchoesSelectorText(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "policy", "bad.yaml"), absoluteSelectorManifest)
	for _, format := range []string{"json", "text"} {
		t.Run(format, func(t *testing.T) {
			status, stdout, stderr := run(t, "config", "check", root, "--config", "policy/bad.yaml", "--format", format)
			if status != 1 {
				t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
			}
			if stderr != "" {
				t.Fatalf("stderr = %q, want empty", stderr)
			}
			if strings.Contains(stdout, "/absolute/private/root") {
				t.Fatalf("%s output echoed the invalid selector: %s", format, stdout)
			}
			if strings.Contains(stdout, root) {
				t.Fatalf("%s output exposed the absolute repository root: %s", format, stdout)
			}
			if format == "json" {
				result := decodeResult(t, stdout)
				if result.Result != "invalid-policy" || result.Config == nil ||
					result.Config.Path != "policy/bad.yaml" || result.PolicyHash != "" {
					t.Fatalf("result = %+v, want invalid-policy without a policy hash", result)
				}
				if len(result.Findings) != 1 || result.Findings[0].Code != "invalid-selector" {
					t.Fatalf("findings = %+v, want one invalid-selector finding", result.Findings)
				}
				location := result.Findings[0].Location
				if location == nil || location.Path != "policy/bad.yaml" || location.Line < 1 {
					t.Fatalf("location = %+v, want safe logical provenance", location)
				}
			}
		})
	}
}

func TestConfigCheckMissingModuleIsIncompleteWithoutRawToolText(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "internal", "app", "app.go"), "package app\n")
	writeFile(t, filepath.Join(root, "valado.yaml"), validManifest)
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	if status != 1 {
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "incomplete" || result.Summary.Incomplete != 1 ||
		result.Summary.Units != 0 || result.Summary.Edges != 0 {
		t.Fatalf("result = %+v, want one incomplete diagnostic", result)
	}
	if len(result.Findings) != 1 || result.Findings[0].Code != "root-module-missing" {
		t.Fatalf("findings = %+v, want root-module-missing", result.Findings)
	}
	if strings.Contains(stdout, root) {
		t.Fatalf("JSON exposed the absolute repository root: %s", stdout)
	}
}

func TestConfigCheckNonGoNonemptyMissingModuleIsIncomplete(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "src", "main.ts"), "export const value = 1;\n")
	writeFile(t, filepath.Join(root, "valado.yaml"), validManifest)

	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	if status != 1 {
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "incomplete" || result.Summary.Incomplete != 1 ||
		result.Summary.Units != 0 || result.Summary.Edges != 0 {
		t.Fatalf("result = %+v, want one incomplete diagnostic", result)
	}
	if len(result.Findings) != 1 || result.Findings[0].Code != "root-module-missing" {
		t.Fatalf("findings = %+v, want root-module-missing", result.Findings)
	}
}

func TestConfigCheckUnreadableRepositoryContentFailsClosed(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "valado.yaml"), validManifest)
	hidden := filepath.Join(root, "hidden")
	if err := os.Mkdir(hidden, 0o755); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	if err := os.Chmod(hidden, 0o000); err != nil {
		t.Fatalf("Chmod: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(hidden, 0o755); err != nil {
			t.Errorf("Chmod cleanup: %v", err)
		}
	})
	if _, err := os.ReadDir(hidden); err == nil {
		t.Skip("file permissions do not prevent reads in this environment")
	}

	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	if status != 1 {
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "incomplete" || result.Summary.Incomplete != 1 ||
		result.Summary.Units != 0 || result.Summary.Edges != 0 {
		t.Fatalf("result = %+v, want a fail-closed incomplete result", result)
	}
	if len(result.Findings) != 1 || result.Findings[0].Code != "root-module-missing" {
		t.Fatalf("findings = %+v, want root-module-missing", result.Findings)
	}
}

func TestConfigCheckValidatesDeclaredCapabilityPackageAndFunctions(t *testing.T) {
	root := containedRepository(t, capabilityManifest)
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "pass" || result.Summary.Units != 1 || result.Summary.Edges != 1 ||
		result.Summary.InvalidPolicy != 0 || result.Summary.Incomplete != 0 ||
		result.PolicyHash == "" {
		t.Fatalf("result = %+v, want a validated capability pass", result)
	}
	if result.Findings == nil || len(result.Findings) != 0 {
		t.Fatalf("findings = %+v, want an empty array", result.Findings)
	}
	if strings.Contains(stdout, root) {
		t.Fatalf("JSON exposed the absolute repository root: %s", stdout)
	}
}

func TestConfigCheckMissingConfigUsesSafeTargetFailure(t *testing.T) {
	root := t.TempDir()
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	if status != 1 {
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "invalid-policy" || result.Summary.InvalidPolicy != 1 ||
		result.Config != nil || result.PolicyHash != "" {
		t.Fatalf("result = %+v, want invalid-policy without config provenance", result)
	}
	if len(result.Findings) != 1 || result.Findings[0].Code != "config-missing" {
		t.Fatalf("findings = %+v, want config-missing", result.Findings)
	}
	if strings.Contains(stdout, root) {
		t.Fatalf("JSON exposed the absolute repository root: %s", stdout)
	}
}

func TestConfigCheckTextIsRenderedFromTheSameResult(t *testing.T) {
	root := containedRepository(t, validManifest)
	status, stdout, stderr := run(t, "config", "check", root, "--format", "text")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	if !strings.HasPrefix(stdout, "config check: pass\n") ||
		!strings.Contains(stdout, "config: valado.yaml\n") ||
		!strings.Contains(stdout, "summary: units=1 edges=1") ||
		!strings.Contains(stdout, "report:\n") ||
		!strings.Contains(stdout, "unclassified-source-units: count=0 units=[]") ||
		!strings.Contains(stdout, "findings: none\n") {
		t.Fatalf("text output = %s", stdout)
	}
	if strings.Contains(stdout, root) {
		t.Fatalf("text exposed the absolute repository root: %s", stdout)
	}
}

func TestConfigCheckInvalidInvocationIsSafeStatusTwo(t *testing.T) {
	for _, args := range [][]string{
		{"config", "check", "--format", "/Users/example/secret"},
		{"config", "check", "/Users/example/one", "/Users/example/two"},
		{"config", "check", "--unknown=/Users/example/secret"},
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

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("writer unavailable")
}

func TestConfigCheckOutputWriteFailureIsSafeStatusTwo(t *testing.T) {
	root := containedRepository(t, validManifest)
	var stderr bytes.Buffer
	status := di.Run(
		t.Context(),
		[]string{"config", "check", root, "--format", "json"},
		failingWriter{},
		&stderr,
		testVersion,
	)
	if status != 2 {
		t.Fatalf("status = %d, want 2", status)
	}
	if stderr.String() != "valado: output could not be written\n" {
		t.Fatalf("stderr = %q, want safe output error", stderr.String())
	}
	if strings.Contains(stderr.String(), root) {
		t.Fatalf("stderr exposed the absolute repository root: %s", stderr.String())
	}
}

const checkPassManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/app/**"]
  domain:
    paths: ["internal/domain/**"]
rules:
  - id: app-deps
    from: app
    allow:
      components: [domain]
      kinds: [project, standard-library]
  - id: domain-pure
    from: domain
    allow:
      kinds: [standard-library]
limits: {max_findings: 10}
`

const checkViolationManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/app/**"]
  domain:
    paths: ["internal/domain/**"]
rules:
  - id: app-deps
    from: app
    allow:
      kinds: [standard-library]
  - id: domain-pure
    from: domain
    allow:
      kinds: [standard-library]
limits: {max_findings: 10}
`

const checkCapabilityManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/app/**"]
  cmd:
    paths: ["cmd/**"]
capabilities:
  run-entrypoint:
    target: app
    go:
      package: example.com/app/internal/app
      functions: [Run]
    reason: Invoke the contained entrypoint.
    owner: platform-team
    reference: ARCH-123
rules:
  - id: cmd-run
    from: cmd
    allow:
      capabilities: [run-entrypoint]
      kinds: [project]
  - id: app-internal
    from: app
    allow:
      kinds: [standard-library]
limits: {max_findings: 10}
`

const checkExternalManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/app/**"]
  criteria:
    imports:
      exact: example.com/criteria
rules:
  - id: app-external
    from: app
    allow:
      components: [criteria]
      kinds: [external]
limits: {max_findings: 10}
`

const undeclaredContextManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/{context}/app/**"]
rules:
  - id: app-deps
    from: app
    allow:
      kinds: [standard-library]
contexts: [accounts]
limits: {max_findings: 10}
`

const inferredContextManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/{context}/app/**"]
rules:
  - id: app-deps
    from: app
    allow:
      kinds: [standard-library]
limits: {max_findings: 10}
`

const dormantContextManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/{context}/app/**"]
rules:
  - id: app-deps
    from: app
    allow:
      kinds: [standard-library]
contexts: [accounts, identity]
limits: {max_findings: 10}
`

const unclassifiedCoverageManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  command:
    paths: ["cmd/**"]
rules:
  - id: command-deps
    from: command
    allow:
      kinds: [standard-library]
limits: {max_findings: 10}
`

const boundedInferenceContextManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/{context}/app/**"]
rules:
  - id: app-deps
    from: app
    allow:
      kinds: [standard-library]
limits: {max_findings: 1}
`

const boundedDeclaredContextManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/{context}/app/**"]
rules:
  - id: app-deps
    from: app
    allow:
      kinds: [standard-library]
contexts: [accounts]
limits: {max_findings: 1}
`

const checkExceptionManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/app/**"]
  domain:
    paths: ["internal/domain/**"]
rules:
  - id: app-deps
    from: app
    allow:
      kinds: [standard-library]
  - id: domain-pure
    from: domain
    allow:
      kinds: [standard-library]
exceptions:
  - id: legacy-domain
    source: app
    dependency: example.com/app/internal/domain
    reason: Remove the temporary dependency.
    owner: platform-team
    reference: ARCH-123
    expires_on: "2099-12-31"
limits: {max_findings: 10}
`

const rootCoverageManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["app/**"]
  leaf:
    paths: ["leaf/**"]
  root:
    paths: ["."]
rules:
  - id: app-deps
    from: app
    allow:
      components: [root]
      kinds: [project]
  - id: leaf-deps
    from: leaf
    allow:
      kinds: [project]
  - id: root-deps
    from: root
    allow:
      components: [leaf]
      kinds: [project]
limits: {max_findings: 10}
`

const rootUncoveredManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["app/**"]
  leaf:
    paths: ["leaf/**"]
rules:
  - id: app-deps
    from: app
    allow:
      kinds: [project]
  - id: leaf-deps
    from: leaf
    allow:
      kinds: [project]
limits: {max_findings: 10}
`

const rootDeniedManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["app/**"]
  leaf:
    paths: ["leaf/**"]
  root:
    paths: ["."]
rules:
  - id: app-deps
    from: app
    allow:
      kinds: [standard-library]
  - id: leaf-deps
    from: leaf
    allow:
      kinds: [project]
  - id: root-deps
    from: root
    allow:
      kinds: [standard-library]
limits: {max_findings: 10}
`

const rootOverlapManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  all:
    paths: ["**"]
  app:
    paths: ["app/**"]
  leaf:
    paths: ["leaf/**"]
  root:
    paths: ["."]
rules:
  - id: all-deps
    from: all
    priority: 0
    allow:
      kinds: [project]
  - id: app-deps
    from: app
    priority: 10
    allow:
      components: [root]
      kinds: [project]
  - id: leaf-deps
    from: leaf
    priority: 10
    allow:
      kinds: [project]
  - id: root-deps
    from: root
    priority: 10
    allow:
      components: [leaf]
      kinds: [project]
limits: {max_findings: 10}
`

const rootOverlapTieManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  all:
    paths: ["**"]
  root:
    paths: ["."]
rules:
  - id: all-deps
    from: all
    priority: 0
    allow:
      kinds: [project]
  - id: root-deps
    from: root
    priority: 0
    allow:
      kinds: [project]
limits: {max_findings: 10}
`

func rootCheckRepository(t *testing.T, manifest string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/app\n\ngo 1.27.4\n")
	writeFile(t, filepath.Join(root, "root.go"), `package rootpkg

import "example.com/app/leaf"

func Value() string { return leaf.Value() }
`)
	writeFile(t, filepath.Join(root, "leaf", "leaf.go"), `package leaf

func Value() string { return "leaf" }
`)
	writeFile(t, filepath.Join(root, "app", "app.go"), `package app

import "example.com/app"

func Value() string { return rootpkg.Value() }
`)
	writeFile(t, filepath.Join(root, "valado.yaml"), manifest)
	return root
}

func externalCheckRepository(t *testing.T, manifest string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), `module example.com/app

go 1.27.4

require example.com/criteria v0.0.0

replace example.com/criteria => ./vendor/criteria
`)
	writeFile(t, filepath.Join(root, "internal", "app", "app.go"), `package app

import (
	"example.com/criteria"
	"example.com/criteria/sql"
)

func Run() string { return criteria.Value() + sql.Value() }
`)
	writeFile(t, filepath.Join(root, "vendor", "criteria", "go.mod"),
		"module example.com/criteria\n\ngo 1.27.4\n")
	writeFile(t, filepath.Join(root, "vendor", "criteria", "criteria.go"),
		"package criteria\n\nfunc Value() string { return \"criteria\" }\n")
	writeFile(t, filepath.Join(root, "vendor", "criteria", "sql", "sql.go"),
		"package sql\n\nfunc Value() string { return \"sql\" }\n")
	writeFile(t, filepath.Join(root, "valado.yaml"), manifest)
	return root
}

func checkRepository(t *testing.T, manifest string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/app\n\ngo 1.27.4\n")
	writeFile(t, filepath.Join(root, "internal", "app", "app.go"), `package app

import (
	"fmt"

	"example.com/app/internal/domain"
)

func Run() string { return fmt.Sprint(domain.Value()) }
`)
	writeFile(t, filepath.Join(root, "internal", "domain", "domain.go"), `package domain

func Value() string { return "domain" }
`)
	writeFile(t, filepath.Join(root, "valado.yaml"), manifest)
	return root
}

func contextRepository(t *testing.T, manifest, context string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/app\n\ngo 1.27.4\n")
	writeFile(t, filepath.Join(root, "internal", context, "app", "app.go"), `package app

func Value() string { return "context" }
`)
	writeFile(t, filepath.Join(root, "valado.yaml"), manifest)
	return root
}

func multiContextRepository(t *testing.T, manifest string, contexts ...string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/app\n\ngo 1.27.4\n")
	for _, context := range contexts {
		writeFile(t, filepath.Join(root, "internal", context, "app", "app.go"), `package app

func Value() string { return "context" }
`)
	}
	writeFile(t, filepath.Join(root, "valado.yaml"), manifest)
	return root
}

func capabilityCheckRepository(t *testing.T, manifest string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/app\n\ngo 1.27.4\n")
	writeFile(t, filepath.Join(root, "internal", "app", "app.go"), `package app

func Run() string { return "run" }

func Other() string { return "other" }
`)
	writeFile(t, filepath.Join(root, "cmd", "main.go"), `package main

import "example.com/app/internal/app"

func main() { _ = app.Run() }
`)
	writeFile(t, filepath.Join(root, "valado.yaml"), manifest)
	return root
}

func TestCheckPassJSONUsesCanonicalCheckResult(t *testing.T) {
	root := checkRepository(t, checkPassManifest)
	status, stdout, stderr := run(t, "check", root, "--format", "json")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.APIVersion != "valado.soulcodex.link/v1alpha1" ||
		result.Kind != "CheckResult" || result.Result != "pass" {
		t.Fatalf("result envelope = %+v", result)
	}
	if len(result.PolicyHash) != 64 {
		t.Fatalf("policyHash = %q", result.PolicyHash)
	}
	if result.Config == nil || result.Config.Path != "valado.yaml" {
		t.Fatalf("config = %+v", result.Config)
	}
	if result.Summary.Units != 2 || result.Summary.Edges != 2 ||
		result.Summary.Violations != 0 || result.Summary.Incomplete != 0 ||
		result.Summary.InvalidPolicy != 0 || result.Summary.Truncated {
		t.Fatalf("summary = %+v", result.Summary)
	}
	if result.Findings == nil || len(result.Findings) != 0 {
		t.Fatalf("findings = %+v, want empty array", result.Findings)
	}
	if !strings.Contains(stdout, `"findings":[]`) {
		t.Fatalf("pass JSON lacks an empty findings array: %s", stdout)
	}
	if strings.Contains(stdout, root) {
		t.Fatalf("JSON exposed the absolute root: %s", stdout)
	}

	secondStatus, secondOutput, secondStderr := run(t, "check", root, "--format", "json")
	if secondStatus != 0 || secondStderr != "" {
		t.Fatalf("second run status = %d, stderr = %q", secondStatus, secondStderr)
	}
	if secondOutput != stdout {
		t.Fatalf("check JSON is not deterministic:\n%s\n%s", stdout, secondOutput)
	}
}

func TestCheckViolationJSONCarriesStructuredID(t *testing.T) {
	root := checkRepository(t, checkViolationManifest)
	status, stdout, stderr := run(t, "check", root, "--format", "json")
	if status != 1 {
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "violation" || result.Summary.Violations != 1 ||
		result.Summary.Units != 2 || result.Summary.Edges != 2 {
		t.Fatalf("result = %+v", result)
	}
	if result.PolicyHash == "" || result.Config == nil {
		t.Fatalf("compiled result missing hash or config: %+v", result)
	}
	if len(result.Findings) != 1 {
		t.Fatalf("findings = %+v", result.Findings)
	}
	finding := result.Findings[0]
	if !strings.HasPrefix(finding.ID, "f1_") || finding.State != "violation" ||
		finding.Code != "dependency-not-allowed" {
		t.Fatalf("finding = %+v", finding)
	}
	if finding.Source == nil || finding.Source.Unit != "internal/app" ||
		finding.Source.Component != "app" ||
		finding.Dependency == nil ||
		finding.Dependency.ID != "example.com/app/internal/domain" ||
		finding.Dependency.Kind != "project" ||
		finding.Rule != "app-deps" {
		t.Fatalf("finding subject = %+v", finding)
	}
	if finding.Location == nil || finding.Location.Path != "internal/app/app.go" ||
		finding.Location.Line < 1 {
		t.Fatalf("finding location = %+v", finding.Location)
	}
	if strings.Contains(stdout, root) || strings.Contains(stdout, "accepted") {
		t.Fatalf("JSON exposed unsafe evidence: %s", stdout)
	}
}

func TestCheckTextRendersTheSameResult(t *testing.T) {
	root := checkRepository(t, checkViolationManifest)
	status, stdout, stderr := run(t, "check", root, "--format", "text")
	if status != 1 {
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	if !strings.HasPrefix(stdout, "check: violation\n") ||
		!strings.Contains(stdout, "summary: units=2 edges=2 violations=1") ||
		!strings.Contains(stdout, "- violation dependency-not-allowed: the dependency is not allowed\n") ||
		!strings.Contains(stdout, "  source: internal/app (app)\n") ||
		!strings.Contains(stdout, "  dependency: example.com/app/internal/domain (project)\n") ||
		!strings.Contains(stdout, "  rule: app-deps\n") {
		t.Fatalf("text output = %s", stdout)
	}
	if strings.Contains(stdout, root) || strings.Contains(stdout, "accepted") {
		t.Fatalf("text exposed unsafe evidence: %s", stdout)
	}
}

func TestCheckExactExternalImportDoesNotApproveSibling(t *testing.T) {
	root := externalCheckRepository(t, checkExternalManifest)
	status, stdout, stderr := run(t, "check", root, "--format", "json")
	if status != 1 {
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "violation" || result.Summary.Units != 1 ||
		result.Summary.Edges != 2 || result.Summary.Violations != 1 {
		t.Fatalf("result = %+v", result)
	}
	if len(result.Findings) != 1 {
		t.Fatalf("findings = %+v", result.Findings)
	}
	finding := result.Findings[0]
	if finding.Code != "dependency-not-allowed" || finding.Dependency == nil ||
		finding.Dependency.ID != "example.com/criteria/sql" ||
		finding.Dependency.Kind != "external" {
		t.Fatalf("finding = %+v", finding)
	}
}

func TestCheckActiveExceptionOverridesExactDenial(t *testing.T) {
	root := checkRepository(t, checkExceptionManifest)
	status, stdout, stderr := run(t, "check", root, "--format", "json")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "pass" || result.Summary.Violations != 0 ||
		result.Summary.Units != 2 || result.Summary.Edges != 2 {
		t.Fatalf("result = %+v", result)
	}
	if len(result.Findings) != 0 {
		t.Fatalf("findings = %+v", result.Findings)
	}
}

func TestCheckCapabilityAllowsExactFunctionUse(t *testing.T) {
	root := capabilityCheckRepository(t, checkCapabilityManifest)
	status, stdout, stderr := run(t, "check", root, "--format", "json")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "pass" || result.Summary.Units != 2 || result.Summary.Edges != 1 ||
		result.Summary.Violations != 0 || result.Summary.InvalidPolicy != 0 {
		t.Fatalf("result = %+v", result)
	}
	if len(result.Findings) != 0 {
		t.Fatalf("findings = %+v", result.Findings)
	}
}

func TestCheckCapabilityRejectsUndeclaredFunction(t *testing.T) {
	root := capabilityCheckRepository(t, checkCapabilityManifest)
	writeFile(t, filepath.Join(root, "cmd", "main.go"), `package main

import "example.com/app/internal/app"

func main() { _ = app.Other() }
`)
	status, stdout, stderr := run(t, "check", root, "--format", "json")
	if status != 1 {
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "violation" || result.Summary.Violations != 1 ||
		result.Summary.Units != 2 || result.Summary.Edges != 1 {
		t.Fatalf("result = %+v", result)
	}
	if len(result.Findings) != 1 || result.Findings[0].Code != "dependency-not-allowed" {
		t.Fatalf("findings = %+v, want dependency-not-allowed", result.Findings)
	}
	if !strings.HasPrefix(result.Findings[0].ID, "f1_") {
		t.Fatalf("capability finding has no ID: %+v", result.Findings[0])
	}
}

func TestCheckUndeclaredContextViolationJSON(t *testing.T) {
	root := contextRepository(t, undeclaredContextManifest, "other")
	status, stdout, stderr := run(t, "check", root, "--format", "json")
	if status != 1 {
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "violation" || result.Summary.Violations != 1 ||
		result.Summary.Units != 1 || result.Summary.Edges != 0 {
		t.Fatalf("result = %+v", result)
	}
	if len(result.Findings) != 1 {
		t.Fatalf("findings = %+v", result.Findings)
	}
	finding := result.Findings[0]
	if finding.Code != "undeclared-context" || finding.Context != "other" ||
		finding.Source != nil || finding.Dependency != nil || finding.ID == "" {
		t.Fatalf("finding = %+v", finding)
	}
	if strings.Contains(stdout, root) || strings.Contains(stdout, "accepted") {
		t.Fatalf("JSON exposed unsafe evidence: %s", stdout)
	}
}

func TestConfigCheckInferenceContextPasses(t *testing.T) {
	root := contextRepository(t, inferredContextManifest, "accounts")
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "pass" || result.Summary.InvalidPolicy != 0 || result.Summary.Incomplete != 0 {
		t.Fatalf("result = %+v, want pass", result)
	}
	report := decodeReport(t, stdout)
	if report.Contexts.Mode != "inferred" ||
		len(report.Contexts.Inferred) != 1 || report.Contexts.Inferred[0] != "accounts" ||
		len(report.Contexts.Observed) != 1 || report.Contexts.Observed[0] != "accounts" ||
		len(report.Contexts.Declared) != 0 || len(report.Contexts.Dormant) != 0 ||
		len(report.Contexts.Undeclared) != 0 {
		t.Fatalf("report contexts = %+v", report.Contexts)
	}
}

func TestConfigCheckDormantContextPasses(t *testing.T) {
	root := contextRepository(t, dormantContextManifest, "accounts")
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	report := decodeReport(t, stdout)
	if report.Contexts.Mode != "declared" ||
		len(report.Contexts.Dormant) != 1 || report.Contexts.Dormant[0] != "identity" ||
		len(report.Contexts.Undeclared) != 0 {
		t.Fatalf("report contexts = %+v", report.Contexts)
	}
}

func TestConfigCheckCoverageGapExitsOne(t *testing.T) {
	root := containedRepository(t, unclassifiedCoverageManifest)
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	if status != 1 {
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "invalid-policy" || result.Summary.InvalidPolicy != 1 {
		t.Fatalf("result = %+v, want invalid-policy coverage gap", result)
	}
	if len(result.Findings) != 1 || result.Findings[0].Code != "unclassified-first-party-unit" {
		t.Fatalf("findings = %+v", result.Findings)
	}
	report := decodeReport(t, stdout)
	if report.Coverage.UnclassifiedSourceUnits.Count != 1 ||
		len(report.Coverage.UnclassifiedSourceUnits.Units) != 1 ||
		report.Coverage.UnclassifiedSourceUnits.Units[0] != "internal/app" {
		t.Fatalf("coverage = %+v", report.Coverage.UnclassifiedSourceUnits)
	}
}

func TestConfigCheckBoundsInferenceContextReport(t *testing.T) {
	root := multiContextRepository(t, boundedInferenceContextManifest, "alpha", "beta", "gamma")
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "pass" || !result.Summary.Truncated {
		t.Fatalf("result = %+v, want pass with truncation", result)
	}
	report := decodeReport(t, stdout)
	contexts := report.Contexts
	if contexts.Mode != "inferred" || contexts.InferredCount != 3 ||
		len(contexts.Inferred) != 1 || contexts.Inferred[0] != "alpha" ||
		contexts.ObservedCount != 3 || len(contexts.Observed) != 1 ||
		contexts.Observed[0] != "alpha" {
		t.Fatalf("context report = %+v", contexts)
	}
	for _, value := range []string{"beta", "gamma"} {
		if strings.Contains(stdout, value) {
			t.Fatalf("bounded context report exposed %q: %s", value, stdout)
		}
	}
}

func TestConfigCheckBoundsDeclaredContextOutput(t *testing.T) {
	root := multiContextRepository(t, boundedDeclaredContextManifest, "alpha", "beta", "gamma")
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	if status != 1 {
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "invalid-policy" || result.Summary.InvalidPolicy != 3 ||
		!result.Summary.Truncated {
		t.Fatalf("result = %+v, want exact three invalid-policy contexts with truncation", result)
	}
	if len(result.Findings) != 1 || result.Findings[0].Code != "undeclared-context" {
		t.Fatalf("findings = %+v, want one retained undeclared-context", result.Findings)
	}
	report := decodeReport(t, stdout)
	contexts := report.Contexts
	if contexts.Mode != "declared" || contexts.DeclaredCount != 1 ||
		contexts.ObservedCount != 3 || contexts.DormantCount != 1 ||
		contexts.UndeclaredCount != 3 ||
		len(contexts.Undeclared) != 1 || contexts.Undeclared[0] != "alpha" {
		t.Fatalf("context report = %+v", contexts)
	}
}

func TestCheckInvalidInvocationIsSafeStatusTwo(t *testing.T) {
	root := checkRepository(t, checkPassManifest)
	for _, args := range [][]string{
		{"check", root, "--format", "/Users/example/secret"},
		{"check", root, "/Users/example/other", "--format", "json"},
		{"check", root, "--unknown=/Users/example/secret"},
	} {
		status, stdout, stderr := run(t, args...)
		if status != 2 {
			t.Fatalf("%v status = %d, want 2; stdout=%s stderr=%s", args, status, stdout, stderr)
		}
		if stdout != "" {
			t.Fatalf("%v stdout = %q, want empty", args, stdout)
		}
		if stderr != "valado: invalid invocation\n" {
			t.Fatalf("%v stderr = %q", args, stderr)
		}
		if strings.Contains(stderr, "/Users/example") {
			t.Fatalf("%v stderr echoed user input: %q", args, stderr)
		}
	}
}

const equivalentManifest = `# Comments and map order do not change semantics.
limits:
  max_findings: 10
components:
  application:
    paths: ["internal/**"]
rules:
  - allow:
      kinds: [standard-library, project, external]
    from: application
    id: application-deps
    kind: standard
apiVersion: "valado.soulcodex.link/v1alpha1"
`

type policyDiffResult struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	Result     string `json:"result"`
	Equivalent *bool  `json:"equivalent"`
	Base       *struct {
		PolicyHash string `json:"policyHash"`
	} `json:"base"`
	Candidate *struct {
		PolicyHash string `json:"policyHash"`
	} `json:"candidate"`
	Summary struct {
		Changes   int  `json:"changes"`
		Truncated bool `json:"truncated"`
	} `json:"summary"`
	Changes []struct {
		Action   string `json:"action"`
		Entity   string `json:"entity"`
		Identity string `json:"identity"`
	} `json:"changes"`
	Findings []struct {
		Side    string `json:"side"`
		State   string `json:"state"`
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"findings"`
}

func decodePolicyDiff(t *testing.T, output string) policyDiffResult {
	t.Helper()
	var result policyDiffResult
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("decode policy diff JSON: %v\n%s", err, output)
	}
	return result
}

func TestPolicyDiffEquivalentJSONIsACompletedPass(t *testing.T) {
	base := containedRepository(t, validManifest)
	candidate := containedRepository(t, equivalentManifest)
	status, stdout, stderr := run(t, "policy", "diff", base, candidate, "--format", "json")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodePolicyDiff(t, stdout)
	if result.APIVersion != "valado.soulcodex.link/v1alpha1" ||
		result.Kind != "PolicyDiffResult" || result.Result != "pass" {
		t.Fatalf("result envelope = %+v", result)
	}
	if result.Equivalent == nil || !*result.Equivalent {
		t.Fatalf("equivalent = %v, want true", result.Equivalent)
	}
	if result.Base == nil || len(result.Base.PolicyHash) != 64 ||
		result.Candidate == nil || len(result.Candidate.PolicyHash) != 64 {
		t.Fatalf("policy hashes = %+v / %+v", result.Base, result.Candidate)
	}
	if result.Base.PolicyHash != result.Candidate.PolicyHash {
		t.Fatalf("equivalent policies have different hashes: %s != %s",
			result.Base.PolicyHash, result.Candidate.PolicyHash)
	}
	if result.Summary.Changes != 0 || result.Summary.Truncated {
		t.Fatalf("summary = %+v, want no changes", result.Summary)
	}
	if result.Changes == nil || len(result.Changes) != 0 {
		t.Fatalf("changes = %+v, want an empty array", result.Changes)
	}
	if result.Findings == nil || len(result.Findings) != 0 {
		t.Fatalf("findings = %+v, want an empty array", result.Findings)
	}
	if !strings.Contains(stdout, `"changes":[]`) || !strings.Contains(stdout, `"findings":[]`) {
		t.Fatalf("JSON lacks empty arrays: %s", stdout)
	}
	if strings.Contains(stdout, base) || strings.Contains(stdout, candidate) {
		t.Fatalf("JSON exposed an absolute repository root: %s", stdout)
	}
}

func TestPolicyDiffNonEquivalentExitsZeroAndReportsChanges(t *testing.T) {
	base := containedRepository(t, validManifest)
	candidate := containedRepository(t, strings.Replace(validManifest, "max_findings: 10", "max_findings: 11", 1))
	status, stdout, stderr := run(t, "policy", "diff", base, candidate, "--format", "json")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodePolicyDiff(t, stdout)
	if result.Result != "pass" || result.Equivalent == nil || *result.Equivalent {
		t.Fatalf("result = %+v, want completed non-equivalence", result)
	}
	if result.Base.PolicyHash == result.Candidate.PolicyHash {
		t.Fatal("different policies produced the same hash")
	}
	if result.Summary.Changes != 1 || result.Summary.Truncated {
		t.Fatalf("summary = %+v, want one exact change", result.Summary)
	}
	if len(result.Changes) != 1 || result.Changes[0].Action != "changed" ||
		result.Changes[0].Entity != "limits" || result.Changes[0].Identity != "limits" {
		t.Fatalf("changes = %+v, want one changed limits entity", result.Changes)
	}
	for _, forbidden := range []string{"sourceUnit", "targetUnit", "accepted", "tightening", "broadening"} {
		if strings.Contains(stdout, forbidden) {
			t.Fatalf("JSON contains forbidden field %q: %s", forbidden, stdout)
		}
	}
	if strings.Contains(stdout, base) || strings.Contains(stdout, candidate) {
		t.Fatalf("JSON exposed an absolute repository root: %s", stdout)
	}
}

func TestPolicyDiffInvalidAndIncompleteSidesExitOne(t *testing.T) {
	valid := containedRepository(t, validManifest)
	invalid := containedRepository(t, absoluteSelectorManifest)
	incomplete := t.TempDir()
	writeFile(t, filepath.Join(incomplete, "README.md"), "# Service\n")
	writeFile(t, filepath.Join(incomplete, "valado.yaml"), validManifest)

	tests := []struct {
		name      string
		base      string
		candidate string
		result    string
		side      string
	}{
		{name: "invalid candidate", base: valid, candidate: invalid, result: "invalid-policy", side: "candidate"},
		{name: "incomplete candidate", base: valid, candidate: incomplete, result: "incomplete", side: "candidate"},
		{name: "invalid precedence", base: invalid, candidate: incomplete, result: "invalid-policy", side: "base"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			status, stdout, stderr := run(t, "policy", "diff", test.base, test.candidate, "--format", "json")
			if status != 1 {
				t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
			}
			if stderr != "" {
				t.Fatalf("stderr = %q, want empty", stderr)
			}
			result := decodePolicyDiff(t, stdout)
			if result.Result != test.result || result.Kind != "PolicyDiffResult" {
				t.Fatalf("result = %+v, want %s", result, test.result)
			}
			if result.Equivalent != nil {
				t.Fatalf("non-pass result claimed equivalence: %v", *result.Equivalent)
			}
			if result.Summary.Changes != 0 || result.Summary.Truncated || len(result.Changes) != 0 {
				t.Fatalf("non-pass result fabricated comparison data: %+v %+v", result.Summary, result.Changes)
			}
			if len(result.Findings) == 0 || result.Findings[0].Side != test.side {
				t.Fatalf("findings = %+v, want side %s", result.Findings, test.side)
			}
			if strings.Contains(stdout, test.base) || strings.Contains(stdout, test.candidate) {
				t.Fatalf("JSON exposed an absolute repository root: %s", stdout)
			}
			if strings.Contains(stdout, "/absolute/private/root") {
				t.Fatalf("JSON echoed raw policy text: %s", stdout)
			}
		})
	}
}

func TestPolicyDiffInvalidInvocationIsSafeStatusTwo(t *testing.T) {
	root := t.TempDir()
	for _, args := range [][]string{
		{"policy", "diff"},
		{"policy", "diff", root},
		{"policy", "diff", root, root, root},
		{"policy", "diff", "", root},
		{"policy", "diff", root, root, "--format", "yaml"},
		{"policy", "diff", root, root, "--unknown=/Users/example/secret"},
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

func TestPolicyDiffUsesDistinctContainedConfigOverrides(t *testing.T) {
	base := containedRepository(t, absoluteSelectorManifest)
	candidate := containedRepository(t, absoluteSelectorManifest)
	writeFile(t, filepath.Join(base, "policies", "base.yaml"), validManifest)
	writeFile(t, filepath.Join(candidate, "policies", "candidate.yaml"),
		strings.Replace(validManifest, "max_findings: 10", "max_findings: 11", 1))
	status, stdout, stderr := run(
		t,
		"policy", "diff", base, candidate,
		"--base-config", "policies/base.yaml",
		"--candidate-config", "policies/candidate.yaml",
		"--format", "json",
	)
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	result := decodePolicyDiff(t, stdout)
	if result.Result != "pass" || result.Equivalent == nil || *result.Equivalent {
		t.Fatalf("result = %+v, want completed non-equivalence", result)
	}
	if len(result.Changes) != 1 || result.Changes[0].Entity != "limits" {
		t.Fatalf("changes = %+v, want the override-derived limits change", result.Changes)
	}
}

func TestPolicyDiffRejectsEscapingAndSymlinkConfigs(t *testing.T) {
	base := containedRepository(t, validManifest)
	candidate := containedRepository(t, validManifest)
	outside := t.TempDir()
	outsideConfig := filepath.Join(outside, "outside.yaml")
	writeFile(t, outsideConfig, validManifest)
	relative, err := filepath.Rel(base, outsideConfig)
	if err != nil {
		t.Fatalf("Rel: %v", err)
	}
	symlink := filepath.Join(base, "linked.yaml")
	if err := os.Symlink(outsideConfig, symlink); err != nil {
		t.Fatalf("Symlink: %v", err)
	}

	for _, config := range []string{relative, "linked.yaml"} {
		status, stdout, stderr := run(
			t,
			"policy", "diff", base, candidate,
			"--base-config", config,
			"--format", "json",
		)
		if status != 1 {
			t.Fatalf("%s status = %d, want 1; stderr=%s stdout=%s", config, status, stderr, stdout)
		}
		if stderr != "" {
			t.Fatalf("%s stderr = %q, want empty", config, stderr)
		}
		result := decodePolicyDiff(t, stdout)
		if result.Result != "incomplete" {
			t.Fatalf("%s result = %+v, want incomplete", config, result)
		}
		if len(result.Findings) == 0 || result.Findings[0].Code != "config-outside-root" {
			t.Fatalf("%s findings = %+v, want config-outside-root", config, result.Findings)
		}
		if strings.Contains(stdout, outside) || strings.Contains(stdout, base) {
			t.Fatalf("%s JSON exposed an absolute path: %s", config, stdout)
		}
	}
}

func TestPolicyDiffDoesNotInvokeGitForExplicitRoots(t *testing.T) {
	base := containedRepository(t, validManifest)
	candidate := containedRepository(t, validManifest)
	bin := t.TempDir()
	marker := filepath.Join(t.TempDir(), "git-invoked")
	script := filepath.Join(bin, "git")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf invoked > \"$VALADO_GIT_MARKER\"\nexit 1\n"), 0o700); err != nil {
		t.Fatalf("write fake git: %v", err)
	}
	t.Setenv("VALADO_GIT_MARKER", marker)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	status, stdout, stderr := run(t, "policy", "diff", base, candidate, "--format", "json")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("explicit-root policy diff invoked Git: marker err=%v", err)
	}
}

func TestPolicyDiffTextRendersTypedSemantics(t *testing.T) {
	base := containedRepository(t, validManifest)
	candidate := containedRepository(t, strings.Replace(validManifest, "max_findings: 10", "max_findings: 11", 1))
	status, stdout, stderr := run(t, "policy", "diff", base, candidate)
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	if !strings.HasPrefix(stdout, "policy diff: pass\n") ||
		!strings.Contains(stdout, "equivalent: false\n") ||
		!strings.Contains(stdout, "summary: changes=1 truncated=false\n") ||
		!strings.Contains(stdout, "- changed limits limits\n") ||
		!strings.Contains(stdout, "findings: none\n") {
		t.Fatalf("text output = %s", stdout)
	}
	if strings.Contains(stdout, base) || strings.Contains(stdout, candidate) {
		t.Fatalf("text exposed an absolute repository root: %s", stdout)
	}
}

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

func TestExplainPreservesBlockingInvalidAndIncompleteEvidence(t *testing.T) {
	valid := "f1_" + strings.Repeat("0", 64)

	t.Run("invalid policy", func(t *testing.T) {
		root := containedRepository(t, absoluteSelectorManifest)
		status, stdout, stderr := run(t, "explain", valid, root, "--format", "json")
		if status != 1 {
			t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
		}
		result := decodeResult(t, stdout)
		if result.Result != "invalid-policy" || result.Explanation != nil {
			t.Fatalf("result = %+v, want invalid-policy without explanation", result)
		}
		if len(result.Findings) != 1 || result.Findings[0].Code != "invalid-selector" {
			t.Fatalf("findings = %+v, want blocking invalid-selector", result.Findings)
		}
		if strings.Contains(stdout, "/absolute/private/root") || strings.Contains(stdout, root) {
			t.Fatalf("JSON exposed unsafe policy evidence: %s", stdout)
		}
	})

	t.Run("incomplete analysis", func(t *testing.T) {
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "README.md"), "# Service\n")
		writeFile(t, filepath.Join(root, "valado.yaml"), validManifest)
		status, stdout, stderr := run(t, "explain", valid, root, "--format", "json")
		if status != 1 {
			t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
		}
		result := decodeResult(t, stdout)
		if result.Result != "incomplete" || result.Explanation != nil {
			t.Fatalf("result = %+v, want incomplete without explanation", result)
		}
		if len(result.Findings) == 0 {
			t.Fatal("incomplete run emitted no blocking evidence")
		}
		for _, finding := range result.Findings {
			if finding.Code == "finding-not-observed" {
				t.Fatal("blocked run was misreported as a missing finding")
			}
		}
	})
}

func TestExplainLineMoveRetainsIDAndSemanticChangeDoesNot(t *testing.T) {
	root := checkRepository(t, checkViolationManifest)
	_, checkOutput, _ := run(t, "check", root, "--format", "json")
	original := decodeResult(t, checkOutput)
	if len(original.Findings) != 1 {
		t.Fatalf("findings = %+v", original.Findings)
	}
	targetID := original.Findings[0].ID
	originalLine := original.Findings[0].Location.Line

	source := filepath.Join(root, "internal", "app", "app.go")
	data, err := os.ReadFile(source)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	writeFile(t, source, "\n\n"+string(data))

	_, movedOutput, _ := run(t, "check", root, "--format", "json")
	moved := decodeResult(t, movedOutput)
	if len(moved.Findings) != 1 || moved.Findings[0].ID != targetID {
		t.Fatalf("line move changed the finding ID: %+v", moved.Findings)
	}
	if moved.Findings[0].Location.Line != originalLine+2 {
		t.Fatalf("line = %d, want %d", moved.Findings[0].Location.Line, originalLine+2)
	}
	status, stdout, stderr := run(t, "explain", targetID, root, "--format", "json")
	if status != 1 || stderr != "" {
		t.Fatalf("explain after line move status = %d, stderr = %q, stdout = %s", status, stderr, stdout)
	}
	if result := decodeResult(t, stdout); result.Result != "violation" ||
		result.Findings[0].ID != targetID || result.Explanation == nil {
		t.Fatalf("result after line move = %+v", result)
	}

	writeFile(t, filepath.Join(root, "valado.yaml"),
		strings.Replace(checkViolationManifest, "id: app-deps", "id: app-deps-v2", 1))
	_, changedOutput, _ := run(t, "check", root, "--format", "json")
	changed := decodeResult(t, changedOutput)
	if len(changed.Findings) != 1 || changed.Findings[0].ID == targetID {
		t.Fatalf("semantic policy change did not change the finding ID: %+v", changed.Findings)
	}
	status, stdout, stderr = run(t, "explain", targetID, root, "--format", "json")
	if status != 1 || stderr != "" {
		t.Fatalf("stale explain status = %d, stderr = %q, stdout = %s", status, stderr, stdout)
	}
	stale := decodeResult(t, stdout)
	if stale.Result != "incomplete" || stale.Explanation != nil ||
		len(stale.Findings) != 1 || stale.Findings[0].Code != "finding-not-observed" {
		t.Fatalf("stale result = %+v, want finding-not-observed", stale)
	}

	writeFile(t, filepath.Join(root, "internal", "app", "app.go"),
		"package app\n\nfunc Run() string { return \"app\" }\n")
	_, removedOutput, _ := run(t, "check", root, "--format", "json")
	if removed := decodeResult(t, removedOutput); removed.Result != "pass" {
		t.Fatalf("removed source did not pass: %+v", removed)
	}
	status, stdout, stderr = run(t, "explain", targetID, root, "--format", "json")
	if status != 1 || stderr != "" {
		t.Fatalf("removed explain status = %d, stderr = %q, stdout = %s", status, stderr, stdout)
	}
	if removed := decodeResult(t, stdout); removed.Result != "incomplete" ||
		len(removed.Findings) != 1 || removed.Findings[0].Code != "finding-not-observed" {
		t.Fatalf("removed result = %+v, want finding-not-observed", removed)
	}
}

func requireGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is unavailable")
	}
}

func initGitRepository(t *testing.T, dir string) {
	t.Helper()
	command := exec.CommandContext(t.Context(), "git", "init", "--quiet", dir)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("git init %q: %v\n%s", dir, err, output)
	}
}

func TestExplainResolvesRootAndConfigOverridesLikeCheck(t *testing.T) {
	requireGit(t)
	root := checkRepository(t, checkViolationManifest)
	initGitRepository(t, root)
	writeFile(t, filepath.Join(root, "policies", "custom.yaml"), checkViolationManifest)

	_, checkOutput, _ := run(t, "check", root, "--config", "policies/custom.yaml", "--format", "json")
	targetID := explainFindingID(t, checkOutput)
	status, stdout, stderr := run(
		t, "explain", targetID, root, "--config", "policies/custom.yaml", "--format", "json",
	)
	if status != 1 || stderr != "" {
		t.Fatalf("explicit root status = %d, stderr = %q, stdout = %s", status, stderr, stdout)
	}
	result := decodeResult(t, stdout)
	if result.Config == nil || result.Config.Path != "policies/custom.yaml" {
		t.Fatalf("explicit config = %+v", result.Config)
	}

	t.Chdir(filepath.Join(root, "internal"))
	status, stdout, stderr = run(
		t, "explain", targetID, "--config", "../policies/custom.yaml", "--format", "json",
	)
	if status != 1 || stderr != "" {
		t.Fatalf("discovered root status = %d, stderr = %q, stdout = %s", status, stderr, stdout)
	}
	result = decodeResult(t, stdout)
	if result.Config == nil || result.Config.Path != "policies/custom.yaml" {
		t.Fatalf("discovered config = %+v", result.Config)
	}
	if result.Explanation == nil {
		t.Fatal("non-root config discovery lost the explanation")
	}

	outside := t.TempDir()
	outsideConfig := filepath.Join(outside, "outside.yaml")
	writeFile(t, outsideConfig, checkViolationManifest)
	relative, err := filepath.Rel(root, outsideConfig)
	if err != nil {
		t.Fatalf("Rel: %v", err)
	}
	status, stdout, stderr = run(
		t, "explain", targetID, root, "--config", relative, "--format", "json",
	)
	if status != 1 || stderr != "" {
		t.Fatalf("escaping config status = %d, stderr = %q, stdout = %s", status, stderr, stdout)
	}
	escaped := decodeResult(t, stdout)
	if escaped.Result != "incomplete" || escaped.Explanation != nil {
		t.Fatalf("escaping config result = %+v, want incomplete without explanation", escaped)
	}
	if len(escaped.Findings) == 0 || escaped.Findings[0].Code != "config-outside-root" {
		t.Fatalf("escaping findings = %+v", escaped.Findings)
	}
	if strings.Contains(stdout, outside) || strings.Contains(stdout, root) {
		t.Fatalf("JSON exposed an absolute path: %s", stdout)
	}
}

func TestExplainCapabilityEvidenceOmitsFreeText(t *testing.T) {
	manifest := strings.Replace(checkCapabilityManifest,
		"reason: Invoke the contained entrypoint.", "reason: Private /Users/example/secret note.", 1)
	manifest = strings.Replace(manifest, "owner: platform-team", "owner: platform-/Users/example/secret", 1)
	root := capabilityCheckRepository(t, manifest)
	writeFile(t, filepath.Join(root, "cmd", "main.go"), `package main

import "example.com/app/internal/app"

func main() { _ = app.Other() }
`)
	_, checkOutput, _ := run(t, "check", root, "--format", "json")
	targetID := explainFindingID(t, checkOutput)
	status, stdout, stderr := run(t, "explain", targetID, root, "--format", "json")
	if status != 1 || stderr != "" {
		t.Fatalf("status = %d, stderr = %q, stdout = %s", status, stderr, stdout)
	}
	result := decodeResult(t, stdout)
	if result.Explanation == nil || result.Explanation.Decision == nil ||
		result.Explanation.Decision.Capability == nil {
		t.Fatalf("capability evidence = %+v", result.Explanation)
	}
	capability := result.Explanation.Decision.Capability
	if capability.Name != "run-entrypoint" ||
		capability.Package != "example.com/app/internal/app" ||
		len(capability.Functions) != 1 || capability.Functions[0] != "Run" {
		t.Fatalf("capability = %+v", capability)
	}
	for _, forbidden := range []string{"/Users/example/secret", "Private", "platform-"} {
		if strings.Contains(stdout, forbidden) {
			t.Fatalf("capability explanation exposed free text %q: %s", forbidden, stdout)
		}
	}
}

func TestConfigCheckRepresentsRootUnitAndTarget(t *testing.T) {
	root := rootCheckRepository(t, rootCoverageManifest)
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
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
		report.Coverage.TiedSourceUnits.Count != 0 {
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
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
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

func TestConfigCheckRootOverlapPriorityAndTie(t *testing.T) {
	t.Run("priority and additive target", func(t *testing.T) {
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

	t.Run("tie is invalid", func(t *testing.T) {
		root := rootCheckRepository(t, rootOverlapTieManifest)
		status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
		if status != 1 || stderr != "" {
			t.Fatalf("status = %d, stderr = %q, stdout = %s", status, stderr, stdout)
		}
		result := decodeResult(t, stdout)
		if result.Result != "invalid-policy" || len(result.Findings) != 1 ||
			result.Findings[0].Code != "priority-tie" {
			t.Fatalf("result = %+v, want one priority tie", result)
		}
		report := decodeReport(t, stdout)
		if report.Coverage.TiedSourceUnits.Count != 1 ||
			len(report.Coverage.TiedSourceUnits.Units) != 1 ||
			report.Coverage.TiedSourceUnits.Units[0] != "." {
			t.Fatalf("tied units = %+v, want root", report.Coverage.TiedSourceUnits)
		}
	})
}

func TestPolicyDiffValidatesRootSelector(t *testing.T) {
	base := rootCheckRepository(t, rootCoverageManifest)
	candidate := rootCheckRepository(t, strings.Replace(rootCoverageManifest,
		"max_findings: 10", "max_findings: 11", 1))
	status, stdout, stderr := run(t, "policy", "diff", base, candidate, "--format", "json")
	if status != 0 || stderr != "" {
		t.Fatalf("status = %d, stderr = %q, stdout = %s", status, stderr, stdout)
	}
	result := decodePolicyDiff(t, stdout)
	if result.Result != "pass" || result.Equivalent == nil || *result.Equivalent {
		t.Fatalf("result = %+v, want completed non-equivalence", result)
	}
	if len(result.Changes) != 1 || result.Changes[0].Entity != "limits" {
		t.Fatalf("changes = %+v, want one limits change", result.Changes)
	}

	uncovered := rootCheckRepository(t, rootUncoveredManifest)
	status, stdout, stderr = run(t, "policy", "diff", base, uncovered, "--format", "json")
	if status != 1 || stderr != "" {
		t.Fatalf("uncovered status = %d, stderr = %q, stdout = %s", status, stderr, stdout)
	}
	result = decodePolicyDiff(t, stdout)
	if result.Result != "invalid-policy" || result.Equivalent != nil ||
		len(result.Findings) == 0 || result.Findings[0].Side != "candidate" {
		t.Fatalf("uncovered result = %+v", result)
	}
	if strings.Contains(stdout, base) || strings.Contains(stdout, uncovered) {
		t.Fatalf("JSON exposed an absolute root: %s", stdout)
	}
}
