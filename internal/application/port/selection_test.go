package port_test

import (
	"testing"

	applicationanalysisport "github.com/soulcodex/valado/internal/application/port"
)

func TestAnalysisSelectionIsClosedOverLanguageAndProjects(t *testing.T) {
	goSelection, err := applicationanalysisport.NewAnalysisSelection(applicationanalysisport.AnalysisLanguageGo, nil)
	if err != nil {
		t.Fatalf("go selection: %v", err)
	}
	if goSelection.Language() != applicationanalysisport.AnalysisLanguageGo || len(goSelection.Projects()) != 0 {
		t.Fatalf("go selection = %s/%v", goSelection.Language(), goSelection.Projects())
	}
	if _, err := applicationanalysisport.NewAnalysisSelection(applicationanalysisport.AnalysisLanguageGo, []string{"tsconfig.json"}); err == nil {
		t.Fatal("go selection accepted a project")
	}
	if _, err := applicationanalysisport.NewAnalysisSelection("python", nil); err == nil {
		t.Fatal("unknown language accepted")
	}
}

func TestTypeScriptSelectionDefaultsAndNormalizesProjects(t *testing.T) {
	selection, err := applicationanalysisport.NewAnalysisSelection(applicationanalysisport.AnalysisLanguageTypeScript, nil)
	if err != nil {
		t.Fatalf("typescript selection: %v", err)
	}
	if projects := selection.Projects(); len(projects) != 1 || projects[0] != "tsconfig.json" {
		t.Fatalf("default projects = %v, want tsconfig.json", projects)
	}
	projects := selection.Projects()
	projects[0] = "changed.json"
	if selection.Projects()[0] != "tsconfig.json" {
		t.Fatal("Projects exposes mutable selection state")
	}
	multi, err := applicationanalysisport.NewAnalysisSelection(
		applicationanalysisport.AnalysisLanguageTypeScript,
		[]string{"tsconfig.json", "packages/lib/tsconfig.json"},
	)
	if err != nil {
		t.Fatalf("multi-project selection: %v", err)
	}
	sorted := []string{"packages/lib/tsconfig.json", "tsconfig.json"}
	if projects := multi.Projects(); len(projects) != 2 ||
		projects[0] != sorted[0] || projects[1] != sorted[1] {
		t.Fatalf("projects = %v, want %v", projects, sorted)
	}
}

func TestTypeScriptSelectionRejectsNormalizedDuplicates(t *testing.T) {
	composed := "caf\u00e9/tsconfig.json"
	decomposed := "cafe\u0301/tsconfig.json"
	if _, err := applicationanalysisport.NewAnalysisSelection(
		applicationanalysisport.AnalysisLanguageTypeScript,
		[]string{composed, decomposed},
	); err == nil {
		t.Fatalf("selection accepted NFC-equivalent projects")
	}
	selection, err := applicationanalysisport.NewAnalysisSelection(applicationanalysisport.AnalysisLanguageTypeScript, []string{decomposed})
	if err != nil {
		t.Fatalf("decomposed project selection: %v", err)
	}
	if project := selection.Projects()[0]; project != composed {
		t.Fatalf("project = %q, want normalized %q", project, composed)
	}
}

func TestTypeScriptSelectionRejectsInvalidUTF8(t *testing.T) {
	if _, err := applicationanalysisport.NewAnalysisSelection(
		applicationanalysisport.AnalysisLanguageTypeScript,
		[]string{"tsconfig\xff.json"},
	); err == nil {
		t.Fatal("selection accepted a project that is not valid UTF-8")
	}
}

func TestTypeScriptSelectionRejectsUnsafeProjects(t *testing.T) {
	for name, project := range map[string]string{
		"absolute":      "/tsconfig.json",
		"parent":        "../tsconfig.json",
		"current":       "./tsconfig.json",
		"empty-segment": "packages//tsconfig.json",
		"backslash":     `packages\tsconfig.json`,
		"control":       "tsconfig\n.json",
		"empty":         "",
		"duplicate":     "tsconfig.json",
	} {
		t.Run(name, func(t *testing.T) {
			projects := []string{project}
			if name == "duplicate" {
				projects = []string{"tsconfig.json", "tsconfig.json"}
			}
			if _, err := applicationanalysisport.NewAnalysisSelection(applicationanalysisport.AnalysisLanguageTypeScript, projects); err == nil {
				t.Fatalf("selection accepted project %q", project)
			}
		})
	}
}
