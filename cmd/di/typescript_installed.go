package di

import (
	"context"
	"os"

	typescript "github.com/soulcodex/valado/internal/adapters/analysis/typescript"
	"github.com/soulcodex/valado/internal/application/port"
	"github.com/soulcodex/valado/internal/pkg/buildversion"
)

func typeScriptAdapter(
	ctx context.Context,
	version buildversion.Version,
	selection port.AnalysisSelection,
	subjectRoots []string,
) (*typescript.Adapter, error) {
	executable, err := os.Executable()
	if err != nil {
		executable = ""
	}
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}
	family := typescript.FamilyDirectory(ctx, typescript.FamilyConfig{
		Executable:  executable,
		XDGDataHome: os.Getenv("XDG_DATA_HOME"),
		Home:        home,
	})
	return typescript.NewInstalled(family, version, selection, subjectRoots...)
}
