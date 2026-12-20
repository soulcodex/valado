//go:build integration

package typescript_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestTypeScriptHookEnrollmentAndReplay(t *testing.T) {
	family := prepareDevFamily(t)
	environment := productEnvironment(t, family.xdg)

	root, base := guardHooksRepository(t, "import { allowed } from \"./allowed.js\";\n\nexport const value = allowed;\n", guardRosterPolicy)
	status, stdout, stderr := runProduct(t, environment, "hooks", "setup", root,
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
		contextValue["buildId"] != family.buildID ||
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
	status, hooked, stderr := runProductIn(t, root, environment,
		"hooks", "check", "--receipt-sha256", digest, "--format", "json")
	if status != 0 || stderr != "" {
		t.Fatalf("hooks check status=%d stderr=%q stdout=%s", status, stderr, hooked)
	}
	status, direct, stderr := runProduct(t, environment,
		"guard", root, "--base", base, "--staged",
		"--adapter", "typescript", "--project", "tsconfig.json", "--format", "json")
	if status != 0 || stderr != "" {
		t.Fatalf("direct guard status=%d stderr=%q stdout=%s", status, stderr, direct)
	}
	if hooked != direct {
		t.Fatalf("hook and direct guard disagree:\nhook=%s\ndirect=%s", hooked, direct)
	}

	status, _, _ = runProductIn(t, root, environment,
		"hooks", "check", "--receipt-sha256", digest, "--adapter", "typescript")
	if status != 2 {
		t.Fatalf("hooks check override status = %d, want invalid invocation", status)
	}

	changed := changedReceipt(t, receiptBytes, contextValue)
	if err := os.WriteFile(receiptPath, changed, 0o600); err != nil {
		t.Fatalf("write changed receipt: %v", err)
	}
	changedDigest := sha256Hex(changed)
	writeLauncher(t, filepath.Join(root, ".git", "hooks", "pre-commit"), *preparedCore, changedDigest)
	status, blocked, stderr := runProductIn(t, root, environment,
		"hooks", "check", "--receipt-sha256", changedDigest, "--format", "json")
	if status != 1 || stderr != "" {
		t.Fatalf("changed receipt status=%d stderr=%q stdout=%s", status, stderr, blocked)
	}
	if !strings.Contains(blocked, `"result":"incomplete"`) ||
		!strings.Contains(blocked, `"verified":false`) {
		t.Fatalf("changed receipt result = %s", blocked)
	}
}

func TestTypeScriptPreviousProfileReceiptRefusesWithoutMutation(t *testing.T) {
	family := prepareDevFamily(t)
	environment := productEnvironment(t, family.xdg)
	root, base := guardHooksRepository(t, "export const value = 1;\n", guardRosterPolicy)
	status, stdout, stderr := runProduct(t, environment, "hooks", "setup", root,
		"--base", base, "--adapter", "typescript", "--project", "tsconfig.json", "--yes")
	if status != 0 || stderr != "" {
		t.Fatalf("hooks setup status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	receiptPath := filepath.Join(root, ".git", "hooks", "valado-pre-commit.json")
	launcherPath := filepath.Join(root, ".git", "hooks", "pre-commit")
	original, err := os.ReadFile(receiptPath)
	if err != nil {
		t.Fatalf("read receipt: %v", err)
	}
	document := map[string]any{}
	if err := json.Unmarshal(original, &document); err != nil {
		t.Fatalf("decode receipt: %v", err)
	}
	contextValue, ok := document["context"].(map[string]any)
	if !ok || contextValue["profile"] != "oxc-static" {
		t.Fatalf("receipt context = %+v", document["context"])
	}
	contextValue["profile"] = "oxc-static-v2"
	previous, err := json.Marshal(document)
	if err != nil {
		t.Fatalf("encode previous profile receipt: %v", err)
	}
	previous = append(previous, '\n')
	executable, ok := document["executable"].(string)
	if !ok || executable == "" {
		t.Fatalf("receipt executable = %+v", document["executable"])
	}
	digest := sha256Hex(previous)
	writeLauncher(t, launcherPath, executable, digest)
	if err := os.WriteFile(receiptPath, previous, 0o600); err != nil {
		t.Fatalf("write previous profile receipt: %v", err)
	}
	launcherBefore, err := os.ReadFile(launcherPath)
	if err != nil {
		t.Fatalf("read launcher: %v", err)
	}

	status, stdout, stderr = runProductIn(t, root, environment,
		"hooks", "check", "--receipt-sha256", digest, "--format", "json")
	if status != 1 || stdout != "" || !strings.Contains(stderr, "managed hook installation is invalid") {
		t.Fatalf("previous profile check status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	status, stdout, stderr = runProductIn(t, root, environment, "hooks", "remove", "--yes")
	if status != 1 || stdout != "" || !strings.Contains(stderr, "changed or ambiguous") {
		t.Fatalf("previous profile remove status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	afterReceipt, err := os.ReadFile(receiptPath)
	if err != nil || !bytes.Equal(afterReceipt, previous) {
		t.Fatalf("previous profile receipt changed: err=%v", err)
	}
	afterLauncher, err := os.ReadFile(launcherPath)
	if err != nil || !bytes.Equal(afterLauncher, launcherBefore) {
		t.Fatalf("previous profile launcher changed: err=%v", err)
	}
}

func TestTypeScriptHooksRequirePreparedFamily(t *testing.T) {
	root, base := guardHooksRepository(t, "export const value = 1;\n", guardRosterPolicy)
	status, stdout, stderr := runProduct(t, unavailableEnvironment(t),
		"hooks", "setup", root, "--base", base,
		"--adapter", "typescript", "--project", "tsconfig.json", "--yes")
	if status != 1 || stdout != "" || !strings.Contains(stderr, "no changes were made") {
		t.Fatalf("unprepared TS hooks status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	if _, err := os.Stat(filepath.Join(root, ".git", "hooks", "valado-pre-commit.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unprepared TS hooks wrote a receipt: %v", err)
	}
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
