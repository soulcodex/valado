//go:build integration

package typescript_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type exampleConfigResult struct {
	Result  string              `json:"result"`
	Summary productSummary      `json:"summary"`
	Report  examplePolicyReport `json:"report"`
}

type examplePolicyReport struct {
	Components []struct {
		Name        string `json:"name"`
		SourceUnits int    `json:"sourceUnits"`
		TargetUnits int    `json:"targetUnits"`
	} `json:"components"`
	Coverage struct {
		UnclassifiedSourceUnits struct {
			Count int `json:"count"`
		} `json:"unclassifiedSourceUnits"`
		UnclassifiedTargetUnits struct {
			Count int `json:"count"`
		} `json:"unclassifiedTargetUnits"`
	} `json:"coverage"`
}

func TestTypeScriptExamplesAllowDenyRepair(t *testing.T) {
	family := prepareDevFamily(t)
	environment := productEnvironment(t, family.xdg)
	parent := filepath.Join(exampleSource(t), "examples", "typescript")

	t.Run("frontend-backend", func(t *testing.T) {
		config := exampleConfigCheck(t, environment, parent, "")
		if config.Result != "pass" || config.Summary.Units != 5 || config.Summary.Violations != 0 {
			t.Fatalf("config check = %+v", config)
		}
		assertComponentUnits(t, config, map[string][2]int{
			"backend": {1, 1}, "frontend": {3, 2}, "shared": {1, 1},
		})
		if coverage := config.Report.Coverage; coverage.UnclassifiedSourceUnits.Count != 0 ||
			coverage.UnclassifiedTargetUnits.Count != 0 {
			t.Fatalf("config coverage = %+v", coverage)
		}

		status, denied := exampleCheck(t, environment, parent, "")
		if status != 1 {
			t.Fatalf("primary status = %d, result = %+v", status, denied)
		}
		if denied.Result != "violation" || denied.Summary.Units != 5 || denied.Summary.Edges != 6 ||
			denied.Summary.Violations != 1 || denied.Summary.Truncated || len(denied.Findings) != 1 {
			t.Fatalf("primary result = %+v", denied)
		}
		assertFinding(t, denied.Findings[0], productFinding{
			State:      "violation",
			Code:       "dependency-not-allowed",
			Message:    "the dependency is not allowed",
			Rule:       "frontend-boundary",
			Source:     &productSource{Unit: "frontend/board.ts", Component: "frontend"},
			Dependency: &productDependency{ID: "backend/service.ts", Kind: "project"},
			Location:   &productLocation{Path: "frontend/board.ts", Line: 3},
		})

		status, relaxed := exampleCheck(t, environment, parent, "valado-relaxed.yaml")
		if status != 0 || relaxed.Result != "pass" || relaxed.Summary.Units != 5 ||
			relaxed.Summary.Edges != 6 || relaxed.Summary.Violations != 0 || len(relaxed.Findings) != 0 {
			t.Fatalf("relaxed status = %d, result = %+v", status, relaxed)
		}

		repaired := copyExample(t, parent, filepath.Join(t.TempDir(), "example"))
		replaceExactly(t, filepath.Join(repaired, "frontend", "board.ts"),
			"import { fetchTasks } from \"../backend/service.js\";\n\n", "")
		replaceExactly(t, filepath.Join(repaired, "frontend", "board.ts"),
			"  const tasks = await fetchTasks();", "  const tasks: readonly Task[] = [];")
		status, repairedResult := exampleCheck(t, environment, repaired, "")
		if status != 0 || repairedResult.Result != "pass" || repairedResult.Summary.Units != 5 ||
			repairedResult.Summary.Edges != 5 || repairedResult.Summary.Violations != 0 {
			t.Fatalf("repaired status = %d, result = %+v", status, repairedResult)
		}
	})

	t.Run("issue-board", func(t *testing.T) {
		board := filepath.Join(parent, "issue-board")
		config := exampleConfigCheck(t, environment, board, "")
		if config.Result != "pass" || config.Summary.Units != 11 || config.Summary.Violations != 0 {
			t.Fatalf("config check = %+v", config)
		}
		assertComponentUnits(t, config, map[string][2]int{
			"app": {2, 1}, "pages": {1, 1}, "board-features": {2, 2}, "ui": {1, 1},
			"hooks": {1, 1}, "services": {1, 1}, "lib": {1, 1}, "types": {2, 2},
		})

		status, denied := exampleCheck(t, environment, board, "")
		if status != 1 {
			t.Fatalf("primary status = %d, result = %+v", status, denied)
		}
		if denied.Result != "violation" || denied.Summary.Units != 11 || denied.Summary.Edges != 16 ||
			denied.Summary.Violations != 1 || denied.Summary.Truncated || len(denied.Findings) != 1 {
			t.Fatalf("primary result = %+v", denied)
		}
		assertFinding(t, denied.Findings[0], productFinding{
			State:      "violation",
			Code:       "dependency-not-allowed",
			Message:    "the dependency is not allowed",
			Rule:       "ui-uses-lib-types",
			Source:     &productSource{Unit: "src/components/ui/Badge.tsx", Component: "ui"},
			Dependency: &productDependency{ID: "src/hooks/useBoard.ts", Kind: "project"},
			Location:   &productLocation{Path: "src/components/ui/Badge.tsx", Line: 1},
		})

		status, relaxed := exampleCheck(t, environment, board, "valado-relaxed.yaml")
		if status != 0 || relaxed.Result != "pass" || relaxed.Summary.Units != 11 ||
			relaxed.Summary.Edges != 16 || relaxed.Summary.Violations != 0 {
			t.Fatalf("relaxed status = %d, result = %+v", status, relaxed)
		}

		repaired := copyExample(t, board, filepath.Join(t.TempDir(), "example"))
		badge := filepath.Join(repaired, "src", "components", "ui", "Badge.tsx")
		replaceExactly(t, badge, "import { useBoard } from \"@/hooks/useBoard\";\n\n", "")
		replaceExactly(t, badge, "  const issues = useBoard();\n", "")
		replaceExactly(t, badge, "      {label} ({issues.length})", "      {label}")
		status, repairedResult := exampleCheck(t, environment, repaired, "")
		if status != 0 || repairedResult.Result != "pass" || repairedResult.Summary.Units != 11 ||
			repairedResult.Summary.Edges != 15 || repairedResult.Summary.Violations != 0 {
			t.Fatalf("repaired status = %d, result = %+v", status, repairedResult)
		}
	})
}

func exampleCheck(t *testing.T, environment []string, root, config string) (int, productResult) {
	t.Helper()
	args := append([]string{"check", root}, exampleSelection(config)...)
	status, stdout, stderr := runProduct(t, environment, args...)
	if stderr != "" {
		t.Fatalf("check status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	return status, decodeProductResult(t, stdout)
}

func exampleConfigCheck(t *testing.T, environment []string, root, config string) exampleConfigResult {
	t.Helper()
	args := append([]string{"config", "check", root}, exampleSelection(config)...)
	status, stdout, stderr := runProduct(t, environment, args...)
	if status != 0 || stderr != "" {
		t.Fatalf("config check status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	var result exampleConfigResult
	if err := json.Unmarshal([]byte(stdout), &result); err != nil {
		t.Fatalf("decode config result: %v\n%s", err, stdout)
	}
	return result
}

func exampleSelection(config string) []string {
	selection := []string{"--adapter", "typescript", "--format", "json"}
	if config != "" {
		selection = append(selection, "--config", config)
	}
	return selection
}

func assertComponentUnits(t *testing.T, result exampleConfigResult, want map[string][2]int) {
	t.Helper()
	got := make(map[string][2]int, len(result.Report.Components))
	for _, component := range result.Report.Components {
		got[component.Name] = [2]int{component.SourceUnits, component.TargetUnits}
	}
	for name, units := range want {
		if got[name] != units {
			t.Fatalf("component %q units = %v, want %v (all %v)", name, got[name], units, got)
		}
	}
	if len(got) != len(want) {
		t.Fatalf("components = %v, want %v", got, want)
	}
}

func assertFinding(t *testing.T, got, want productFinding) {
	t.Helper()
	if got.ID == "" || !strings.HasPrefix(got.ID, "f1_") {
		t.Fatalf("finding ID = %q", got.ID)
	}
	got.ID = ""
	if got.Message != want.Message || got.State != want.State || got.Code != want.Code ||
		got.Rule != want.Rule || !equalSource(got.Source, want.Source) ||
		!equalDependency(got.Dependency, want.Dependency) || !equalLocation(got.Location, want.Location) {
		t.Fatalf("finding = %+v, want %+v", got, want)
	}
}

func equalSource(left, right *productSource) bool {
	return left != nil && right != nil && left.Unit == right.Unit && left.Component == right.Component
}

func equalDependency(left, right *productDependency) bool {
	return left != nil && right != nil && left.ID == right.ID && left.Kind == right.Kind
}

func equalLocation(left, right *productLocation) bool {
	return left != nil && right != nil && left.Path == right.Path && left.Line == right.Line &&
		left.Column == right.Column
}

func copyExample(t *testing.T, source, destination string) string {
	t.Helper()
	if err := os.CopyFS(destination, os.DirFS(source)); err != nil {
		t.Fatalf("copy example: %v", err)
	}
	return destination
}

func replaceExactly(t *testing.T, path, old, replacement string) {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if count := strings.Count(string(body), old); count != 1 {
		t.Fatalf("%s contains %d occurrences of %q", path, count, old)
	}
	body = []byte(strings.Replace(string(body), old, replacement, 1))
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
