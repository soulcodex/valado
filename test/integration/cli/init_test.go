package cli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/soulcodex/valado/cmd/di"
)

const initModeline = "# yaml-language-server: $schema=https://raw.githubusercontent.com/soulcodex/valado/v0.2.2/schemas/valado.schema.json" // x-release-please-version

type initCheckResult struct {
	Result string `json:"result"`
	Config *struct {
		Path string `json:"path"`
	} `json:"config"`
	Summary struct {
		Units         int  `json:"units"`
		Edges         int  `json:"edges"`
		Incomplete    int  `json:"incomplete"`
		InvalidPolicy int  `json:"invalidPolicy"`
		Truncated     bool `json:"truncated"`
	} `json:"summary"`
	Findings []json.RawMessage `json:"findings"`
}

func decodeInitCheckResult(t *testing.T, output string) initCheckResult {
	t.Helper()
	var result initCheckResult
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("decode JSON result: %v\n%s", err, output)
	}
	return result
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

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("writer unavailable")
}

func TestInitCreatesEmptyRepositoryStarterAndConfigCheckPasses(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatalf("Mkdir(.git): %v", err)
	}
	writeFile(t, filepath.Join(root, ".git", "HEAD"), "ref: refs/heads/main\n")

	status, stdout, stderr := run(t, "init", root)
	if status != 0 {
		t.Fatalf("status = %d, want 0, stderr=%s stdout=%s", status, stderr, stdout)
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
		t.Fatalf("init output exposed the absolute root, stdout=%s stderr=%s", stdout, stderr)
	}

	checkStatus, checkOutput, checkStderr := run(t, "config", "check", root, "--format", "json")
	if checkStatus != 0 {
		t.Fatalf("config check status = %d, want 0, stderr=%s stdout=%s", checkStatus, checkStderr, checkOutput)
	}
	if checkStderr != "" {
		t.Fatalf("config check stderr = %q, want empty", checkStderr)
	}
	result := decodeInitCheckResult(t, checkOutput)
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
		t.Fatalf("status = %d, want 0, stderr=%s stdout=%s", status, stderr, stdout)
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
		t.Fatalf("config check status = %d, want 0, stderr=%s stdout=%s", checkStatus, checkStderr, checkOutput)
	}
	result := decodeInitCheckResult(t, checkOutput)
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
		t.Fatalf("status = %d, want 0, stderr=%s stdout=%s", status, stderr, stdout)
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
		t.Fatalf("config check status = %d, want 0, stderr=%s stdout=%s", checkStatus, checkStderr, checkOutput)
	}
	result := decodeInitCheckResult(t, checkOutput)
	if result.Result != "pass" || result.Config == nil || result.Config.Path != "service/valado.yaml" {
		t.Fatalf("config check result = %+v, want pass with contained provenance", result)
	}
}

func TestInitCanceledContextDoesNotCreateFile(t *testing.T) {
	root := t.TempDir()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	status := di.Run(ctx, []string{"init", root}, bytes.NewReader(nil), &stdout, &stderr, testVersion)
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
	status := di.Run(t.Context(), []string{"init", root}, bytes.NewReader(nil), failingWriter{}, &stderr, testVersion)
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
