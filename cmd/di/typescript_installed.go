package di

import (
	"context"
	"os"

	adaptertypescriptanalysis "github.com/soulcodex/valado/internal/adapters/analysis/typescript"
	applicationanalysisport "github.com/soulcodex/valado/internal/application/port"
	"github.com/soulcodex/valado/internal/pkg/buildversion"
)

func typeScriptAdapter(
	ctx context.Context,
	version buildversion.Version,
	selection applicationanalysisport.AnalysisSelection,
	subjectRoots []string,
) (*adaptertypescriptanalysis.Adapter, error) {
	executable, err := os.Executable()
	if err != nil {
		executable = ""
	}
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}
	family := adaptertypescriptanalysis.FamilyDirectory(ctx, adaptertypescriptanalysis.FamilyConfig{
		Executable:  executable,
		XDGDataHome: os.Getenv("XDG_DATA_HOME"),
		Home:        home,
	})
	return adaptertypescriptanalysis.NewInstalled(family, version, selection, subjectRoots...)
}
