package goadapter_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"testing"

	goadapter "github.com/soulcodex/valado/internal/adapters/analysis/go"
	appanalysis "github.com/soulcodex/valado/internal/application/analysis"
	"github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

var _ port.Adapter = goadapter.Adapter{}

type analysisResult struct {
	summary domainanalysis.AnalysisSummary
	records []domainanalysis.AnalysisRecord
}

func (r analysisResult) units() []string {
	var units []string
	for _, record := range r.records {
		if unit, ok := record.Unit(); ok {
			units = append(units, unit.LogicalPath().String())
		}
	}
	return units
}

func (r analysisResult) edges() []domainanalysis.DependencyEdge {
	var edges []domainanalysis.DependencyEdge
	for _, record := range r.records {
		if edge, ok := record.DependencyEdge(); ok {
			edges = append(edges, edge)
		}
	}
	return edges
}

func (r analysisResult) diagnostics() []domainanalysis.Diagnostic {
	var diagnostics []domainanalysis.Diagnostic
	for _, record := range r.records {
		if diagnostic, ok := record.Diagnostic(); ok {
			diagnostics = append(diagnostics, diagnostic)
		}
	}
	return diagnostics
}

func mustCanonicalDirectory(t *testing.T, value string) string {
	t.Helper()
	resolved, err := filepath.EvalSymlinks(value)
	if err != nil {
		t.Fatalf("EvalSymlinks(%q): %v", value, err)
	}
	return resolved
}

func copyFixtureTo(t *testing.T, name, destination string) string {
	t.Helper()
	source := filepath.Join("testdata", name)
	if err := copyTree(source, destination); err != nil {
		t.Fatalf("copy fixture %q: %v", name, err)
	}
	return mustCanonicalDirectory(t, destination)
}

func copyFixture(t *testing.T, name string) string {
	t.Helper()
	return copyFixtureTo(t, name, t.TempDir())
}

func copyTree(source, destination string) error {
	entries, err := os.ReadDir(source)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(destination, 0o755); err != nil {
		return err
	}
	for _, entry := range entries {
		sourcePath := filepath.Join(source, entry.Name())
		destinationPath := filepath.Join(destination, entry.Name())
		if entry.IsDir() {
			if err := copyTree(sourcePath, destinationPath); err != nil {
				return err
			}
			continue
		}
		data, err := os.ReadFile(sourcePath)
		if err != nil {
			return err
		}
		if err := os.WriteFile(destinationPath, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func mustPolicyHash(t *testing.T) policy.PolicyHash {
	t.Helper()
	selector, err := policy.ParseSelector("internal/**")
	if err != nil {
		t.Fatalf("ParseSelector: %v", err)
	}
	name, err := policy.NewComponentName("application")
	if err != nil {
		t.Fatalf("NewComponentName: %v", err)
	}
	component, err := policy.NewPathComponent(name, []policy.Selector{selector})
	if err != nil {
		t.Fatalf("NewPathComponent: %v", err)
	}
	limits, err := policy.NewLimits(100)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	plan, err := policy.NewPolicyPlan(policy.PolicyPlanInput{
		Components: []policy.Component{component},
		Limits:     limits,
	})
	if err != nil {
		t.Fatalf("NewPolicyPlan: %v", err)
	}
	return plan.Hash()
}

func analyze(t *testing.T, root string) analysisResult {
	t.Helper()
	root = mustCanonicalDirectory(t, root)
	var result analysisResult
	verifier, err := appanalysis.NewVerifier(
		appanalysis.Options{QueueLimit: 4096},
		func(_ context.Context, record domainanalysis.AnalysisRecord) error {
			result.records = append(result.records, record)
			return nil
		},
	)
	if err != nil {
		t.Fatalf("NewVerifier: %v", err)
	}
	target, err := policy.NewRepositoryTarget(
		root,
		filepath.Join(root, "valado.yaml"),
		"valado.yaml",
	)
	if err != nil {
		t.Fatalf("NewRepositoryTarget: %v", err)
	}
	request, err := domainanalysis.NewAnalysisRequest(target, mustPolicyHash(t), nil)
	if err != nil {
		t.Fatalf("NewAnalysisRequest: %v", err)
	}
	summary, err := verifier.Verify(context.Background(), goadapter.Adapter{}, request)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	result.summary = summary
	counts := summary.Counts()
	if counts.Units() != len(result.units()) ||
		counts.DependencyEdges() != len(result.edges()) ||
		counts.Diagnostics() != len(result.diagnostics()) {
		t.Fatalf("summary counts %+v do not match stream evidence", counts)
	}
	return result
}

func requireExactStrings(t *testing.T, label string, got, want []string) {
	t.Helper()
	got = append([]string(nil), got...)
	want = append([]string(nil), want...)
	sort.Strings(got)
	sort.Strings(want)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("%s = %v, want %v", label, got, want)
	}
}

func edgeSubjects(result analysisResult) map[string]domainanalysis.Dependency {
	subjects := make(map[string]domainanalysis.Dependency)
	for _, edge := range result.edges() {
		subjects[edge.SourceUnit().String()+"->"+edge.Dependency().ID().String()] = edge.Dependency()
	}
	return subjects
}

func requireEdge(t *testing.T, result analysisResult, source, dependency string, kind domainanalysis.DependencyKind, targetUnit, location string, line int) {
	t.Helper()
	for _, edge := range result.edges() {
		if edge.SourceUnit().String() != source || edge.Dependency().ID().String() != dependency {
			continue
		}
		if edge.Dependency().Kind() != kind {
			t.Fatalf("%s -> %s kind = %q, want %q", source, dependency, edge.Dependency().Kind(), kind)
		}
		gotTarget, hasTarget := edge.TargetUnit()
		if targetUnit == "" {
			if hasTarget {
				t.Fatalf("%s -> %s unexpectedly carries target unit %s", source, dependency, gotTarget)
			}
		} else if !hasTarget || gotTarget.String() != targetUnit {
			t.Fatalf("%s -> %s target unit = %s, want %s", source, dependency, gotTarget, targetUnit)
		}
		if got := edge.Location().Path().String(); got != location {
			t.Fatalf("%s -> %s location = %s, want %s", source, dependency, got, location)
		}
		if got := edge.Location().Line(); got != line {
			t.Fatalf("%s -> %s line = %d, want %d", source, dependency, got, line)
		}
		return
	}
	t.Fatalf("missing edge %s -> %s", source, dependency)
}

func requireNoEdge(t *testing.T, result analysisResult, dependency string) {
	t.Helper()
	for _, edge := range result.edges() {
		if edge.Dependency().ID().String() == dependency {
			t.Fatalf("unexpected edge to %s from %s", dependency, edge.SourceUnit())
		}
	}
}

func requireDiagnosticCode(t *testing.T, result analysisResult, code string) {
	t.Helper()
	for _, diagnostic := range result.diagnostics() {
		if diagnostic.Code().String() == code {
			return
		}
	}
	t.Fatalf("missing diagnostic %q in %v", code, diagnosticCodes(result))
}

func diagnosticCodes(result analysisResult) []string {
	var codes []string
	for _, diagnostic := range result.diagnostics() {
		codes = append(codes, diagnostic.Code().String())
	}
	sort.Strings(codes)
	return codes
}

func requireLogicalEvidence(t *testing.T, result analysisResult) {
	t.Helper()
	for _, edge := range result.edges() {
		path := edge.Location().Path().String()
		if filepath.IsAbs(path) || strings.HasPrefix(path, "../") || strings.Contains(path, "\\") {
			t.Fatalf("edge location is not repository-relative: %q", path)
		}
		if edge.Location().Line() < 1 {
			t.Fatalf("edge location line = %d", edge.Location().Line())
		}
	}
	for _, diagnostic := range result.diagnostics() {
		if location, ok := diagnostic.Location(); ok {
			path := location.Path().String()
			if filepath.IsAbs(path) || strings.HasPrefix(path, "../") || strings.Contains(path, "\\") {
				t.Fatalf("diagnostic location is not repository-relative: %q", path)
			}
		}
	}
}

func assertModuleEvidence(t *testing.T, result analysisResult) {
	t.Helper()
	requireExactStrings(t, "units", result.units(), []string{
		"cmd/app",
		"internal/alpha",
		"internal/beta",
		"internal/gamma",
	})
	if len(result.diagnostics()) != 0 {
		t.Fatalf("diagnostics = %v", diagnosticCodes(result))
	}
	requireEdge(t, result, "cmd/app", "fmt", domainanalysis.DependencyStandardLibrary, "", "cmd/app/main.go", 3)
	requireEdge(t, result, "internal/alpha", "fmt", domainanalysis.DependencyStandardLibrary, "", "internal/alpha/alpha.go", 4)
	requireEdge(t, result, "internal/alpha", "example.com/module/internal/beta", domainanalysis.DependencyProject, "internal/beta", "internal/alpha/alpha.go", 6)
	requireEdge(t, result, "internal/alpha", "testing", domainanalysis.DependencyStandardLibrary, "", "internal/alpha/alpha_test.go", 4)
	requireEdge(t, result, "internal/alpha", "example.com/module/internal/gamma", domainanalysis.DependencyProject, "internal/gamma", "internal/alpha/alpha_test.go", 6)
	requireEdge(t, result, "internal/alpha", "strings", domainanalysis.DependencyStandardLibrary, "", "internal/alpha/external_test.go", 4)
	requireEdge(t, result, "internal/alpha", "example.com/module/internal/alpha", domainanalysis.DependencyProject, "internal/alpha", "internal/alpha/external_test.go", 7)
	if len(result.edges()) != 7 {
		t.Fatalf("edges = %d, want 7: %v", len(result.edges()), edgeSubjects(result))
	}
	requireNoEdge(t, result, "os")
	requireNoEdge(t, result, "reflect")
	requireNoEdge(t, result, "testing/internal/testdeps")
	requireLogicalEvidence(t, result)
}

func TestAdapterDescribeAdvertisesGoIdentityAndNoCapabilityResolution(t *testing.T) {
	t.Helper()
	capabilities, err := (goadapter.Adapter{}).Describe(context.Background())
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	identity := capabilities.Identity()
	if identity.ID() != "go" || identity.Version() != "v1" {
		t.Fatalf("adapter identity = %s/%s, want go/v1", identity.ID(), identity.Version())
	}
	if capabilities.CapabilityResolution() {
		t.Fatal("adapter advertised capability resolution that is not implemented")
	}
}

func TestAnalyzeEmitsEveryPackageVariant(t *testing.T) {
	assertModuleEvidence(t, analyze(t, copyFixture(t, "module")))
}

func TestAnalyzeUnrepresentableProjectTargetIsIncomplete(t *testing.T) {
	result := analyze(t, copyFixture(t, "root-package"))
	requireDiagnosticCode(t, result, "source-unit-unrepresentable")
	requireDiagnosticCode(t, result, "dependency-target-unrepresentable")
	requireExactStrings(t, "units", result.units(), []string{"app"})
	requireNoEdge(t, result, "example.com/rootpkg")
	if len(result.edges()) != 0 {
		t.Fatalf("unrepresentable target produced edges: %v", edgeSubjects(result))
	}
	requireLogicalEvidence(t, result)
}

func TestAnalyzeContainedWorkspaceAndLocalReplacement(t *testing.T) {
	result := analyze(t, copyFixture(t, "workspace"))
	requireExactStrings(t, "units", result.units(), []string{
		"app",
		"dep",
		"sub/pkg",
	})
	if len(result.diagnostics()) != 0 {
		t.Fatalf("diagnostics = %v", diagnosticCodes(result))
	}
	requireEdge(t, result, "app", "example.com/dep", domainanalysis.DependencyProject, "dep", "app/app.go", 4)
	requireEdge(t, result, "app", "example.com/worksub/pkg", domainanalysis.DependencyProject, "sub/pkg", "app/app.go", 5)
	requireEdge(t, result, "dep", "strings", domainanalysis.DependencyStandardLibrary, "", "dep/dep.go", 3)
	requireEdge(t, result, "sub/pkg", "fmt", domainanalysis.DependencyStandardLibrary, "", "sub/pkg/pkg.go", 3)
	if len(result.edges()) != 4 {
		t.Fatalf("edges = %d, want 4: %v", len(result.edges()), edgeSubjects(result))
	}
	requireLogicalEvidence(t, result)
}

func TestAnalyzeEscapingSourceSymlinkIsIncomplete(t *testing.T) {
	root := copyFixture(t, "module")
	outside := t.TempDir()
	outsideFile := filepath.Join(outside, "escape.go")
	content := []byte("package beta\n\nimport \"net/http\"\n\nvar _ = http.MethodGet\n")
	if err := os.WriteFile(outsideFile, content, 0o644); err != nil {
		t.Fatalf("write outside source: %v", err)
	}
	if err := os.Symlink(outsideFile, filepath.Join(root, "internal", "beta", "escape.go")); err != nil {
		t.Fatalf("create escaping source symlink: %v", err)
	}

	result := analyze(t, root)
	requireDiagnosticCode(t, result, "source-outside-root")
	requireNoEdge(t, result, "net/http")
	requireLogicalEvidence(t, result)
}

func TestAnalyzeVendorSymlinkEscapeIsIncomplete(t *testing.T) {
	root := copyFixture(t, "vendor-symlink")
	outside := t.TempDir()
	escapeDirectory := filepath.Join(outside, "escape")
	if err := os.MkdirAll(escapeDirectory, 0o755); err != nil {
		t.Fatalf("create outside package: %v", err)
	}
	content := []byte("package escape\n\nimport \"fmt\"\n\nfunc Value() string { return fmt.Sprint(\"escape\") }\n")
	if err := os.WriteFile(filepath.Join(escapeDirectory, "escape.go"), content, 0o644); err != nil {
		t.Fatalf("write outside source: %v", err)
	}
	if err := os.Symlink(escapeDirectory, filepath.Join(root, "vendor", "dep", "escape")); err != nil {
		t.Fatalf("create vendor symlink: %v", err)
	}

	result := analyze(t, root)
	requireDiagnosticCode(t, result, "import-unresolved")
	requireDiagnosticCode(t, result, "source-unit-outside-root")
	requireNoEdge(t, result, "example.com/dep/escape")
	requireNoEdge(t, result, "fmt")
	requireExactStrings(t, "units", result.units(), []string{"app"})
	if len(result.edges()) != 0 {
		t.Fatalf("escaping vendor package produced edges: %v", edgeSubjects(result))
	}
	requireLogicalEvidence(t, result)
}

func TestAnalyzeOutsideWorkspaceUseIsIncomplete(t *testing.T) {
	base := t.TempDir()
	repository := copyFixtureTo(t, "workspace-outside", filepath.Join(base, "repository"))
	outside := filepath.Join(base, "outside-module")
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatalf("create outside module: %v", err)
	}
	if err := os.WriteFile(filepath.Join(outside, "go.mod"), []byte("module example.com/outside\n\ngo 1.27.4\n"), 0o644); err != nil {
		t.Fatalf("write outside module: %v", err)
	}

	result := analyze(t, repository)
	requireDiagnosticCode(t, result, "workspace-module-outside-root")
	if len(result.units()) != 0 || len(result.edges()) != 0 {
		t.Fatalf("outside workspace still produced units %v edges %v", result.units(), edgeSubjects(result))
	}
}

func TestAnalyzeOutsideLocalReplacementIsIncomplete(t *testing.T) {
	base := t.TempDir()
	repository := copyFixtureTo(t, "replace-outside", filepath.Join(base, "repository"))
	outside := filepath.Join(base, "outside-module")
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatalf("create outside module: %v", err)
	}
	if err := os.WriteFile(filepath.Join(outside, "go.mod"), []byte("module example.com/outside\n\ngo 1.27.4\n"), 0o644); err != nil {
		t.Fatalf("write outside module: %v", err)
	}

	result := analyze(t, repository)
	requireDiagnosticCode(t, result, "replace-outside-root")
	if len(result.units()) != 0 || len(result.edges()) != 0 {
		t.Fatalf("outside replacement still produced units %v edges %v", result.units(), edgeSubjects(result))
	}
}

func TestAnalyzeMissingRootModuleIsIncomplete(t *testing.T) {
	result := analyze(t, copyFixture(t, "no-module"))
	requireDiagnosticCode(t, result, "root-module-missing")
	if len(result.units()) != 0 || len(result.edges()) != 0 {
		t.Fatalf("missing module still produced units %v edges %v", result.units(), edgeSubjects(result))
	}
}

type fileSnapshot map[string][]byte

func snapshotGoFiles(t *testing.T, root string) fileSnapshot {
	t.Helper()
	snapshot := make(fileSnapshot)
	for _, name := range []string{"go.mod", "go.sum"} {
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			t.Fatalf("read %s: %v", name, err)
		}
		snapshot[name] = data
	}
	return snapshot
}

func (s fileSnapshot) requireUnchanged(t *testing.T, root string) {
	t.Helper()
	current := snapshotGoFiles(t, root)
	if len(current) != len(s) {
		t.Fatalf("module files changed: before %v after %v", sortedKeys(s), sortedKeys(current))
	}
	for name, before := range s {
		if string(current[name]) != string(before) {
			t.Fatalf("%s changed during analysis", name)
		}
	}
}

func sortedKeys(snapshot fileSnapshot) []string {
	var keys []string
	for key := range snapshot {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func countingProxy(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		hits.Add(1)
		http.NotFound(writer, request)
	}))
	t.Cleanup(server.Close)
	return server, &hits
}

func TestAnalyzeMissingModuleIsIncompleteOffline(t *testing.T) {
	root := copyFixture(t, "missing-module")
	before := snapshotGoFiles(t, root)
	proxy, hits := countingProxy(t)
	t.Setenv("GOPROXY", proxy.URL)
	t.Setenv("GOFLAGS", "-mod=mod")
	t.Setenv("GOWORK", filepath.Join(t.TempDir(), "hostile.work"))
	t.Setenv("GOTOOLCHAIN", "auto")

	result := analyze(t, root)
	requireDiagnosticCode(t, result, "import-unresolved")
	requireNoEdge(t, result, "example.com/unavailable")
	if got := hits.Load(); got != 0 {
		t.Fatalf("adapter contacted the configured proxy %d times", got)
	}
	before.requireUnchanged(t, root)
}

func TestAnalyzeMissingToolchainIsIncompleteOffline(t *testing.T) {
	root := copyFixture(t, "toolchain")
	before := snapshotGoFiles(t, root)
	proxy, hits := countingProxy(t)
	t.Setenv("GOPROXY", proxy.URL)
	t.Setenv("GOTOOLCHAIN", "auto")

	result := analyze(t, root)
	requireDiagnosticCode(t, result, "package-load-failed")
	if got := hits.Load(); got != 0 {
		t.Fatalf("adapter contacted the configured proxy %d times", got)
	}
	before.requireUnchanged(t, root)
}

func TestAnalyzeIgnoresInheritedGoConfiguration(t *testing.T) {
	root := copyFixture(t, "module")
	proxy, hits := countingProxy(t)
	hostileEnv := filepath.Join(t.TempDir(), "goenv")
	if err := os.WriteFile(hostileEnv, []byte(
		"GOFLAGS=-mod=mod\n"+
			"GOWORK="+filepath.Join(t.TempDir(), "hostile.work")+"\n"+
			"GOPROXY="+proxy.URL+"\n"+
			"GOTOOLCHAIN=auto\n",
	), 0o644); err != nil {
		t.Fatalf("write hostile Go environment: %v", err)
	}
	t.Setenv("GOENV", hostileEnv)
	t.Setenv("GOPACKAGESDRIVER", "/bin/false")
	t.Setenv("GOWORK", filepath.Join(t.TempDir(), "hostile.work"))
	t.Setenv("GOFLAGS", "-mod=mod")
	t.Setenv("GOPROXY", proxy.URL)
	t.Setenv("GOTOOLCHAIN", "auto")
	t.Setenv("GOOS", "plan9")
	t.Setenv("GOARCH", "386")
	t.Setenv("CGO_ENABLED", "1")
	t.Setenv("GO111MODULE", "off")

	assertModuleEvidence(t, analyze(t, root))
	if got := hits.Load(); got != 0 {
		t.Fatalf("adapter contacted the configured proxy %d times", got)
	}
}
