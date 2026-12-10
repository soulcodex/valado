package cobracli

import (
	"fmt"
	"os"

	"github.com/soulcodex/valado/internal/application/changeguard"
	"github.com/soulcodex/valado/internal/application/check"
	"github.com/soulcodex/valado/internal/application/configcheck"
	"github.com/soulcodex/valado/internal/application/explain"
	"github.com/soulcodex/valado/internal/application/policydiff"
	"github.com/soulcodex/valado/internal/application/port"
	"github.com/spf13/cobra"
)

// SelectionConsumers are the existing checking use cases for one analysis
// selection.
type SelectionConsumers struct {
	ConfigCheck *configcheck.ConfigCheck
	Check       *check.Check
	PolicyDiff  *policydiff.Diff
	Explain     *explain.Explain
	Guard       *changeguard.Guard
	Expected    changeguard.ExpectedContext
}

// SelectionFactory owns one composition choice per invocation.
type SelectionFactory interface {
	Select(port.AnalysisSelection, []string) (SelectionConsumers, error)
}

func addSelectionFlags(command *cobra.Command) {
	command.Flags().String("adapter", string(port.AnalysisLanguageGo), "analysis adapter: go or typescript")
	command.Flags().StringArray("project", nil, "typescript project file relative to the repository root (repeatable)")
}

// sliceValue exposes the framework's raw repeated values. GetStringArray
// round-trips through CSV and can drop one explicit empty entry.
type sliceValue interface {
	GetSlice() []string
}

func analysisSelection(command *cobra.Command) (port.AnalysisSelection, error) {
	adapter, err := command.Flags().GetString("adapter")
	if err != nil {
		return port.AnalysisSelection{}, errInvalidInvocation
	}
	flag := command.Flags().Lookup("project")
	if flag == nil {
		return port.AnalysisSelection{}, errInvalidInvocation
	}
	projects, ok := flag.Value.(sliceValue)
	if !ok {
		return port.AnalysisSelection{}, errInvalidInvocation
	}
	selection, err := port.NewAnalysisSelection(port.AnalysisLanguage(adapter), projects.GetSlice())
	if err != nil {
		return port.AnalysisSelection{}, errInvalidInvocation
	}
	return selection, nil
}

func (c *Command) selectionConsumers(
	selection port.AnalysisSelection,
	subjectRoots []string,
) (SelectionConsumers, error) {
	consumers, err := c.factory.Select(selection, subjectRoots)
	if err != nil {
		return SelectionConsumers{}, fmt.Errorf("%w: select analysis consumers", errExecution)
	}
	return consumers, nil
}

func subjectRoots(roots ...string) []string {
	result := make([]string, 0, len(roots))
	for _, root := range roots {
		if root == "" {
			workingDirectory, err := os.Getwd()
			if err != nil {
				continue
			}
			root = workingDirectory
		}
		result = append(result, root)
	}
	return result
}
