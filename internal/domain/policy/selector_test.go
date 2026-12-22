package policy_test

import (
	"testing"

	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func mustLogicalPath(t *testing.T, value string) domainpolicy.LogicalPath {
	t.Helper()
	p, err := domainpolicy.NewLogicalPath(value)
	if err != nil {
		t.Fatalf("NewLogicalPath(%q): %v", value, err)
	}
	return p
}

func mustSelector(t *testing.T, value string) domainpolicy.Selector {
	t.Helper()
	s, err := domainpolicy.ParseSelector(value)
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
				t.Fatalf("context = %q, %v, want %q, true", context, hasContext, tt.capture)
			}
		})
	}
}

func TestRootLogicalPathIsDistinctFromZeroAndFilePaths(t *testing.T) {
	root := domainpolicy.NewRootLogicalPath()
	if root.IsZero() {
		t.Fatal("root logical path is zero")
	}
	if !root.IsRoot() {
		t.Fatal("root logical path is not reported as the root")
	}
	if root.String() != "." {
		t.Fatalf("root logical path = %q, want .", root)
	}
	if len(root.Segments()) != 0 {
		t.Fatalf("root segments = %v, want none", root.Segments())
	}
	if _, err := domainpolicy.NewLogicalPath("."); err == nil {
		t.Fatal("ordinary logical path constructor accepted the root value")
	}
	if _, err := domainpolicy.NewLogicalPath(""); err == nil {
		t.Fatal("ordinary logical path constructor accepted the zero value")
	}
	if mustLogicalPath(t, "internal/app").IsRoot() {
		t.Fatal("ordinary logical path is reported as the root")
	}
}

func TestSelectorMatchesRootUnit(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		root    bool
		path    string
		want    bool
	}{
		{name: "root selector matches root", pattern: ".", root: true, want: true},
		{name: "root selector does not match child", pattern: ".", path: "internal/app", want: false},
		{name: "globstar matches root", pattern: "**", root: true, want: true},
		{name: "globstar matches child", pattern: "**", path: "internal/app", want: true},
		{name: "star does not match root", pattern: "*", root: true, want: false},
		{name: "star matches one child segment", pattern: "*", path: "internal", want: true},
		{name: "capture does not match root", pattern: "{context}", root: true, want: false},
		{name: "capture suffix does not match root", pattern: "{context}/**", root: true, want: false},
		{name: "literal prefix does not match root", pattern: "foo/**", root: true, want: false},
		{name: "literal prefix matches itself", pattern: "foo/**", path: "foo", want: true},
		{name: "literal prefix matches child", pattern: "foo/**", path: "foo/bar", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := domainpolicy.NewRootLogicalPath()
			if !tt.root {
				path = mustLogicalPath(t, tt.path)
			}
			selector := mustSelector(t, tt.pattern)
			match, ok := selector.Match(path)
			if ok != tt.want {
				t.Fatalf("Match(%q, %q) = %v, want %v", tt.pattern, path, ok, tt.want)
			}
			if len(match.Captures()) != 0 {
				t.Fatalf("root match captured %v", match.Captures())
			}
			if _, hasContext := match.Context(); hasContext {
				t.Fatal("root selector invented a context")
			}
		})
	}
}

func TestRootSelectorGrammar(t *testing.T) {
	selector, err := domainpolicy.ParseSelector(".")
	if err != nil {
		t.Fatalf("ParseSelector(.): %v", err)
	}
	if selector.String() != "." || len(selector.Captures()) != 0 {
		t.Fatalf("root selector = %q captures %v", selector, selector.Captures())
	}

	invalid := []string{
		"./x",
		"x/.",
		"x/./y",
		"..",
		"../x",
		"x/..",
		"x/../y",
	}
	for _, value := range invalid {
		t.Run(value, func(t *testing.T) {
			if _, err := domainpolicy.ParseSelector(value); err == nil {
				t.Fatalf("ParseSelector(%q) succeeded", value)
			}
		})
	}
}

func TestSelectorsRequireNFC(t *testing.T) {
	const (
		nfc        = "internal/caf\u00e9"
		decomposed = "internal/cafe\u0301"
	)

	if _, err := domainpolicy.NewLogicalPath(nfc); err != nil {
		t.Fatalf("NFC logical path rejected: %v", err)
	}
	if _, err := domainpolicy.NewLogicalPath(decomposed); err == nil {
		t.Fatal("decomposed logical path was accepted")
	}
	selector := mustSelector(t, nfc)
	if _, ok := selector.Match(mustLogicalPath(t, nfc)); !ok {
		t.Fatal("NFC selector did not match its NFC path")
	}
	if _, err := domainpolicy.ParseSelector(decomposed); err == nil {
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
			if _, err := domainpolicy.ParseSelector(value); err == nil {
				t.Fatalf("ParseSelector(%q) succeeded", value)
			}
		})
	}
}

func TestParseSelectorRejectsInvalidUTF8(t *testing.T) {
	value := string([]byte{'i', 'n', 't', 'e', 'r', 'n', 'a', 'l', '/', 0xff})
	if _, err := domainpolicy.ParseSelector(value); err == nil {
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
			if _, err := domainpolicy.NewLogicalPath(value); err == nil {
				t.Fatalf("NewLogicalPath(%q) succeeded", value)
			}
		})
	}
}
