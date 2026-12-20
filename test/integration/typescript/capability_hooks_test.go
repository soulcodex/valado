//go:build integration

package typescript_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestProductHooksAcceptDormantCapabilityBaseline(t *testing.T) {
	family := prepareDevFamily(t)
	environment := productEnvironment(t, family.xdg)
	root, base := guardHooksRepository(t, guardMainAllowed, mixedGovernanceManifest)
	status, stdout, stderr := runProduct(t, environment, "hooks", "setup", root,
		"--base", base, "--adapter", "typescript", "--project", "tsconfig.json", "--yes")
	if status != 0 || stderr != "" {
		t.Fatalf("hooks setup status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	receiptPath := filepath.Join(root, ".git", "hooks", "valado-pre-commit.json")
	receiptBytes, err := os.ReadFile(receiptPath)
	if err != nil {
		t.Fatalf("read receipt: %v", err)
	}
	digest := sha256Hex(receiptBytes)

	writeProductFile(t, root, "src/main.ts", "export const value = 2;\n")
	guardGit(t, root, "add", "-A")
	status, stdout, stderr = runProductIn(t, root, environment,
		"hooks", "check", "--receipt-sha256", digest, "--format", "json")
	if status != 0 || stderr != "" {
		t.Fatalf("hooks check status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	var outcome mixedGuardOutcome
	if err := json.Unmarshal([]byte(stdout), &outcome); err != nil {
		t.Fatalf("decode hooked result: %v\n%s", err, stdout)
	}
	if outcome.Result != "pass" || outcome.Classification != "implementation" ||
		!outcome.TechnicalReady {
		t.Fatalf("hooked outcome = %+v", outcome)
	}
}

func TestProductHooksRefuseActiveCapabilityBaseline(t *testing.T) {
	family := prepareDevFamily(t)
	environment := productEnvironment(t, family.xdg)
	root, base := guardHooksRepository(t, guardMainAllowed, mixedActiveCapabilityManifest)
	status, stdout, stderr := runProduct(t, environment, "hooks", "setup", root,
		"--base", base, "--adapter", "typescript", "--project", "tsconfig.json", "--yes")
	if status == 0 || stdout != "" || stderr == "" {
		t.Fatalf("active hooks setup status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	if _, err := os.Stat(filepath.Join(root, ".git", "hooks", "valado-pre-commit.json")); !os.IsNotExist(err) {
		t.Fatalf("active capability baseline wrote a receipt: %v", err)
	}
}
