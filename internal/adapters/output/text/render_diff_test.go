package textoutput_test

import (
	"bytes"
	"fmt"
	"testing"

	adaptertextoutput "github.com/soulcodex/valado/internal/adapters/output/text"
	applicationpolicydiff "github.com/soulcodex/valado/internal/application/policydiff"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

func TestRenderPolicyDiffFromTypedResult(t *testing.T) {
	equivalent := false
	result, err := applicationpolicydiff.NewResult(applicationpolicydiff.ResultInput{
		State:         domainanalysis.StatePass,
		BaseHash:      testPolicyHash(t),
		CandidateHash: testPolicyHash(t),
		Equivalent:    &equivalent,
		ChangeCount:   3,
		Changes: []applicationpolicydiff.Change{{
			Action:   applicationpolicydiff.ActionChanged,
			Entity:   applicationpolicydiff.EntityLimits,
			Identity: "limits",
			Before:   &applicationpolicydiff.Fragment{Limits: &applicationpolicydiff.LimitsFragment{MaxFindings: 10}},
			After:    &applicationpolicydiff.Fragment{Limits: &applicationpolicydiff.LimitsFragment{MaxFindings: 11}},
		}, {
			Action:   applicationpolicydiff.ActionChanged,
			Entity:   applicationpolicydiff.EntityContexts,
			Identity: "contexts",
			Before:   &applicationpolicydiff.Fragment{Contexts: &applicationpolicydiff.ContextsFragment{Mode: "inferred", Values: []string{}}},
			After:    &applicationpolicydiff.Fragment{Contexts: &applicationpolicydiff.ContextsFragment{Mode: "declared", Values: []string{"accounts"}}},
		}},
	})
	if err != nil {
		t.Fatalf("NewResult: %v", err)
	}
	var output bytes.Buffer
	if err := (adaptertextoutput.Renderer{}).RenderDiff(&output, result); err != nil {
		t.Fatalf("RenderDiff: %v", err)
	}
	want := "policy diff: pass\n" +
		"equivalent: false\n" +
		fmt.Sprintf("base: %s\n", testPolicyHash(t)) +
		fmt.Sprintf("candidate: %s\n", testPolicyHash(t)) +
		"summary: changes=3 truncated=true\n" +
		"changes:\n" +
		"- changed limits limits\n" +
		"  before: limits max-findings=10\n" +
		"  after: limits max-findings=11\n" +
		"- changed contexts contexts\n" +
		"  before: contexts mode=inferred values=[]\n" +
		"  after: contexts mode=declared values=[accounts]\n" +
		"findings: none\n"
	if output.String() != want {
		t.Fatalf("text output =\n%s\nwant\n%s", output.String(), want)
	}
}

func TestRenderPolicyDiffNonPassFromTypedResult(t *testing.T) {
	result, err := applicationpolicydiff.NewResult(applicationpolicydiff.ResultInput{
		State: domainanalysis.StateIncomplete,
		Findings: []applicationpolicydiff.Finding{{
			Side:    applicationpolicydiff.SideCandidate,
			State:   domainanalysis.StateIncomplete,
			Code:    mustCode(t, "root-module-missing"),
			Message: mustMessage(t, "the root module is unavailable"),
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
	if err := (adaptertextoutput.Renderer{}).RenderDiff(&output, result); err != nil {
		t.Fatalf("RenderDiff: %v", err)
	}
	want := "policy diff: incomplete\n" +
		"summary: changes=0 truncated=false\n" +
		"changes: none\n" +
		"findings:\n" +
		"- candidate incomplete root-module-missing: the root module is unavailable\n" +
		"  at valado.yaml:1\n"
	if output.String() != want {
		t.Fatalf("text output =\n%s\nwant\n%s", output.String(), want)
	}
}
