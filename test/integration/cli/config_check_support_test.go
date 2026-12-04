package cli_test

import (
	"encoding/json"
	"testing"
)

const validManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  application:
    paths: ["internal/**"]
rules:
  - id: application-deps
    from: application
    allow:
      kinds: [project, external, standard-library]
limits: {max_findings: 10}
`

const absoluteSelectorManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  application:
    paths: ["/absolute/private/root"]
rules: []
limits: {max_findings: 10}
`

type checkResult struct {
	APIVersion  string              `json:"apiVersion"`
	Kind        string              `json:"kind"`
	Result      string              `json:"result"`
	PolicyHash  string              `json:"policyHash"`
	Explanation *decodedExplanation `json:"explanation"`
	Config      *struct {
		Path string `json:"path"`
	} `json:"config"`
	Summary struct {
		Units         int  `json:"units"`
		Edges         int  `json:"edges"`
		Violations    int  `json:"violations"`
		Incomplete    int  `json:"incomplete"`
		InvalidPolicy int  `json:"invalidPolicy"`
		Truncated     bool `json:"truncated"`
	} `json:"summary"`
	Findings []checkFinding `json:"findings"`
}

type decodedExplanation struct {
	Source *struct {
		Unit       string   `json:"unit"`
		Components []string `json:"components"`
	} `json:"source"`
	Rule *struct {
		ID             string   `json:"id"`
		Component      string   `json:"component"`
		Kind           string   `json:"kind"`
		AllowedTargets []string `json:"allowedTargets"`
		AllowedKinds   []string `json:"allowedKinds"`
	} `json:"rule"`
	Target *struct {
		Unit       string   `json:"unit"`
		Kind       string   `json:"kind"`
		Components []string `json:"components"`
	} `json:"target"`
	Decision *struct {
		Verdict    string `json:"verdict"`
		Capability *struct {
			Name      string   `json:"name"`
			Target    string   `json:"target"`
			Package   string   `json:"package"`
			Functions []string `json:"functions"`
		} `json:"capability"`
	} `json:"decision"`
}

type checkFinding struct {
	ID      string `json:"id"`
	State   string `json:"state"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Source  *struct {
		Unit      string `json:"unit"`
		Component string `json:"component"`
	} `json:"source"`
	Dependency *struct {
		ID   string `json:"id"`
		Kind string `json:"kind"`
	} `json:"dependency"`
	Rule       string `json:"rule"`
	Capability string `json:"capability"`
	Context    string `json:"context"`
	Location   *struct {
		Path   string `json:"path"`
		Line   int    `json:"line"`
		Column int    `json:"column"`
	} `json:"location"`
}

func decodeResult(t *testing.T, output string) checkResult {
	t.Helper()
	var result checkResult
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("decode JSON result: %v\n%s", err, output)
	}
	return result
}

type decodedReport struct {
	Components []struct {
		Name          string `json:"name"`
		Kind          string `json:"kind"`
		SourceUnits   int    `json:"sourceUnits"`
		TargetUnits   int    `json:"targetUnits"`
		ImportMatches int    `json:"importMatches"`
		SelectedRule  string `json:"selectedRule"`
	} `json:"components"`
	Overlaps struct {
		Count int `json:"count"`
		Units []struct {
			Unit       string   `json:"unit"`
			Components []string `json:"components"`
		} `json:"units"`
	} `json:"overlaps"`
	Contexts struct {
		Mode            string   `json:"mode"`
		InferredCount   int      `json:"inferredCount"`
		Inferred        []string `json:"inferred"`
		DeclaredCount   int      `json:"declaredCount"`
		Declared        []string `json:"declared"`
		ObservedCount   int      `json:"observedCount"`
		Observed        []string `json:"observed"`
		DormantCount    int      `json:"dormantCount"`
		Dormant         []string `json:"dormant"`
		UndeclaredCount int      `json:"undeclaredCount"`
		Undeclared      []string `json:"undeclared"`
	} `json:"contexts"`
	Coverage struct {
		UnclassifiedSourceUnits struct {
			Count int      `json:"count"`
			Units []string `json:"units"`
		} `json:"unclassifiedSourceUnits"`
		UnclassifiedTargetUnits struct {
			Count int      `json:"count"`
			Units []string `json:"units"`
		} `json:"unclassifiedTargetUnits"`
		AmbiguousSourceUnits struct {
			Count int      `json:"count"`
			Units []string `json:"units"`
		} `json:"ambiguousSourceUnits"`
	} `json:"coverage"`
}

func decodeReport(t *testing.T, output string) decodedReport {
	t.Helper()
	var envelope struct {
		Report decodedReport `json:"report"`
	}
	if err := json.Unmarshal([]byte(output), &envelope); err != nil {
		t.Fatalf("decode JSON report: %v\n%s", err, output)
	}
	return envelope.Report
}
