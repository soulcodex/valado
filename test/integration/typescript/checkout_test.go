//go:build valado_dev

package typescript_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	typescript "github.com/soulcodex/valado/internal/adapters/analysis/typescript"
	appanalysis "github.com/soulcodex/valado/internal/application/analysis"
	"github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

func TestCheckoutCollectorFactsFlowThroughTheVerifier(t *testing.T) {
	checkout := os.Getenv("VALADO_DEVELOPMENT_CHECKOUT")
	if checkout == "" {
		t.Skip("VALADO_DEVELOPMENT_CHECKOUT is not set")
	}
	if !filepath.IsAbs(checkout) {
		t.Fatalf("VALADO_DEVELOPMENT_CHECKOUT = %q, want an absolute checkout", checkout)
	}
	prepareCollector(t, checkout)
	selection, err := port.NewAnalysisSelection(port.AnalysisLanguageTypeScript, nil)
	if err != nil {
		t.Fatalf("analysis selection: %v", err)
	}
	adapter, err := typescript.NewCheckout(checkout, selection)
	if err != nil {
		t.Fatalf("NewCheckout: %v", err)
	}
	root := fixtureRepository(t)
	records := make([]domainanalysis.AnalysisRecord, 0)
	verifier, err := appanalysis.NewVerifier(
		appanalysis.Options{QueueLimit: 4096},
		func(_ context.Context, record domainanalysis.AnalysisRecord) error {
			records = append(records, record)
			return nil
		},
	)
	if err != nil {
		t.Fatalf("new verifier: %v", err)
	}
	summary, err := verifier.Verify(context.Background(), adapter, request(t, root))
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	counts := summary.Counts()
	if counts.Units() != 3 || counts.DependencyEdges() != 4 || counts.Diagnostics() != 0 {
		t.Fatalf("counts = %+v, want 3 units and 4 edges", counts)
	}
	if summary.Digest().IsZero() {
		t.Fatal("verified digest is zero")
	}
	targets := map[string]string{}
	projectLocations := make([]int, 0, 3)
	projectTargets := map[string]bool{}
	for _, record := range records {
		edge, ok := record.DependencyEdge()
		if !ok {
			continue
		}
		targets[edge.Dependency().ID().String()] = edge.Dependency().Kind().String()
		if edge.Dependency().Kind() == domainanalysis.DependencyProject {
			target, ok := edge.TargetUnit()
			if !ok {
				t.Fatal("project edge has no target unit")
			}
			projectTargets[target.String()] = true
			if edge.Location().Path().String() != "src/main.ts" {
				t.Fatalf("project location path = %s", edge.Location().Path().String())
			}
			projectLocations = append(projectLocations, edge.Location().Line())
		}
	}
	if targets["src/dep.ts"] != "project" || targets["node/fs"] != "standard-library" {
		t.Fatalf("targets = %v, want project and standard-library edges", targets)
	}
	if !projectTargets["src/dep.ts"] || !projectTargets["packages/lib/index.ts"] {
		t.Fatalf("project target units = %v, want real workspace target", projectTargets)
	}
	if len(projectLocations) != 3 || projectLocations[0] != 1 || projectLocations[1] != 2 || projectLocations[2] != 3 {
		t.Fatalf("project locations = %v, want preserved occurrence multiplicity", projectLocations)
	}
}

func prepareCollector(t *testing.T, checkout string) {
	t.Helper()
	if err := buildCollector(t.Context(), checkout); err != nil {
		t.Fatalf("prepare current collector: %v", err)
	}
}

func buildCollector(ctx context.Context, checkout string) error {
	directory := filepath.Join(checkout, "tools", "typescript-collector")
	targetDirectory := filepath.Join(directory, "target")
	temporary := filepath.Join(targetDirectory, "evidence", "tmp")
	if err := os.MkdirAll(temporary, 0o755); err != nil {
		return fmt.Errorf("create owned temporary directory: %w", err)
	}
	cmd := exec.CommandContext(ctx, "rustup", "run", "1.100.1", "cargo", "build",
		"--locked", "--offline", "--release", "--target-dir", targetDirectory)
	cmd.Dir = directory
	cmd.Env = scrubbedEnvironment(temporary)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("cargo build: %w\n%s", err, output)
	}
	return nil
}

func scrubbedEnvironment(temporary string) []string {
	allow := map[string]bool{
		"PATH": true, "HOME": true, "USER": true, "CARGO_HOME": true, "RUSTUP_HOME": true,
	}
	environment := []string{"RUSTUP_AUTO_INSTALL=0", "TMPDIR=" + temporary}
	for _, entry := range os.Environ() {
		name, _, ok := strings.Cut(entry, "=")
		if ok && allow[name] {
			environment = append(environment, entry)
		}
	}
	return environment
}

func fixtureRepository(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write(t, filepath.Join(root, "package.json"), "{\"type\":\"module\"}\n")
	write(t, filepath.Join(root, "tsconfig.json"),
		"{\"compilerOptions\":{\"module\":\"node16\",\"moduleResolution\":\"node16\"},\"include\":[\"src/**/*.ts\"]}\n")
	write(t, filepath.Join(root, "src", "main.ts"),
		"import { dep } from \"./dep.js\";\nexport { dep as again } from \"./dep.js\";\n"+
			"import { lib } from \"@fixture/lib\";\nimport fs from \"node:fs\";\nexport const value = dep + lib;\n")
	write(t, filepath.Join(root, "src", "dep.ts"), "export const dep = 1;\n")
	write(t, filepath.Join(root, "packages", "lib", "index.ts"), "export const lib = 1;\n")
	write(t, filepath.Join(root, "packages", "lib", "package.json"), "{\"name\":\"@fixture/lib\",\"type\":\"module\"}\n")
	link := filepath.Join(root, "node_modules", "@fixture", "lib")
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatalf("create workspace link parent: %v", err)
	}
	if err := os.Symlink("../../packages/lib", link); err != nil {
		t.Fatalf("create workspace link: %v", err)
	}
	return root
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create fixture directory: %v", err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
}

func request(t *testing.T, root string) domainanalysis.AnalysisRequest {
	t.Helper()
	target, err := policy.NewRepositoryTarget(root, filepath.Join(root, "valado.yaml"), "valado.yaml")
	if err != nil {
		t.Fatalf("new repository target: %v", err)
	}
	selector, err := policy.ParseSelector("src/**")
	if err != nil {
		t.Fatalf("parse selector: %v", err)
	}
	name, err := policy.NewComponentName("source")
	if err != nil {
		t.Fatalf("component name: %v", err)
	}
	component, err := policy.NewPathComponent(name, []policy.Selector{selector})
	if err != nil {
		t.Fatalf("path component: %v", err)
	}
	limits, err := policy.NewLimits(100)
	if err != nil {
		t.Fatalf("limits: %v", err)
	}
	plan, err := policy.NewPolicyPlan(policy.PolicyPlanInput{Components: []policy.Component{component}, Limits: limits})
	if err != nil {
		t.Fatalf("policy plan: %v", err)
	}
	analysisRequest, err := domainanalysis.NewAnalysisRequest(target, plan.Hash(), nil)
	if err != nil {
		t.Fatalf("new analysis request: %v", err)
	}
	return analysisRequest
}

func TestCheckoutCollectorEmitsMultipleContextsInOrder(t *testing.T) {
	checkout := os.Getenv("VALADO_DEVELOPMENT_CHECKOUT")
	if checkout == "" {
		t.Skip("VALADO_DEVELOPMENT_CHECKOUT is not set")
	}
	if !filepath.IsAbs(checkout) {
		t.Fatalf("VALADO_DEVELOPMENT_CHECKOUT = %q, want an absolute checkout", checkout)
	}
	prepareCollector(t, checkout)
	selection, err := port.NewAnalysisSelection(
		port.AnalysisLanguageTypeScript,
		[]string{"z/tsconfig.json", "a/tsconfig.json"},
	)
	if err != nil {
		t.Fatalf("analysis selection: %v", err)
	}
	adapter, err := typescript.NewCheckout(checkout, selection)
	if err != nil {
		t.Fatalf("NewCheckout: %v", err)
	}
	root := t.TempDir()
	for _, name := range []string{"a", "z"} {
		write(t, filepath.Join(root, name, "tsconfig.json"),
			"{\"compilerOptions\":{\"module\":\"node16\",\"moduleResolution\":\"node16\"},\"include\":[\"src/**/*.ts\"]}\n")
		write(t, filepath.Join(root, name, "src", "main.ts"), "export const value = 1;\n")
	}
	verifier, err := appanalysis.NewVerifier(
		appanalysis.Options{QueueLimit: 4096},
		func(context.Context, domainanalysis.AnalysisRecord) error { return nil },
	)
	if err != nil {
		t.Fatalf("new verifier: %v", err)
	}
	summary, err := verifier.Verify(context.Background(), adapter, request(t, root))
	if err != nil {
		t.Fatalf("verify multiple contexts: %v", err)
	}
	if counts := summary.Counts(); counts.Units() != 2 || counts.Diagnostics() != 0 {
		t.Fatalf("counts = %+v, want two ordered contexts and no diagnostics", counts)
	}
}
