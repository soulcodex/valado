package policy_test

import (
	"testing"

	"github.com/soulcodex/valado/internal/domain/policy"
)

func mustLogicalPath(t *testing.T, value string) policy.LogicalPath {
	t.Helper()
	p, err := policy.NewLogicalPath(value)
	if err != nil {
		t.Fatalf("NewLogicalPath(%q): %v", value, err)
	}
	return p
}

func mustSelector(t *testing.T, value string) policy.Selector {
	t.Helper()
	s, err := policy.ParseSelector(value)
	if err != nil {
		t.Fatalf("ParseSelector(%q): %v", value, err)
	}
	return s
}

func TestSelectorMatching(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		path    string
		want    bool
		capture string
	}{
		{name: "literal exact", pattern: "internal/domain", path: "internal/domain", want: true},
		{name: "literal is anchored", pattern: "internal/domain", path: "internal/domain/nested", want: false},
		{name: "literal is case sensitive", pattern: "internal/Domain", path: "internal/domain", want: false},
		{name: "star matches one segment", pattern: "internal/*/domain", path: "internal/user/domain", want: true},
		{name: "star requires a segment", pattern: "internal/*/domain", path: "internal/domain", want: false},
		{name: "star does not cross segments", pattern: "internal/*/domain", path: "internal/user/domain/core", want: false},
		{name: "globstar matches zero segments", pattern: "internal/**/domain", path: "internal/domain", want: true},
		{name: "globstar matches one segment", pattern: "internal/**/domain", path: "internal/user/domain", want: true},
		{name: "globstar matches many segments", pattern: "internal/**/domain", path: "internal/user/deep/domain", want: true},
		{name: "globstar suffix", pattern: "internal/**", path: "internal/user/domain", want: true},
		{name: "globstar whole path", pattern: "**", path: "internal/user/domain", want: true},
		{name: "capture binds a segment", pattern: "internal/{context}/domain", path: "internal/accounts/domain", want: true, capture: "accounts"},
		{name: "capture preserves case", pattern: "internal/{context}/domain", path: "internal/Accounts/domain", want: true, capture: "Accounts"},
		{name: "capture preserves NFC value", pattern: "internal/{context}/domain", path: "internal/caf\u00e9/domain", want: true, capture: "caf\u00e9"},
		{name: "capture with kebab name", pattern: "internal/{source-ctx}/domain", path: "internal/accounts/domain", want: true},
		{name: "capture does not cross segments", pattern: "internal/{context}/domain", path: "internal/accounts/team/domain", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			selector := mustSelector(t, tt.pattern)
			match, ok := selector.Match(mustLogicalPath(t, tt.path))
			if ok != tt.want {
				t.Fatalf("Match(%q, %q) = %v, want %v", tt.pattern, tt.path, ok, tt.want)
			}
			if !ok {
				return
			}
			context, hasContext := match.Context()
			if tt.capture == "" {
				if hasContext {
					t.Fatalf("unexpected context capture %q", context)
				}
				return
			}
			if !hasContext || context.String() != tt.capture {
				t.Fatalf("context = %q, %v; want %q, true", context, hasContext, tt.capture)
			}
		})
	}
}

func TestSelectorsOverlap(t *testing.T) {
	path := mustLogicalPath(t, "internal/accounts/domain")
	selectors := []policy.Selector{
		mustSelector(t, "internal/{context}/domain"),
		mustSelector(t, "internal/**/domain"),
	}

	matches := 0
	for _, selector := range selectors {
		if _, ok := selector.Match(path); ok {
			matches++
		}
	}
	if matches != 2 {
		t.Fatalf("path matched %d selectors, want 2", matches)
	}
}

func TestSelectorsRequireNFC(t *testing.T) {
	const (
		nfc        = "internal/caf\u00e9"
		decomposed = "internal/cafe\u0301"
	)

	if _, err := policy.NewLogicalPath(nfc); err != nil {
		t.Fatalf("NFC logical path rejected: %v", err)
	}
	if _, err := policy.NewLogicalPath(decomposed); err == nil {
		t.Fatal("decomposed logical path was accepted")
	}
	selector := mustSelector(t, nfc)
	if _, ok := selector.Match(mustLogicalPath(t, nfc)); !ok {
		t.Fatal("NFC selector did not match its NFC path")
	}
	if _, err := policy.ParseSelector(decomposed); err == nil {
		t.Fatal("decomposed selector was accepted")
	}
}

func TestParseSelectorRejectsProhibitedGrammar(t *testing.T) {
	invalid := []string{
		"",
		"/internal/domain",
		"internal\\domain",
		"C:/internal",
		"internal/*x",
		"internal/x*",
		"internal/**x",
		"internal/x**",
		"internal/?x",
		"internal/[a]",
		"internal/!domain",
		"internal/.",
		"internal/..",
		"internal//domain",
		"internal/{context}x",
		"internal/x{context}",
		"internal/{context}/{context}",
		"internal/{Context}",
		"internal/{}",
		"internal/{context",
		"internal/context}",
	}

	for _, value := range invalid {
		t.Run(value, func(t *testing.T) {
			if _, err := policy.ParseSelector(value); err == nil {
				t.Fatalf("ParseSelector(%q) succeeded", value)
			}
		})
	}
}

func TestParseSelectorRejectsInvalidUTF8(t *testing.T) {
	value := string([]byte{'i', 'n', 't', 'e', 'r', 'n', 'a', 'l', '/', 0xff})
	if _, err := policy.ParseSelector(value); err == nil {
		t.Fatal("invalid UTF-8 selector succeeded")
	}
}

func TestLogicalPathRejectsUnsafeInput(t *testing.T) {
	invalid := []string{
		"",
		"/absolute",
		"C:/absolute",
		"internal\\windows",
		"internal//domain",
		"internal/./domain",
		"internal/../domain",
		"internal/domain/",
		string([]byte{'i', 0xff}),
	}

	for _, value := range invalid {
		t.Run(value, func(t *testing.T) {
			if _, err := policy.NewLogicalPath(value); err == nil {
				t.Fatalf("NewLogicalPath(%q) succeeded", value)
			}
		})
	}
}
