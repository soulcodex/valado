package textoutput_test

import (
	"bytes"
	"fmt"
	"testing"

	textoutput "github.com/soulcodex/valado/internal/adapters/output/text"
	"github.com/soulcodex/valado/internal/application/policydiff"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

func TestRenderPolicyDiffFromTypedResult(t *testing.T) {
	equivalent := false
	result, err := policydiff.NewResult(policydiff.ResultInput{
		State:         domainanalysis.StatePass,
		BaseHash:      testPolicyHash(t),
		CandidateHash: testPolicyHash(t),
		Equivalent:    &equivalent,
		ChangeCount:   3,
		Changes: []policydiff.Change{{
			Action:   policydiff.ActionChanged,
			Entity:   policydiff.EntityLimits,
			Identity: "limits",
			Before:   &policydiff.Fragment{Limits: &policydiff.LimitsFragment{MaxFindings: 10}},
			After:    &policydiff.Fragment{Limits: &policydiff.LimitsFragment{MaxFindings: 11}},
		}, {
			Action:   policydiff.ActionChanged,
			Entity:   policydiff.EntityContexts,
			Identity: "contexts",
			Before:   &policydiff.Fragment{Contexts: &policydiff.ContextsFragment{Mode: "inferred", Values: []string{}}},
			After:    &policydiff.Fragment{Contexts: &policydiff.ContextsFragment{Mode: "declared", Values: []string{"accounts"}}},
		}},
	})
	if err != nil {
		t.Fatalf("NewResult: %v", err)
	}
	var output bytes.Buffer
	if err := (textoutput.Renderer{}).RenderDiff(&output, result); err != nil {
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
	result, err := policydiff.NewResult(policydiff.ResultInput{
		State: domainanalysis.StateIncomplete,
		Findings: []policydiff.Finding{{
			Side:    policydiff.SideCandidate,
			State:   domainanalysis.StateIncomplete,
			Code:    mustCode(t, "root-module-missing"),
			Message: mustMessage(t, "the root module is unavailable"),
			Location: &policydiff.Location{
				Path: mustLogicalPath(t, "valado.yaml"),
				Line: 1,
			},
		}},
	})
	if err != nil {
		t.Fatalf("NewResult: %v", err)
	}
	var output bytes.Buffer
	if err := (textoutput.Renderer{}).RenderDiff(&output, result); err != nil {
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
