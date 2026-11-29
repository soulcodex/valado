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
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	Result     string `json:"result"`
	PolicyHash string `json:"policyHash"`
	Config     *struct {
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

type checkFinding struct {
	ID     string `json:"id"`
	State  string `json:"state"`
	Code   string `json:"code"`
	Source *struct {
		Unit      string `json:"unit"`
		Component string `json:"component"`
	} `json:"source"`
	Dependency *struct {
		ID   string `json:"id"`
		Kind string `json:"kind"`
	} `json:"dependency"`
	Rule     string `json:"rule"`
	Location *struct {
		Path string `json:"path"`
		Line int    `json:"line"`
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
		Name         string `json:"name"`
		Kind         string `json:"kind"`
		SourceUnits  int    `json:"sourceUnits"`
		SelectedRule string `json:"selectedRule"`
	} `json:"components"`
	Contexts struct {
		Mode     string   `json:"mode"`
		Inferred []string `json:"inferred"`
		Observed []string `json:"observed"`
	} `json:"contexts"`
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
