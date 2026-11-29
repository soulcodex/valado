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
	Result     string `json:"result"`
	PolicyHash string `json:"policyHash"`
	Config     *struct {
		Path string `json:"path"`
	} `json:"config"`
	Summary struct {
		Units         int `json:"units"`
		Edges         int `json:"edges"`
		Incomplete    int `json:"incomplete"`
		InvalidPolicy int `json:"invalidPolicy"`
	} `json:"summary"`
	Findings []struct {
		Code     string `json:"code"`
		Location *struct {
			Path string `json:"path"`
			Line int    `json:"line"`
		} `json:"location"`
	} `json:"findings"`
}

func decodeResult(t *testing.T, output string) checkResult {
	t.Helper()
	var result checkResult
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("decode JSON result: %v\n%s", err, output)
	}
	return result
}
