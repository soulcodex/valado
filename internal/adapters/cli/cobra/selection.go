package cobracli

import (
	"fmt"
	"os"

	applicationchangeguard "github.com/soulcodex/valado/internal/application/changeguard"
	applicationcheck "github.com/soulcodex/valado/internal/application/check"
	applicationconfigcheck "github.com/soulcodex/valado/internal/application/configcheck"
	applicationexplain "github.com/soulcodex/valado/internal/application/explain"
	applicationpolicydiff "github.com/soulcodex/valado/internal/application/policydiff"
	applicationanalysisport "github.com/soulcodex/valado/internal/application/port"
	"github.com/spf13/cobra"
)

// SelectionConsumers are the existing checking use cases for one analysis
// selection.
type SelectionConsumers struct {
	ConfigCheck *applicationconfigcheck.ConfigCheck
	Check       *applicationcheck.Check
	PolicyDiff  *applicationpolicydiff.Diff
	Explain     *applicationexplain.Explain
	Guard       *applicationchangeguard.Guard
	Expected    applicationchangeguard.ExpectedContext
}

// SelectionFactory owns one composition choice per invocation.
type SelectionFactory interface {
	Select(applicationanalysisport.AnalysisSelection, []string) (SelectionConsumers, error)
}

func addSelectionFlags(command *cobra.Command) {
	command.Flags().String("adapter", string(applicationanalysisport.AnalysisLanguageGo), "analysis adapter: go or typescript")
	command.Flags().StringArray("project", nil, "typescript project file relative to the repository root (repeatable)")
}

// sliceValue exposes the framework's raw repeated values. GetStringArray
// round-trips through CSV and can drop one explicit empty entry.
type sliceValue interface {
	GetSlice() []string
}

func analysisSelection(command *cobra.Command) (applicationanalysisport.AnalysisSelection, error) {
	adapter, err := command.Flags().GetString("adapter")
	if err != nil {
		return applicationanalysisport.AnalysisSelection{}, errInvalidInvocation
	}
	flag := command.Flags().Lookup("project")
	if flag == nil {
		return applicationanalysisport.AnalysisSelection{}, errInvalidInvocation
	}
	projects, ok := flag.Value.(sliceValue)
	if !ok {
		return applicationanalysisport.AnalysisSelection{}, errInvalidInvocation
	}
	selection, err := applicationanalysisport.NewAnalysisSelection(applicationanalysisport.AnalysisLanguage(adapter), projects.GetSlice())
	if err != nil {
		return applicationanalysisport.AnalysisSelection{}, errInvalidInvocation
	}
	return selection, nil
}

func (c *Command) selectionConsumers(
	selection applicationanalysisport.AnalysisSelection,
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
