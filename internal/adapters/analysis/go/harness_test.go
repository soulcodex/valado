package goadapter_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	adaptergoanalysis "github.com/soulcodex/valado/internal/adapters/analysis/go"
	applicationanalysis "github.com/soulcodex/valado/internal/application/analysis"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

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

func mustPolicyHash(t *testing.T) domainpolicy.PolicyHash {
	t.Helper()
	selector, err := domainpolicy.ParseSelector("internal/**")
	if err != nil {
		t.Fatalf("ParseSelector: %v", err)
	}
	name, err := domainpolicy.NewComponentName("application")
	if err != nil {
		t.Fatalf("NewComponentName: %v", err)
	}
	component, err := domainpolicy.NewPathComponent(name, []domainpolicy.Selector{selector})
	if err != nil {
		t.Fatalf("NewPathComponent: %v", err)
	}
	limits, err := domainpolicy.NewLimits(100)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	plan, err := domainpolicy.NewPolicyPlan(domainpolicy.PolicyPlanInput{
		Components: []domainpolicy.Component{component},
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
	verifier, err := applicationanalysis.NewVerifier(
		applicationanalysis.Options{QueueLimit: 4096},
		func(_ context.Context, record domainanalysis.AnalysisRecord) error {
			result.records = append(result.records, record)
			return nil
		},
	)
	if err != nil {
		t.Fatalf("NewVerifier: %v", err)
	}
	target, err := domainpolicy.NewRepositoryTarget(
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
	summary, err := verifier.Verify(context.Background(), adaptergoanalysis.Adapter{}, request)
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
