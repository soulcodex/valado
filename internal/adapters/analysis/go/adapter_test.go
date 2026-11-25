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

func (r analysisResult) capabilityPackages() []domainanalysis.CapabilityPackage {
	var capabilityPackages []domainanalysis.CapabilityPackage
	for _, record := range r.records {
		if capabilityPackage, ok := record.CapabilityPackage(); ok {
			capabilityPackages = append(capabilityPackages, capabilityPackage)
		}
	}
	return capabilityPackages
}

func (r analysisResult) capabilityUses() []domainanalysis.CapabilityUse {
	var capabilityUses []domainanalysis.CapabilityUse
	for _, record := range r.records {
		if capabilityUse, ok := record.CapabilityUse(); ok {
			capabilityUses = append(capabilityUses, capabilityUse)
		}
	}
	return capabilityUses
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
	return analyzeWithCapabilities(t, root, nil)
}

func analyzeWithCapabilities(
	t *testing.T,
	root string,
	capabilities []domainanalysis.CapabilityRequest,
) analysisResult {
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
	request, err := domainanalysis.NewAnalysisRequest(target, mustPolicyHash(t), capabilities)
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
		counts.CapabilityPackages() != len(result.capabilityPackages()) ||
		counts.CapabilityUses() != len(result.capabilityUses()) ||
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

func TestAdapterDescribeAdvertisesGoIdentityAndCapabilityResolution(t *testing.T) {
	t.Helper()
	capabilities, err := (goadapter.Adapter{}).Describe(context.Background())
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	identity := capabilities.Identity()
	if identity.ID() != "go" || identity.Version() != "v1" {
		t.Fatalf("adapter identity = %s/%s, want go/v1", identity.ID(), identity.Version())
	}
	if !capabilities.CapabilityResolution() {
		t.Fatal("adapter does not advertise implemented capability resolution")
	}
}

func TestAnalyzeEmitsEveryPackageVariant(t *testing.T) {
	assertModuleEvidence(t, analyze(t, copyFixture(t, "module")))
}

func assertRootPackageEvidence(t *testing.T, result analysisResult) {
	t.Helper()
	requireExactStrings(t, "units", result.units(), []string{
		".",
		"app",
		"consumer",
		"leaf",
	})
	if len(result.diagnostics()) != 0 {
		t.Fatalf("diagnostics = %v", diagnosticCodes(result))
	}
	requireEdge(t, result, ".", "example.com/rootpkg/leaf",
		domainanalysis.DependencyProject, "leaf", "root.go", 3)
	requireEdge(t, result, ".", "strings",
		domainanalysis.DependencyStandardLibrary, "", "root_external_test.go", 3)
	requireEdge(t, result, "app", "example.com/rootpkg",
		domainanalysis.DependencyProject, ".", "app/app.go", 3)
	requireEdge(t, result, "consumer", "example.com/rootpkg",
		domainanalysis.DependencyProject, ".", "consumer/consumer_external_test.go", 3)
	if len(result.edges()) != 4 {
		t.Fatalf("edges = %d, want 4: %v", len(result.edges()), edgeSubjects(result))
	}
	requireLogicalEvidence(t, result)
}

func TestAnalyzeSelectedRootPackageAsSourceAndTarget(t *testing.T) {
	assertRootPackageEvidence(t, analyze(t, copyFixture(t, "root-package")))
}

func TestAnalyzeSelectedRootPackageInWorkspace(t *testing.T) {
	root := copyFixture(t, "root-package")
	if err := os.WriteFile(filepath.Join(root, "go.work"), []byte("go 1.27.4\n\nuse .\n"), 0o644); err != nil {
		t.Fatalf("write go.work: %v", err)
	}
	assertRootPackageEvidence(t, analyze(t, root))
}

func TestAnalyzeRootCapabilityPackageAndSourceUses(t *testing.T) {
	result := analyzeWithCapabilities(t, copyFixture(t, "root-package"), []domainanalysis.CapabilityRequest{
		mustCapabilityRequest(t, "root-functions", "root", "example.com/rootpkg", []string{"Value"}),
		mustCapabilityRequest(t, "leaf-functions", "leaf", "example.com/rootpkg/leaf", []string{"Value"}),
	})
	if len(result.diagnostics()) != 0 {
		t.Fatalf("diagnostics = %v", diagnosticCodes(result))
	}
	packages := result.capabilityPackages()
	if len(packages) != 2 {
		t.Fatalf("capability packages = %+v, want two", packages)
	}
	var rootPackage, leafPackage domainanalysis.CapabilityPackage
	for _, candidate := range packages {
		switch candidate.Package().String() {
		case "example.com/rootpkg":
			rootPackage = candidate
		case "example.com/rootpkg/leaf":
			leafPackage = candidate
		}
	}
	if rootPackage.IsZero() || leafPackage.IsZero() {
		t.Fatalf("capability packages = %+v", packages)
	}
	rootTarget, ok := rootPackage.TargetUnit()
	if !ok || rootTarget.String() != "." {
		t.Fatalf("root capability target unit = %q, %v", rootTarget, ok)
	}
	leafTarget, ok := leafPackage.TargetUnit()
	if !ok || leafTarget.String() != "leaf" {
		t.Fatalf("leaf capability target unit = %q, %v", leafTarget, ok)
	}

	uses := capabilityUsesByUnit(result)
	requireCapabilityUse(t, uses["."], "Value", domainanalysis.CapabilityObjectFunction, "root.go", 5)
	requireCapabilityUse(t, uses["app"], "Value", domainanalysis.CapabilityObjectFunction, "app/app.go", 5)
	requireCapabilityUse(t, uses["consumer"], "Value", domainanalysis.CapabilityObjectFunction,
		"consumer/consumer_external_test.go", 5)
}

func TestAnalyzeEscapingRootSourceSymlinkIsIncomplete(t *testing.T) {
	root := copyFixture(t, "root-package")
	outside := t.TempDir()
	outsideFile := filepath.Join(outside, "escape.go")
	content := []byte("package rootpkg\n\nimport \"net/http\"\n\nvar _ = http.MethodGet\n")
	if err := os.WriteFile(outsideFile, content, 0o644); err != nil {
		t.Fatalf("write outside source: %v", err)
	}
	if err := os.Symlink(outsideFile, filepath.Join(root, "escape.go")); err != nil {
		t.Fatalf("create escaping root source symlink: %v", err)
	}

	result := analyze(t, root)
	requireDiagnosticCode(t, result, "source-outside-root")
	requireNoEdge(t, result, "net/http")
	requireExactStrings(t, "root source unit", result.units(), []string{
		".",
		"app",
		"consumer",
		"leaf",
	})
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

func TestAnalyzeEmptyRepositoryWithoutModuleEmitsNoEvidence(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "valado.yaml"), []byte("apiVersion: test\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatalf("Mkdir(.git): %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, ".git", "HEAD"), []byte("ref: refs/heads/main\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(.git/HEAD): %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "empty", "nested"), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	result := analyze(t, root)
	if len(result.diagnostics()) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnosticCodes(result))
	}
	if len(result.units()) != 0 || len(result.edges()) != 0 {
		t.Fatalf("empty repository produced units %v edges %v", result.units(), edgeSubjects(result))
	}
}

func TestAnalyzeNonGoNonemptyRepositoryWithoutModuleIsIncomplete(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "src"), 0o755); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "src", "main.ts"), []byte("export const value = 1;\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	result := analyze(t, root)
	requireDiagnosticCode(t, result, "root-module-missing")
	if len(result.units()) != 0 || len(result.edges()) != 0 {
		t.Fatalf("non-Go repository produced units %v edges %v", result.units(), edgeSubjects(result))
	}
}

func TestAnalyzeSymlinkedRepositoryContentWithoutModuleIsIncomplete(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "linked")); err != nil {
		t.Fatalf("Symlink: %v", err)
	}

	result := analyze(t, root)
	requireDiagnosticCode(t, result, "root-module-missing")
	if len(result.units()) != 0 || len(result.edges()) != 0 {
		t.Fatalf("symlinked repository produced units %v edges %v", result.units(), edgeSubjects(result))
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

func mustCapabilityRequest(
	t *testing.T,
	name, target, packagePath string,
	functions []string,
) domainanalysis.CapabilityRequest {
	t.Helper()
	capabilityName, err := policy.NewCapabilityName(name)
	if err != nil {
		t.Fatalf("NewCapabilityName: %v", err)
	}
	componentName, err := policy.NewComponentName(target)
	if err != nil {
		t.Fatalf("NewComponentName: %v", err)
	}
	dependency, err := policy.NewDependencyRef(packagePath)
	if err != nil {
		t.Fatalf("NewDependencyRef: %v", err)
	}
	request, err := domainanalysis.NewCapabilityRequest(
		capabilityName,
		componentName,
		dependency,
		functions,
	)
	if err != nil {
		t.Fatalf("NewCapabilityRequest: %v", err)
	}
	return request
}

func capabilityUsesByUnit(result analysisResult) map[string][]domainanalysis.CapabilityUse {
	grouped := make(map[string][]domainanalysis.CapabilityUse)
	for _, use := range result.capabilityUses() {
		unit := use.SourceUnit().String()
		grouped[unit] = append(grouped[unit], use)
	}
	return grouped
}

func requireCapabilityUse(
	t *testing.T,
	uses []domainanalysis.CapabilityUse,
	name string,
	kind domainanalysis.CapabilityObjectKind,
	location string,
	line int,
) {
	t.Helper()
	for _, use := range uses {
		if use.Name() != name || use.Kind() != kind {
			continue
		}
		if use.Location().Path().String() != location || use.Location().Line() != line {
			t.Fatalf("capability use %s location = %s:%d, want %s:%d",
				name,
				use.Location().Path(),
				use.Location().Line(),
				location,
				line,
			)
		}
		return
	}
	t.Fatalf("missing capability use %s (%s) in %+v", name, kind, uses)
}

func TestAnalyzeResolvesCapabilityPackageAndObjectUses(t *testing.T) {
	root := copyFixture(t, "capability")
	result := analyzeWithCapabilities(t, root, []domainanalysis.CapabilityRequest{
		mustCapabilityRequest(
			t,
			"domain-utility-functions",
			"utilities",
			"example.com/capability/internal/util",
			[]string{"Allowed", "Missing", "Thing", "Method", "Value", "Constant"},
		),
		mustCapabilityRequest(
			t,
			"unused-utility-functions",
			"utilities",
			"example.com/capability/internal/unused",
			[]string{"Spare"},
		),
	})
	if len(result.diagnostics()) != 0 {
		t.Fatalf("diagnostics = %v", diagnosticCodes(result))
	}

	packages := result.capabilityPackages()
	if len(packages) != 2 {
		t.Fatalf("capability packages = %+v, want exactly two", packages)
	}
	var capabilityPackage domainanalysis.CapabilityPackage
	var unusedPackage domainanalysis.CapabilityPackage
	for _, candidate := range packages {
		switch candidate.Package().String() {
		case "example.com/capability/internal/util":
			capabilityPackage = candidate
		case "example.com/capability/internal/unused":
			unusedPackage = candidate
		}
	}
	if capabilityPackage.IsZero() || unusedPackage.IsZero() {
		t.Fatalf("capability packages = %+v", packages)
	}
	if capabilityPackage.Dependency().Kind() != domainanalysis.DependencyProject {
		t.Fatalf("capability package identity = %+v", capabilityPackage)
	}
	targetUnit, ok := capabilityPackage.TargetUnit()
	if !ok || targetUnit.String() != "internal/util" {
		t.Fatalf("capability package target unit = %q, %v", targetUnit, ok)
	}
	spare, ok := unusedPackage.Member("Spare")
	if !ok || spare.Kind() != domainanalysis.CapabilityObjectFunction {
		t.Fatalf("unused capability package member = %+v, %v", spare, ok)
	}
	members := make(map[string]domainanalysis.CapabilityObjectKind)
	for _, member := range capabilityPackage.Members() {
		members[member.Name()] = member.Kind()
	}
	if members["Allowed"] != domainanalysis.CapabilityObjectFunction ||
		members["Thing"] != domainanalysis.CapabilityObjectType ||
		members["Value"] != domainanalysis.CapabilityObjectVariable ||
		members["Constant"] != domainanalysis.CapabilityObjectConstant {
		t.Fatalf("capability package members = %+v", members)
	}
	if _, ok := members["Missing"]; ok {
		t.Fatal("missing function was reported as a resolved member")
	}
	if _, ok := members["Method"]; ok {
		t.Fatal("method was reported as a package-level member")
	}

	uses := capabilityUsesByUnit(result)
	requireCapabilityUse(t, uses["aliasapp"], "Allowed", domainanalysis.CapabilityObjectFunction, "aliasapp/alias.go", 5)
	requireCapabilityUse(t, uses["dotapp"], "Allowed", domainanalysis.CapabilityObjectFunction, "dotapp/dot.go", 5)
	requireCapabilityUse(t, uses["blankapp"], "_", domainanalysis.CapabilityObjectPackage, "blankapp/blank.go", 3)
	requireCapabilityUse(t, uses["badapp"], "Thing", domainanalysis.CapabilityObjectType, "badapp/bad.go", 6)
	requireCapabilityUse(t, uses["badapp"], "Method", domainanalysis.CapabilityObjectMethod, "badapp/bad.go", 7)
	requireCapabilityUse(t, uses["badapp"], "Value", domainanalysis.CapabilityObjectVariable, "badapp/bad.go", 8)
	requireCapabilityUse(t, uses["badapp"], "Constant", domainanalysis.CapabilityObjectConstant, "badapp/bad.go", 9)
	requireCapabilityUse(t, uses["otherapp"], "Other", domainanalysis.CapabilityObjectFunction, "otherapp/other.go", 5)
	if len(uses["siblingapp"]) != 0 {
		t.Fatalf("sibling package produced capability uses: %+v", uses["siblingapp"])
	}
	if len(uses["sameapp"]) != 0 {
		t.Fatalf("same-name different package produced capability uses: %+v", uses["sameapp"])
	}
	for _, use := range result.capabilityUses() {
		if filepath.IsAbs(use.Location().Path().String()) {
			t.Fatalf("capability use location is absolute: %q", use.Location().Path())
		}
	}
}

func TestAnalyzeResolvesUnusedDeclaredCapabilityInLocalReplacement(t *testing.T) {
	result := analyzeWithCapabilities(t, copyFixture(t, "capability-replacement"), []domainanalysis.CapabilityRequest{
		mustCapabilityRequest(
			t,
			"replacement-functions",
			"dep",
			"example.com/dep/pkg",
			[]string{"Spare"},
		),
	})
	if len(result.diagnostics()) != 0 {
		t.Fatalf("diagnostics = %v", diagnosticCodes(result))
	}
	packages := result.capabilityPackages()
	if len(packages) != 1 {
		t.Fatalf("capability packages = %+v, want one", packages)
	}
	capabilityPackage := packages[0]
	if capabilityPackage.Package().String() != "example.com/dep/pkg" ||
		capabilityPackage.Dependency().Kind() != domainanalysis.DependencyProject {
		t.Fatalf("capability package = %+v", capabilityPackage)
	}
	targetUnit, ok := capabilityPackage.TargetUnit()
	if !ok || targetUnit.String() != "dep/pkg" {
		t.Fatalf("capability target unit = %q, %v", targetUnit, ok)
	}
	member, ok := capabilityPackage.Member("Spare")
	if !ok || member.Kind() != domainanalysis.CapabilityObjectFunction {
		t.Fatalf("capability member = %+v, %v", member, ok)
	}
}

func TestAnalyzeMissingDeclaredCapabilityPackageIsAbsentEvidence(t *testing.T) {
	result := analyzeWithCapabilities(t, copyFixture(t, "capability"), []domainanalysis.CapabilityRequest{
		mustCapabilityRequest(
			t,
			"missing-functions",
			"utilities",
			"example.com/capability/internal/missing",
			[]string{"Missing"},
		),
	})
	if len(result.diagnostics()) != 0 {
		t.Fatalf("diagnostics = %v", diagnosticCodes(result))
	}
	if len(result.capabilityPackages()) != 0 {
		t.Fatalf("missing package produced capability evidence: %+v", result.capabilityPackages())
	}
}

func TestAnalyzeResolvesExternalCapabilityPackageAndUses(t *testing.T) {
	result := analyzeWithCapabilities(t, copyFixture(t, "capability-external"), []domainanalysis.CapabilityRequest{
		mustCapabilityRequest(
			t,
			"library-functions",
			"library",
			"example.com/lib",
			[]string{"Run"},
		),
	})
	if len(result.diagnostics()) != 0 {
		t.Fatalf("diagnostics = %v", diagnosticCodes(result))
	}
	packages := result.capabilityPackages()
	if len(packages) != 1 {
		t.Fatalf("capability packages = %+v, want one", packages)
	}
	capabilityPackage := packages[0]
	if capabilityPackage.Package().String() != "example.com/lib" ||
		capabilityPackage.Dependency().Kind() != domainanalysis.DependencyExternal {
		t.Fatalf("capability package = %+v, want external example.com/lib", capabilityPackage)
	}
	if targetUnit, ok := capabilityPackage.TargetUnit(); ok {
		t.Fatalf("external capability package carries target unit %s", targetUnit)
	}
	member, ok := capabilityPackage.Member("Run")
	if !ok || member.Kind() != domainanalysis.CapabilityObjectFunction {
		t.Fatalf("capability member = %+v, %v", member, ok)
	}

	uses := capabilityUsesByUnit(result)
	requireCapabilityUse(t, uses["app"], "Run", domainanalysis.CapabilityObjectFunction, "app/app.go", 5)
	requireCapabilityUse(t, uses["bad"], "Other", domainanalysis.CapabilityObjectFunction, "bad/bad.go", 6)
	requireCapabilityUse(t, uses["bad"], "Thing", domainanalysis.CapabilityObjectType, "bad/bad.go", 7)
}

func TestAnalyzeCapabilityTypeResolutionFailureIsIncomplete(t *testing.T) {
	result := analyzeWithCapabilities(t, copyFixture(t, "capability-broken"), []domainanalysis.CapabilityRequest{
		mustCapabilityRequest(
			t,
			"broken-entrypoint",
			"app",
			"example.com/broken/internal/util",
			[]string{"Run"},
		),
	})
	requireDiagnosticCode(t, result, "package-type-check-failed")
}

func TestAnalyzeWithoutCapabilitiesEmitsNoCapabilityEvidence(t *testing.T) {
	result := analyze(t, copyFixture(t, "capability"))
	if len(result.capabilityPackages()) != 0 || len(result.capabilityUses()) != 0 {
		t.Fatalf("capability evidence without declared capabilities: %+v %+v",
			result.capabilityPackages(),
			result.capabilityUses(),
		)
	}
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
