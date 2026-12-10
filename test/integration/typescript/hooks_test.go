//go:build valado_dev

package typescript_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestInstalledTypeScriptHookEnrollmentAndReplay(t *testing.T) {
	checkout := productCheckout(t)
	prepareCollector(t, checkout)
	core := buildNormalCore(t, checkout)
	xdg, family := prepareInstalledFamily(t, checkout)
	environment := installedEnvironment(xdg)

	root, base := guardHooksRepository(t, "import { allowed } from \"./allowed.js\";\n\nexport const value = allowed;\n", guardRosterPolicy)
	status, stdout, stderr := runInstalled(t, core, root, environment, "hooks", "setup", root,
		"--base", base, "--adapter", "typescript", "--project", "tsconfig.json", "--yes")
	if status != 0 || stderr != "" {
		t.Fatalf("hooks setup status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	receiptPath := filepath.Join(root, ".git", "hooks", "valado-pre-commit.json")
	receipt := readReceipt(t, receiptPath)
	if receipt["schema"] != "valado-local-hooks/v2" {
		t.Fatalf("receipt schema = %v", receipt["schema"])
	}
	contextValue, ok := receipt["context"].(map[string]any)
	if !ok || contextValue["adapter"] != "typescript/v1" ||
		contextValue["buildId"] != "valado-typescript-collector/0.1.0" ||
		contextValue["lockSha256"] != family.lockSHA256 ||
		contextValue["executableSha256"] != family.executableSHA256 ||
		contextValue["target"] != runtime.GOOS+"/"+runtime.GOARCH {
		t.Fatalf("receipt context = %+v", receipt["context"])
	}
	projects, ok := contextValue["projects"].([]any)
	if !ok || len(projects) != 1 || projects[0] != "tsconfig.json" {
		t.Fatalf("receipt projects = %+v", contextValue["projects"])
	}
	receiptBytes, err := os.ReadFile(receiptPath)
	if err != nil {
		t.Fatalf("read receipt: %v", err)
	}
	executable, ok := receipt["executable"].(string)
	if !ok || executable == "" {
		t.Fatalf("receipt executable = %+v", receipt["executable"])
	}
	digest := sha256Hex(receiptBytes)

	writeProductFile(t, root, "src/main.ts", "export const value = 2;\n")
	guardGit(t, root, "add", "-A")
	status, hooked, stderr := runInstalled(t, core, root, environment,
		"hooks", "check", "--receipt-sha256", digest, "--format", "json")
	if status != 0 || stderr != "" {
		t.Fatalf("hooks check status=%d stderr=%q stdout=%s", status, stderr, hooked)
	}
	status, direct, stderr := runInstalled(t, core, root, environment,
		"guard", root, "--base", base, "--staged",
		"--adapter", "typescript", "--project", "tsconfig.json", "--format", "json")
	if status != 0 || stderr != "" {
		t.Fatalf("direct guard status=%d stderr=%q stdout=%s", status, stderr, direct)
	}
	if hooked != direct {
		t.Fatalf("hook and direct guard disagree:\nhook=%s\ndirect=%s", hooked, direct)
	}

	status, _, _ = runInstalled(t, core, root, environment,
		"hooks", "check", "--receipt-sha256", digest, "--adapter", "typescript")
	if status != 2 {
		t.Fatalf("hooks check override status = %d, want invalid invocation", status)
	}

	changed := changedReceipt(t, receiptBytes, contextValue)
	if err := os.WriteFile(receiptPath, changed, 0o600); err != nil {
		t.Fatalf("write changed receipt: %v", err)
	}
	changedDigest := sha256Hex(changed)
	writeLauncher(t, filepath.Join(root, ".git", "hooks", "pre-commit"), executable, changedDigest)
	status, blocked, stderr := runInstalled(t, core, root, environment,
		"hooks", "check", "--receipt-sha256", changedDigest, "--format", "json")
	if status != 1 || stderr != "" {
		t.Fatalf("changed receipt status=%d stderr=%q stdout=%s", status, stderr, blocked)
	}
	if !strings.Contains(blocked, `"result":"incomplete"`) ||
		!strings.Contains(blocked, `"verified":false`) {
		t.Fatalf("changed receipt result = %s", blocked)
	}
}

func TestDevelopmentTypeScriptHooksAreUnsupported(t *testing.T) {
	checkout := productCheckout(t)
	root, base := guardHooksRepository(t, "export const value = 1;\n", guardRosterPolicy)
	status, stdout, stderr := runProduct(t, guardProductEnvironment(checkout),
		"hooks", "setup", root, "--base", base,
		"--adapter", "typescript", "--project", "tsconfig.json", "--yes")
	if status != 1 || stdout != "" || !strings.Contains(stderr, "no changes were made") {
		t.Fatalf("development TS hooks status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	if _, err := os.Stat(filepath.Join(root, ".git", "hooks", "valado-pre-commit.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("development TS hooks wrote a receipt: %v", err)
	}
}

type installedFamily struct {
	lockSHA256       string
	executableSHA256 string
}

func buildNormalCore(t *testing.T, checkout string) string {
	t.Helper()
	core := filepath.Join(t.TempDir(), "valado")
	command := exec.CommandContext(t.Context(), "go", "build", "-buildvcs=false",
		"-mod=readonly", "-ldflags", "-X main.version=0.1.0", "-o", core, "./cmd/valado")
	command.Dir = checkout
	command.Env = goEnvironment()
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("build normal core: %v\n%s", err, output)
	}
	return core
}

func prepareInstalledFamily(t *testing.T, checkout string) (string, installedFamily) {
	t.Helper()
	native, err := os.ReadFile(filepath.Join(checkout, "tools", "typescript-collector",
		"target", "release", "valado-typescript-collector"))
	if err != nil {
		t.Fatalf("read prepared collector: %v", err)
	}
	lock, err := os.ReadFile(filepath.Join(checkout, "tools", "typescript-collector", "Cargo.lock"))
	if err != nil {
		t.Fatalf("read collector lock: %v", err)
	}
	executableSHA := sha256Hex(native)
	lockSHA := sha256Hex(lock)
	xdg := filepath.Join(t.TempDir(), "xdg")
	family := filepath.Join(xdg, "valado", "tools", "typescript", "oxc-static-v1")
	if err := os.MkdirAll(filepath.Join(family, "bin"), 0o755); err != nil {
		t.Fatalf("create installed family: %v", err)
	}
	if err := os.WriteFile(filepath.Join(family, "bin", "valado-typescript-collector"), native, 0o755); err != nil {
		t.Fatalf("write installed collector: %v", err)
	}
	profile := fmt.Sprintf(
		`{"schema":"valado-typescript-profile/v1","protocol":"valado-typescript-facts/v1",`+
			`"profile":"oxc-static-v1","coreVersion":"v0.1.0",`+
			`"buildID":"valado-typescript-collector/0.1.0",`+
			`"lockSHA256":"%s","target":{"os":"%s","arch":"%s"},`+
			`"executableSHA256":"%s"}`+"\n",
		lockSHA, runtime.GOOS, runtime.GOARCH, executableSHA,
	)
	if err := os.WriteFile(filepath.Join(family, "profile.json"), []byte(profile), 0o600); err != nil {
		t.Fatalf("write installed profile: %v", err)
	}
	return xdg, installedFamily{lockSHA256: lockSHA, executableSHA256: executableSHA}
}

func installedEnvironment(xdg string) []string {
	environment := []string{"XDG_DATA_HOME=" + xdg}
	for _, name := range []string{"PATH", "HOME", "USER", "TMPDIR"} {
		if value := os.Getenv(name); value != "" {
			environment = append(environment, name+"="+value)
		}
	}
	return environment
}

func runInstalled(t *testing.T, core, cwd string, environment []string, args ...string) (int, string, string) {
	t.Helper()
	command := exec.CommandContext(t.Context(), core, args...)
	command.Dir = cwd
	command.Env = environment
	var stdout, stderr strings.Builder
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	status := 0
	if err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			t.Fatalf("run installed core: %v", err)
		}
		status = exit.ExitCode()
	}
	return status, stdout.String(), stderr.String()
}

func readReceipt(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read receipt: %v", err)
	}
	receipt := map[string]any{}
	if err := json.Unmarshal(data, &receipt); err != nil {
		t.Fatalf("decode receipt: %v", err)
	}
	return receipt
}

func changedReceipt(t *testing.T, original []byte, contextValue map[string]any) []byte {
	t.Helper()
	document := map[string]any{}
	if err := json.Unmarshal(original, &document); err != nil {
		t.Fatalf("decode receipt: %v", err)
	}
	changedContext := map[string]any{}
	for key, value := range contextValue {
		changedContext[key] = value
	}
	changedContext["buildId"] = "valado-typescript-collector/9.9.9"
	document["context"] = changedContext
	encoded, err := json.Marshal(document)
	if err != nil {
		t.Fatalf("encode changed receipt: %v", err)
	}
	return append(encoded, '\n')
}

func writeLauncher(t *testing.T, path, core, digest string) {
	t.Helper()
	launcher := fmt.Sprintf("#!/bin/sh\n# valado-managed-hook/v1\nexec %s hooks check --receipt-sha256 %s\n",
		shellQuote(core), shellQuote(digest))
	if err := os.WriteFile(path, []byte(launcher), 0o755); err != nil {
		t.Fatalf("write launcher: %v", err)
	}
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
