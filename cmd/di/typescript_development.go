//go:build valado_dev

package di

import (
	"errors"
	"os"

	typescript "github.com/soulcodex/valado/internal/adapters/analysis/typescript"
	"github.com/soulcodex/valado/internal/application/port"
	"github.com/soulcodex/valado/internal/pkg/buildversion"
)

func hooksTypeScriptAllowed() error {
	return errors.New("TypeScript development builds cannot enroll or replay installed hooks")
}

func typeScriptAdapter(
	_ buildversion.Version,
	selection port.AnalysisSelection,
	_ []string,
) (*typescript.Adapter, error) {
	return typescript.NewCheckout(os.Getenv("VALADO_DEVELOPMENT_CHECKOUT"), selection)
}
