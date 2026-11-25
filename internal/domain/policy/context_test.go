package policy_test

import (
	"testing"

	"github.com/soulcodex/valado/internal/domain/policy"
)

func TestContextValuePreservesObservedSegment(t *testing.T) {
	for _, value := range []string{"accounts", "Accounts", "team-a", "caf\u00e9"} {
		context, err := policy.NewContextValue(value)
		if err != nil {
			t.Fatalf("NewContextValue(%q): %v", value, err)
		}
		if context.String() != value {
			t.Fatalf("NewContextValue(%q).String() = %q, want the observed value", value, context)
		}
	}
}

func TestContextValueRejectsUnsafeSegments(t *testing.T) {
	const decomposed = "cafe\u0301"
	invalid := []string{
		"",
		".",
		"..",
		"accounts/identity",
		"accounts\\identity",
		"line\nbreak",
		"nul\x00byte",
		decomposed,
		string([]byte{'a', 0xff}),
	}
	for _, value := range invalid {
		t.Run(value, func(t *testing.T) {
			if _, err := policy.NewContextValue(value); err == nil {
				t.Fatalf("NewContextValue(%q) succeeded", value)
			}
		})
	}
}

func TestDeclaredContextsCompareObservedValuesExactly(t *testing.T) {
	accounts, err := policy.NewContextName("accounts")
	if err != nil {
		t.Fatalf("NewContextName: %v", err)
	}
	contexts, err := policy.DeclareContexts([]policy.ContextName{accounts})
	if err != nil {
		t.Fatalf("DeclareContexts: %v", err)
	}

	exact, err := policy.NewContextValue("accounts")
	if err != nil {
		t.Fatalf("NewContextValue: %v", err)
	}
	if !contexts.Declares(exact) {
		t.Fatal("exact declared context was not recognized")
	}

	differentCase, err := policy.NewContextValue("Accounts")
	if err != nil {
		t.Fatalf("NewContextValue: %v", err)
	}
	if contexts.Declares(differentCase) {
		t.Fatal("context membership ignored case")
	}

	inferred := policy.InferContexts()
	if inferred.Declares(exact) {
		t.Fatal("inference mode claimed a declared context")
	}
}
