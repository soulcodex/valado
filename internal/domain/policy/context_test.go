package policy_test

import (
	"testing"

	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func TestContextValuePreservesObservedSegment(t *testing.T) {
	for _, value := range []string{"accounts", "Accounts", "team-a", "caf\u00e9"} {
		context, err := domainpolicy.NewContextValue(value)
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
			if _, err := domainpolicy.NewContextValue(value); err == nil {
				t.Fatalf("NewContextValue(%q) succeeded", value)
			}
		})
	}
}

func TestDeclaredContextsCompareObservedValuesExactly(t *testing.T) {
	accounts, err := domainpolicy.NewContextName("accounts")
	if err != nil {
		t.Fatalf("NewContextName: %v", err)
	}
	contexts, err := domainpolicy.DeclareContexts([]domainpolicy.ContextName{accounts})
	if err != nil {
		t.Fatalf("DeclareContexts: %v", err)
	}

	exact, err := domainpolicy.NewContextValue("accounts")
	if err != nil {
		t.Fatalf("NewContextValue: %v", err)
	}
	if !contexts.Declares(exact) {
		t.Fatal("exact declared context was not recognized")
	}

	differentCase, err := domainpolicy.NewContextValue("Accounts")
	if err != nil {
		t.Fatalf("NewContextValue: %v", err)
	}
	if contexts.Declares(differentCase) {
		t.Fatal("context membership ignored case")
	}

	inferred := domainpolicy.InferContexts()
	if inferred.Declares(exact) {
		t.Fatal("inference mode claimed a declared context")
	}
}
