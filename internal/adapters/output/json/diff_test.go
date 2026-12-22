package jsonoutput_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	adapterjsonoutput "github.com/soulcodex/valado/internal/adapters/output/json"
	applicationpolicydiff "github.com/soulcodex/valado/internal/application/policydiff"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

func diffResult(t *testing.T, changeCount int, changes []applicationpolicydiff.Change) applicationpolicydiff.Result {
	t.Helper()
	equivalent := false
	result, err := applicationpolicydiff.NewResult(applicationpolicydiff.ResultInput{
		State:         domainanalysis.StatePass,
		BaseHash:      testPolicyHash(t),
		CandidateHash: testPolicyHash(t),
		Equivalent:    &equivalent,
		Changes:       changes,
		ChangeCount:   changeCount,
	})
	if err != nil {
		t.Fatalf("NewResult: %v", err)
	}
	return result
}

func TestRenderPolicyDiffUsesCanonicalSafeJSON(t *testing.T) {
	result := diffResult(t, 1, []applicationpolicydiff.Change{{
		Action:   applicationpolicydiff.ActionChanged,
		Entity:   applicationpolicydiff.EntityLimits,
		Identity: "limits",
		Before:   &applicationpolicydiff.Fragment{Limits: &applicationpolicydiff.LimitsFragment{MaxFindings: 10}},
		After:    &applicationpolicydiff.Fragment{Limits: &applicationpolicydiff.LimitsFragment{MaxFindings: 11}},
	}})
	var output bytes.Buffer
	if err := (adapterjsonoutput.Renderer{}).RenderDiff(&output, result); err != nil {
		t.Fatalf("RenderDiff: %v", err)
	}
	if !strings.Contains(output.String(), `"kind":"PolicyDiffResult"`) ||
		!strings.Contains(output.String(), `"equivalent":false`) ||
		!strings.Contains(output.String(), `"summary":{"changes":1,"truncated":false}`) ||
		!strings.Contains(output.String(), `"before":{"limits":{"maxFindings":10}}`) ||
		!strings.Contains(output.String(), `"after":{"limits":{"maxFindings":11}}`) ||
		!strings.Contains(output.String(), `"action":"changed"`) {
		t.Fatalf("JSON output = %s", output.String())
	}
	if strings.Contains(output.String(), `"findings":null`) ||
		strings.Contains(output.String(), `"changes":null`) {
		t.Fatalf("JSON output contains null arrays: %s", output.String())
	}
	var decoded map[string]any
	if err := json.Unmarshal(output.Bytes(), &decoded); err != nil {
		t.Fatalf("decode JSON: %v", err)
	}
	if decoded["apiVersion"] != "valado.soulcodex.link/v1alpha1" ||
		decoded["kind"] != "PolicyDiffResult" || decoded["result"] != "pass" {
		t.Fatalf("decoded envelope = %+v", decoded)
	}
	if changes, ok := decoded["changes"].([]any); !ok || len(changes) != 1 {
		t.Fatalf("decoded changes = %+v", decoded["changes"])
	}
	if findings, ok := decoded["findings"].([]any); !ok || len(findings) != 0 {
		t.Fatalf("decoded findings = %+v", decoded["findings"])
	}
}

func TestRenderPolicyDiffBoundsAndFingerprints(t *testing.T) {
	result := diffResult(t, 5, []applicationpolicydiff.Change{{
		Action:   applicationpolicydiff.ActionChanged,
		Entity:   applicationpolicydiff.EntityCapability,
		Identity: "run-entrypoint",
		Before: &applicationpolicydiff.Fragment{Capability: &applicationpolicydiff.CapabilityFragment{
			Name:          "run-entrypoint",
			Target:        "app",
			Package:       "example.com/app/internal/app",
			Functions:     []string{"Run"},
			ReasonHash:    "aaaa",
			OwnerHash:     "bbbb",
			ReferenceHash: "cccc",
		}},
		After: &applicationpolicydiff.Fragment{Capability: &applicationpolicydiff.CapabilityFragment{
			Name:          "run-entrypoint",
			Target:        "app",
			Package:       "example.com/app/internal/app",
			Functions:     []string{"Run"},
			ReasonHash:    "dddd",
			OwnerHash:     "bbbb",
			ReferenceHash: "cccc",
		}},
	}})
	var output bytes.Buffer
	if err := (adapterjsonoutput.Renderer{}).RenderDiff(&output, result); err != nil {
		t.Fatalf("RenderDiff: %v", err)
	}
	if !strings.Contains(output.String(), `"summary":{"changes":5,"truncated":true}`) {
		t.Fatalf("summary is not bounded: %s", output.String())
	}
	if !strings.Contains(output.String(), `"reasonHash":"aaaa"`) ||
		strings.Contains(output.String(), "secret") {
		t.Fatalf("capability metadata was not projected safely: %s", output.String())
	}
}

func TestRenderPolicyDiffNonPassCarriesSideFindingsOnly(t *testing.T) {
	message := mustMessage(t, "the policy file resolves outside the repository root")
	result, err := applicationpolicydiff.NewResult(applicationpolicydiff.ResultInput{
		State: domainanalysis.StateIncomplete,
		Findings: []applicationpolicydiff.Finding{{
			Side:    applicationpolicydiff.SideBase,
			State:   domainanalysis.StateIncomplete,
			Code:    mustCode(t, "config-outside-root"),
			Message: message,
			Location: &applicationpolicydiff.Location{
				Path: mustLogicalPath(t, "valado.yaml"),
				Line: 1,
			},
		}},
	})
	if err != nil {
		t.Fatalf("NewResult: %v", err)
	}
	var output bytes.Buffer
	if err := (adapterjsonoutput.Renderer{}).RenderDiff(&output, result); err != nil {
		t.Fatalf("RenderDiff: %v", err)
	}
	if strings.Contains(output.String(), `"equivalent":`) ||
		strings.Contains(output.String(), `"base":`) ||
		strings.Contains(output.String(), `"candidate":`) {
		t.Fatalf("non-pass JSON fabricated comparison data: %s", output.String())
	}
	if !strings.Contains(output.String(), `"changes":[]`) ||
		!strings.Contains(output.String(), `"summary":{"changes":0,"truncated":false}`) ||
		!strings.Contains(output.String(), `"side":"base"`) {
		t.Fatalf("JSON output = %s", output.String())
	}
}
