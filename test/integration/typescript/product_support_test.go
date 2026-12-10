//go:build valado_dev

package typescript_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const productCoreRelative = "tools/typescript-collector/target/valado-dev"

func TestMain(m *testing.M) {
	ctx := context.Background()
	if checkout := os.Getenv("VALADO_DEVELOPMENT_CHECKOUT"); checkout != "" {
		if err := prepareProduct(ctx, checkout); err != nil {
			fmt.Fprintf(os.Stderr, "prepare TypeScript product: %v\n", err)
			os.Exit(1)
		}
	}
	os.Exit(m.Run())
}

func prepareProduct(ctx context.Context, checkout string) error {
	if !filepath.IsAbs(checkout) {
		return fmt.Errorf("VALADO_DEVELOPMENT_CHECKOUT must be absolute")
	}
	if err := buildCollector(ctx, checkout); err != nil {
		return err
	}
	core := filepath.Join(checkout, productCoreRelative)
	if err := os.Remove(core); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove stale dev core: %w", err)
	}
	command := exec.CommandContext(ctx, "go", "build", "-tags", "valado_dev", "-o", core, "./cmd/valado")
	command.Dir = checkout
	command.Env = goEnvironment()
	if output, err := command.CombinedOutput(); err != nil {
		return fmt.Errorf("build dev core: %w\n%s", err, output)
	}
	return nil
}

func goEnvironment() []string {
	environment := []string{"GOTOOLCHAIN=local", "GOPROXY=off", "GOSUMDB=off", "GOFLAGS=-mod=readonly"}
	for _, name := range []string{"PATH", "HOME", "USER", "TMPDIR"} {
		if value := os.Getenv(name); value != "" {
			environment = append(environment, name+"="+value)
		}
	}
	return environment
}

func productCheckout(t *testing.T) string {
	t.Helper()
	checkout := os.Getenv("VALADO_DEVELOPMENT_CHECKOUT")
	if checkout == "" {
		t.Skip("VALADO_DEVELOPMENT_CHECKOUT is not set")
	}
	return checkout
}

func runProduct(t *testing.T, environment []string, args ...string) (int, string, string) {
	t.Helper()
	checkout := productCheckout(t)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()
	command := exec.CommandContext(ctx, filepath.Join(checkout, productCoreRelative), args...)
	command.Dir = t.TempDir()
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

func developmentEnvironment(checkout string) []string {
	return []string{"VALADO_DEVELOPMENT_CHECKOUT=" + checkout}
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
