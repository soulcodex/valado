//go:build integration

package typescript_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/soulcodex/valado/internal/pkg/buildversion"
)

var (
	preparedCore      = flag.String("valado-core", "", "absolute path to the prepared ordinary valado core")
	preparedCollector = flag.String("valado-collector", "", "absolute path to the prepared TypeScript collector")
	preparedLock      = flag.String("valado-lock", "", "absolute path to the trusted collector Cargo.lock")
	preparedSource    = flag.String("valado-source", "", "absolute repository root for collector and example source")
)

func TestMain(m *testing.M) {
	flag.Parse()
	for _, input := range []struct{ name, value string }{
		{"-valado-core", *preparedCore},
		{"-valado-collector", *preparedCollector},
		{"-valado-lock", *preparedLock},
		{"-valado-source", *preparedSource},
	} {
		if !filepath.IsAbs(input.value) {
			fmt.Fprintf(os.Stderr, "typescript integration requires an absolute %s\n", input.name)
			os.Exit(2)
		}
	}
	if info, err := os.Stat(*preparedSource); err != nil || !info.IsDir() {
		fmt.Fprintf(os.Stderr, "typescript integration requires -valado-source to be a directory\n")
		os.Exit(2)
	}
	os.Exit(m.Run())
}

type devFamily struct {
	family           string
	xdg              string
	buildID          string
	lockSHA256       string
	executableSHA256 string
}

func prepareDevFamily(t *testing.T) devFamily {
	t.Helper()
	collector := readPrepared(t, *preparedCollector)
	lock := readPrepared(t, *preparedLock)
	xdg := t.TempDir()
	family := filepath.Join(xdg, "valado", "tools", "typescript", "oxc-static-v1")
	executable := filepath.Join(family, "bin", "valado-typescript-collector")
	if err := os.MkdirAll(filepath.Dir(executable), 0o755); err != nil {
		t.Fatalf("create development family: %v", err)
	}
	if err := os.WriteFile(executable, collector, 0o755); err != nil {
		t.Fatalf("write development collector: %v", err)
	}
	collectorSHA := sha256Hex(collector)
	lockSHA := sha256Hex(lock)
	buildID := collectorBuildID(t)
	profile := fmt.Sprintf(
		`{"schema":"valado-typescript-profile/v1","protocol":"valado-typescript-facts/v1",`+
			`"profile":"oxc-static-v1","coreVersion":"dev","buildID":%q,`+
			`"lockSHA256":%q,"target":{"os":%q,"arch":%q},"executableSHA256":%q}`+"\n",
		buildID, lockSHA, runtime.GOOS, runtime.GOARCH, collectorSHA,
	)
	if err := os.WriteFile(filepath.Join(family, "profile.json"), []byte(profile), 0o600); err != nil {
		t.Fatalf("write development profile: %v", err)
	}
	return devFamily{
		family: family, xdg: xdg, buildID: buildID,
		lockSHA256: lockSHA, executableSHA256: collectorSHA,
	}
}

func readPrepared(t *testing.T, path string) []byte {
	t.Helper()
	if !filepath.IsAbs(path) {
		t.Fatalf("prepared input %q must be absolute", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read prepared input %s: %v", path, err)
	}
	return data
}

var collectorPackageVersion = regexp.MustCompile(`(?m)^version = "([^"]+)"$`)

func collectorBuildID(t *testing.T) string {
	t.Helper()
	manifest, err := os.ReadFile(filepath.Join(*preparedSource, "collectors", "typescript", "Cargo.toml"))
	if err != nil {
		t.Fatalf("read collector manifest: %v", err)
	}
	match := collectorPackageVersion.FindSubmatch(manifest)
	if len(match) != 2 {
		t.Fatalf("collector manifest has no package version")
	}
	return "valado-typescript-collector/" + string(match[1])
}

func devCoreVersion(t *testing.T) buildversion.Version {
	t.Helper()
	version, err := buildversion.Parse("")
	if err != nil {
		t.Fatalf("development core version: %v", err)
	}
	return version
}

func exampleSource(t *testing.T) string {
	t.Helper()
	if !filepath.IsAbs(*preparedSource) {
		t.Fatal("integration source input is not absolute")
	}
	return *preparedSource
}

func productEnvironment(t *testing.T, xdg string) []string {
	t.Helper()
	environment := []string{
		"XDG_DATA_HOME=" + xdg,
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_SYSTEM=" + os.DevNull,
		"GIT_CONFIG_GLOBAL=" + os.DevNull,
		"GIT_CONFIG_COUNT=0",
		"GIT_ATTR_NOSYSTEM=1",
		"GIT_TERMINAL_PROMPT=0",
	}
	for _, name := range []string{"PATH", "HOME", "USER", "TMPDIR"} {
		if value := os.Getenv(name); value != "" {
			environment = append(environment, name+"="+value)
		}
	}
	return environment
}

func unavailableEnvironment(t *testing.T) []string {
	t.Helper()
	return productEnvironment(t, t.TempDir())
}

func runProduct(t *testing.T, environment []string, args ...string) (int, string, string) {
	t.Helper()
	return runProductIn(t, t.TempDir(), environment, args...)
}

func runProductIn(t *testing.T, dir string, environment []string, args ...string) (int, string, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()
	command := exec.CommandContext(ctx, *preparedCore, args...)
	command.Dir = dir
	command.Env = environment
	var stdout, stderr strings.Builder
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	if ctx.Err() != nil {
		t.Fatalf("product invocation timed out: %v", ctx.Err())
	}
	status := 0
	if err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			t.Fatalf("run product: %v", err)
		}
		status = exit.ExitCode()
	}
	return status, stdout.String(), stderr.String()
}

type productResult struct {
	APIVersion  string              `json:"apiVersion"`
	Kind        string              `json:"kind"`
	Result      string              `json:"result"`
	PolicyHash  string              `json:"policyHash"`
	Equivalent  *bool               `json:"equivalent"`
	Base        *productSide        `json:"base"`
	Candidate   *productSide        `json:"candidate"`
	Summary     productSummary      `json:"summary"`
	Findings    []productFinding    `json:"findings"`
	Explanation *productExplanation `json:"explanation"`
}

type productSide struct {
	PolicyHash string `json:"policyHash"`
}

type productSummary struct {
	Units         int  `json:"units"`
	Edges         int  `json:"edges"`
	Violations    int  `json:"violations"`
	Incomplete    int  `json:"incomplete"`
	InvalidPolicy int  `json:"invalidPolicy"`
	Changes       int  `json:"changes"`
	Truncated     bool `json:"truncated"`
}

type productFinding struct {
	ID         string             `json:"id"`
	State      string             `json:"state"`
	Code       string             `json:"code"`
	Message    string             `json:"message"`
	Rule       string             `json:"rule"`
	Source     *productSource     `json:"source"`
	Dependency *productDependency `json:"dependency"`
	Location   *productLocation   `json:"location"`
}

type productSource struct {
	Unit      string `json:"unit"`
	Component string `json:"component"`
}

type productDependency struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
}

type productLocation struct {
	Path   string `json:"path"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
}

type productExplanation struct {
	Source *struct {
		Unit       string   `json:"unit"`
		Components []string `json:"components"`
	} `json:"source"`
	Target *struct {
		Unit       string   `json:"unit"`
		Kind       string   `json:"kind"`
		Components []string `json:"components"`
	} `json:"target"`
	Decision *struct {
		Verdict string `json:"verdict"`
	} `json:"decision"`
}

func decodeProductResult(t *testing.T, output string) productResult {
	t.Helper()
	var result productResult
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("decode JSON result: %v\n%s", err, output)
	}
	return result
}

func findingByDependency(t *testing.T, result productResult, dependency string) productFinding {
	t.Helper()
	for _, finding := range result.Findings {
		if finding.Dependency != nil && finding.Dependency.ID == dependency {
			return finding
		}
	}
	t.Fatalf("no finding for dependency %q: %+v", dependency, result.Findings)
	return productFinding{}
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}
