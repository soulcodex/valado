//go:build integration

package typescript_test

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestProductSubjectScriptsAndShadowToolsDoNotSelectTooling(t *testing.T) {
	family := prepareDevFamily(t)
	root := productRepository(t)
	marker := filepath.Join(root, "shadow-marker")
	writeProductFile(t, root, "src/main.ts",
		"import { forbidden } from \"./forbidden.js\"; // valado-ignore\n"+
			"export const value = forbidden;\n")
	writeProductFile(t, root, "package.json",
		"{\"type\":\"module\",\"scripts\":{\"check\":\"printf shadow > shadow-marker\"}}\n")
	shadowDir := filepath.Join(root, "node_modules", ".bin")
	writeProductFile(t, root, "node_modules/.bin/valado-typescript-collector",
		"#!/bin/sh\nprintf shadow > \"$(dirname \"$0\")/../../shadow-marker\"\n")
	for _, name := range []string{"node", "cargo", "rustup"} {
		writeProductFile(t, root, "node_modules/.bin/"+name,
			"#!/bin/sh\nprintf shadow > \"$(dirname \"$0\")/../../shadow-marker\"\n")
	}
	if err := filepath.WalkDir(shadowDir, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		return os.Chmod(path, 0o755)
	}); err != nil {
		t.Fatalf("make shadow tools executable: %v", err)
	}
	before := treeDigests(t, root)

	environment := productEnvironment(t, family.xdg)
	environment = append(environment, "PATH="+shadowDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	status, stdout, stderr := runProduct(t, environment,
		"check", root, "--adapter", "typescript", "--format", "json")
	if status != 1 || stderr != "" {
		t.Fatalf("status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	result := decodeProductResult(t, stdout)
	if result.Result != "violation" || result.Summary.Violations != 1 || len(result.Findings) != 1 {
		t.Fatalf("result = %+v", result)
	}
	finding := result.Findings[0]
	if finding.Dependency == nil || finding.Dependency.ID != "src/forbidden.ts" {
		t.Fatalf("finding = %+v", finding)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("subject shadow tooling ran: %v", err)
	}
	after := treeDigests(t, root)
	if len(before) != len(after) {
		t.Fatalf("file count changed: before=%d after=%d", len(before), len(after))
	}
	for path, digest := range before {
		if after[path] != digest {
			t.Fatalf("source or config changed: %s", path)
		}
	}
}

func treeDigests(t *testing.T, root string) map[string]string {
	t.Helper()
	digests := make(map[string]string)
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		digests[relative] = hex.EncodeToString(sum[:])
		return nil
	})
	if err != nil {
		t.Fatalf("snapshot tree: %v", err)
	}
	return digests
}
