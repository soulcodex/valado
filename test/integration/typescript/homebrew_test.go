//go:build integration

package typescript_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const homebrewGoPolicy = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  a: {paths: ["internal/a/**"]}
  b: {paths: ["internal/b/**"]}
rules:
  - id: a-deps
    from: a
    allow: {components: [b], kinds: [project]}
  - id: b-leaf
    from: b
    allow: {kinds: [project]}
limits: {max_findings: 10}
`

func prepareHomebrewCore(t *testing.T) (string, string) {
	t.Helper()
	prefix := t.TempDir()
	core := filepath.Join(prefix, "Cellar", "valado", "dev", "bin", "valado")
	copyExecutable(t, *preparedCore, core)
	family := filepath.Join(prefix, "opt", "valado-typescript", "libexec")
	writeHomebrewFamily(t, family)
	return core, family
}

func copyExecutable(t *testing.T, source, destination string) {
	t.Helper()
	data := readPrepared(t, source)
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		t.Fatalf("create executable directory: %v", err)
	}
	if err := os.WriteFile(destination, data, 0o755); err != nil {
		t.Fatalf("write copied executable: %v", err)
	}
}

func writeHomebrewFamily(t *testing.T, family string) {
	t.Helper()
	collector := readPrepared(t, *preparedCollector)
	lock := readPrepared(t, *preparedLock)
	executable := filepath.Join(family, "bin", "valado-typescript-collector")
	if err := os.MkdirAll(filepath.Dir(executable), 0o755); err != nil {
		t.Fatalf("create homebrew family: %v", err)
	}
	if err := os.WriteFile(executable, collector, 0o755); err != nil {
		t.Fatalf("write homebrew collector: %v", err)
	}
	profile := fmt.Sprintf(
		`{"schema":"valado-typescript-profile/v1","protocol":"valado-typescript-facts/v1",`+
			`"profile":"oxc-static-v1","coreVersion":"dev","buildID":%q,`+
			`"lockSHA256":%q,"target":{"os":%q,"arch":%q},"executableSHA256":%q}`+"\n",
		collectorBuildID(t), sha256Hex(lock), runtime.GOOS, runtime.GOARCH, sha256Hex(collector),
	)
	if err := os.WriteFile(filepath.Join(family, "profile.json"), []byte(profile), 0o600); err != nil {
		t.Fatalf("write homebrew profile: %v", err)
	}
}

func homebrewEnvironment(t *testing.T, xdg string) []string {
	t.Helper()
	environment := productEnvironment(t, xdg)
	return append(environment, "GOTOOLCHAIN=local", "GOPROXY=off", "GOSUMDB=off")
}

func runHomebrewProduct(
	t *testing.T,
	executable, dir string,
	environment []string,
	args ...string,
) (int, string, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()
	command := exec.CommandContext(ctx, executable, args...)
	command.Dir = dir
	command.Env = environment
	var stdout, stderr strings.Builder
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	if ctx.Err() != nil {
		t.Fatalf("homebrew product invocation timed out: %v", ctx.Err())
	}
	status := 0
	if err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			t.Fatalf("run homebrew product: %v", err)
		}
		status = exit.ExitCode()
	}
	return status, stdout.String(), stderr.String()
}

func TestHomebrewPrivateCompanionSelectsCollector(t *testing.T) {
	core, _ := prepareHomebrewCore(t)
	environment := homebrewEnvironment(t, t.TempDir())
	root := productRepository(t)
	status, stdout, stderr := runHomebrewProduct(t, core, t.TempDir(), environment,
		"check", root, "--adapter", "typescript", "--format", "json")
	if status != 0 || stderr != "" {
		t.Fatalf("homebrew selection status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	result := decodeProductResult(t, stdout)
	if result.Result != "pass" || result.Summary.Units != 3 || result.Summary.Edges != 1 ||
		result.Summary.Violations != 0 || len(result.Findings) != 0 {
		t.Fatalf("homebrew selection result = %+v", result)
	}
}

func TestHomebrewBrokenCompanionDoesNotFallBackToXDG(t *testing.T) {
	root := productRepository(t)
	xdgFamily := prepareDevFamily(t)
	status, stdout, stderr := runProduct(t, productEnvironment(t, xdgFamily.xdg),
		"check", root, "--adapter", "typescript", "--format", "json")
	if status != 0 || stderr != "" || decodeProductResult(t, stdout).Result != "pass" {
		t.Fatalf("XDG family status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}

	cases := map[string]func(t *testing.T, family string){
		"missing": func(t *testing.T, family string) {
			t.Helper()
			if err := os.Remove(filepath.Join(family, "profile.json")); err != nil {
				t.Fatalf("remove profile: %v", err)
			}
		},
		"mismatched": func(t *testing.T, family string) {
			t.Helper()
			path := filepath.Join(family, "profile.json")
			data := readPrepared(t, path)
			profile := map[string]any{}
			if err := json.Unmarshal(data, &profile); err != nil {
				t.Fatalf("decode profile: %v", err)
			}
			profile["coreVersion"] = "v9.9.9"
			updated, err := json.Marshal(profile)
			if err != nil {
				t.Fatalf("encode profile: %v", err)
			}
			if err := os.WriteFile(path, updated, 0o600); err != nil {
				t.Fatalf("rewrite profile: %v", err)
			}
		},
		"tampered": func(t *testing.T, family string) {
			t.Helper()
			path := filepath.Join(family, "bin", "valado-typescript-collector")
			data := readPrepared(t, path)
			if err := os.WriteFile(path, append(data, 0), 0o755); err != nil {
				t.Fatalf("tamper collector: %v", err)
			}
		},
	}

	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			core, family := prepareHomebrewCore(t)
			mutate(t, family)
			environment := homebrewEnvironment(t, xdgFamily.xdg)
			status, stdout, stderr := runHomebrewProduct(t, core, t.TempDir(), environment,
				"check", root, "--adapter", "typescript", "--format", "json")
			if status != 1 || stderr != "" {
				t.Fatalf("broken %s status=%d stderr=%q stdout=%s", name, status, stderr, stdout)
			}
			result := decodeProductResult(t, stdout)
			if result.Result != "incomplete" {
				t.Fatalf("broken %s result = %+v", name, result)
			}
			if strings.Contains(stdout, family) || strings.Contains(stdout, xdgFamily.xdg) {
				t.Fatalf("broken %s output exposed a family path: %s", name, stdout)
			}
		})
	}
}

func TestHomebrewCoreGoCheckWithoutCompanion(t *testing.T) {
	prefix := t.TempDir()
	core := filepath.Join(prefix, "Cellar", "valado", "dev", "bin", "valado")
	copyExecutable(t, *preparedCore, core)
	environment := homebrewEnvironment(t, t.TempDir())
	root := t.TempDir()
	writeProductFile(t, root, "go.mod", "module example.com/homebrew\n\ngo 1.27.4\n")
	writeProductFile(t, root, "valado.yaml", homebrewGoPolicy)
	writeProductFile(t, root, "internal/a/a.go", `package a

import "example.com/homebrew/internal/b"

func Use() string { return b.Value() }
`)
	writeProductFile(t, root, "internal/b/b.go", `package b

func Value() string { return "b" }
`)

	status, stdout, stderr := runHomebrewProduct(t, core, t.TempDir(), environment,
		"check", root, "--format", "json")
	if status != 0 || stderr != "" {
		t.Fatalf("core-only Go status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	result := decodeProductResult(t, stdout)
	if result.Result != "pass" || result.Summary.Units != 2 || result.Summary.Edges != 1 ||
		result.Summary.Violations != 0 || len(result.Findings) != 0 {
		t.Fatalf("core-only Go result = %+v", result)
	}
}
