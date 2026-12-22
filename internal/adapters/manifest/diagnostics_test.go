package manifest_test

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	adaptermanifest "github.com/soulcodex/valado/internal/adapters/manifest"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func TestDiagnosticsStayLogicalAndPathSafe(t *testing.T) {
	root := t.TempDir()
	contents := `apiVersion: valado.soulcodex.link/v1alpha1
components:
  application: {paths: ["/absolute"]}
rules: []
limits: {max_findings: 10}
`
	config := filepath.Join(root, "valado.yaml")
	if err := os.WriteFile(config, []byte(contents), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	target, err := domainpolicy.NewRepositoryTarget(root, config, "valado.yaml")
	if err != nil {
		t.Fatalf("NewRepositoryTarget: %v", err)
	}

	_, err = adaptermanifest.Compile(t.Context(), target, evaluationTime)
	diagnostic := requireFailure(t, err, "invalid-selector")

	if got := diagnostic.Provenance.String(); got != "valado.yaml" {
		t.Fatalf("diagnostic provenance = %q, want valado.yaml", got)
	}
	if diagnostic.Line < 1 || diagnostic.Column < 1 {
		t.Fatalf("diagnostic location = %d:%d, want a logical line and column",
			diagnostic.Line, diagnostic.Column)
	}
	if strings.Contains(err.Error(), root) {
		t.Fatalf("diagnostic exposed the absolute root: %v", err)
	}
	if strings.Contains(err.Error(), "jsonschema") || strings.Contains(err.Error(), "yaml: unmarshal") {
		t.Fatalf("diagnostic exposed a raw parser error: %v", err)
	}
}

func TestCompileDoesNotUseNetwork(t *testing.T) {
	original := http.DefaultTransport
	requests := 0
	http.DefaultTransport = roundTripperFunc(func(*http.Request) (*http.Response, error) {
		requests++
		return nil, errors.New("network disabled")
	})
	t.Cleanup(func() { http.DefaultTransport = original })

	if _, err := compile(t, validManifest); err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if requests != 0 {
		t.Fatalf("Compile issued %d network requests", requests)
	}
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}
