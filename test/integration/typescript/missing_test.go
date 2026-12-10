//go:build valado_dev

package typescript_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	typescript "github.com/soulcodex/valado/internal/adapters/analysis/typescript"
	appanalysis "github.com/soulcodex/valado/internal/application/analysis"
	"github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

func TestCheckoutCollectorMissingManifestProbeStates(t *testing.T) {
	checkout := os.Getenv("VALADO_DEVELOPMENT_CHECKOUT")
	if checkout == "" {
		t.Skip("VALADO_DEVELOPMENT_CHECKOUT is not set")
	}
	if !filepath.IsAbs(checkout) {
		t.Fatalf("VALADO_DEVELOPMENT_CHECKOUT = %q, want an absolute checkout", checkout)
	}
	prepareCollector(t, checkout)
	selection, err := port.NewAnalysisSelection(port.AnalysisLanguageTypeScript, nil)
	if err != nil {
		t.Fatalf("analysis selection: %v", err)
	}
	for name, link := range map[string]string{
		"ordinary": "",
		"relative": "missing.json",
		"absolute": "absolute",
	} {
		t.Run(name, func(t *testing.T) {
			root := missingProbeRepository(t, link)
			adapter, err := typescript.NewCheckout(checkout, selection)
			if err != nil {
				t.Fatalf("NewCheckout: %v", err)
			}
			verifier, err := appanalysis.NewVerifier(
				appanalysis.Options{QueueLimit: 4096},
				func(context.Context, domainanalysis.AnalysisRecord) error { return nil },
			)
			if err != nil {
				t.Fatalf("new verifier: %v", err)
			}
			summary, err := verifier.Verify(context.Background(), adapter, request(t, root))
			if err != nil {
				t.Fatalf("verify missing probe: %v", err)
			}
			if counts := summary.Counts(); counts.Units() != 1 || counts.Diagnostics() != 0 {
				t.Fatalf("counts = %+v, want one source and no diagnostics", counts)
			}
		})
	}
}

func missingProbeRepository(t *testing.T, link string) string {
	t.Helper()
	root := t.TempDir()
	write(t, filepath.Join(root, "tsconfig.json"),
		"{\"compilerOptions\":{\"module\":\"node16\",\"moduleResolution\":\"node16\"},\"include\":[\"src/**/*.ts\"]}\n")
	write(t, filepath.Join(root, "src", "main.ts"), "export const value = 1;\n")
	if link == "" {
		return root
	}
	target := link
	if link == "absolute" {
		canonical, err := filepath.EvalSymlinks(root)
		if err != nil {
			t.Fatalf("canonicalize root: %v", err)
		}
		target = filepath.Join(canonical, "missing-package.json")
	}
	if err := os.Symlink(target, filepath.Join(root, "src", "package.json")); err != nil {
		t.Fatalf("create dangling manifest: %v", err)
	}
	return root
}
