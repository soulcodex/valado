package cobracli

import (
	"errors"
	"fmt"

	applicationchangeguard "github.com/soulcodex/valado/internal/application/changeguard"
	applicationexplain "github.com/soulcodex/valado/internal/application/explain"
	applicationpolicydiff "github.com/soulcodex/valado/internal/application/policydiff"
	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	"github.com/spf13/cobra"
)

func (c *Command) runConfigCheck(command *cobra.Command, args []string) error {
	selection, err := analysisSelection(command)
	if err != nil {
		return err
	}
	format, request, err := commandRequest(command, args)
	if err != nil {
		return err
	}
	renderer := c.configText
	if format == "json" {
		renderer = c.configJSON
	}
	consumers, err := c.selectionConsumers(selection, subjectRoots(request.Root))
	if err != nil {
		return err
	}
	result, err := consumers.ConfigCheck.Check(command.Context(), request)
	if err != nil {
		if errors.Is(err, applicationpolicy.ErrInvalidInvocation) {
			return errInvalidInvocation
		}
		return fmt.Errorf("%w: check configuration", errExecution)
	}
	if err := renderer.Render(command.OutOrStdout(), result); err != nil {
		return fmt.Errorf("%w: render configuration result", errOutput)
	}
	if result.State().IsNonPass() {
		c.exitCode = exitNonPass
	}
	return nil
}

func (c *Command) runCheck(command *cobra.Command, args []string) error {
	selection, err := analysisSelection(command)
	if err != nil {
		return err
	}
	format, request, err := commandRequest(command, args)
	if err != nil {
		return err
	}
	renderer := c.checkText
	if format == "json" {
		renderer = c.checkJSON
	}
	consumers, err := c.selectionConsumers(selection, subjectRoots(request.Root))
	if err != nil {
		return err
	}
	result, err := consumers.Check.Check(command.Context(), request)
	if err != nil {
		if errors.Is(err, applicationpolicy.ErrInvalidInvocation) {
			return errInvalidInvocation
		}
		return fmt.Errorf("%w: check dependencies", errExecution)
	}
	if err := renderer.RenderCheck(command.OutOrStdout(), result); err != nil {
		return fmt.Errorf("%w: render check result", errOutput)
	}
	if result.State().IsNonPass() {
		c.exitCode = exitNonPass
	}
	return nil
}

func (c *Command) runExplain(command *cobra.Command, args []string) error {
	selection, err := analysisSelection(command)
	if err != nil {
		return err
	}
	format, err := command.Flags().GetString("format")
	if err != nil || (format != "text" && format != "json") {
		return errInvalidInvocation
	}
	configFile, err := command.Flags().GetString("config")
	if err != nil {
		return errInvalidInvocation
	}
	request := applicationexplain.Request{
		FindingID: args[0],
		Config:    configFile,
	}
	if len(args) == 2 {
		request.Root = args[1]
	}
	renderer := c.explainText
	if format == "json" {
		renderer = c.explainJSON
	}
	consumers, err := c.selectionConsumers(selection, subjectRoots(request.Root))
	if err != nil {
		return err
	}
	result, err := consumers.Explain.Explain(command.Context(), request)
	if err != nil {
		if errors.Is(err, applicationpolicy.ErrInvalidInvocation) {
			return errInvalidInvocation
		}
		return fmt.Errorf("%w: explain finding", errExecution)
	}
	if err := renderer.RenderExplain(command.OutOrStdout(), result); err != nil {
		return fmt.Errorf("%w: render explain result", errOutput)
	}
	if result.State().IsNonPass() {
		c.exitCode = exitNonPass
	}
	return nil
}

func (c *Command) runPolicyDiff(command *cobra.Command, args []string) error {
	selection, err := analysisSelection(command)
	if err != nil {
		return err
	}
	format, err := command.Flags().GetString("format")
	if err != nil || (format != "text" && format != "json") {
		return errInvalidInvocation
	}
	baseConfig, err := command.Flags().GetString("base-config")
	if err != nil {
		return errInvalidInvocation
	}
	candidateConfig, err := command.Flags().GetString("candidate-config")
	if err != nil {
		return errInvalidInvocation
	}
	renderer := c.diffText
	if format == "json" {
		renderer = c.diffJSON
	}
	consumers, err := c.selectionConsumers(selection, subjectRoots(args[0], args[1]))
	if err != nil {
		return err
	}
	result, err := consumers.PolicyDiff.Compare(command.Context(), applicationpolicydiff.Request{
		BaseRoot:        args[0],
		CandidateRoot:   args[1],
		BaseConfig:      baseConfig,
		CandidateConfig: candidateConfig,
	})
	if err != nil {
		if errors.Is(err, applicationpolicy.ErrInvalidInvocation) {
			return errInvalidInvocation
		}
		return fmt.Errorf("%w: compare policies", errExecution)
	}
	if err := renderer.RenderDiff(command.OutOrStdout(), result); err != nil {
		return fmt.Errorf("%w: render policy diff result", errOutput)
	}
	if result.State().IsNonPass() {
		c.exitCode = exitNonPass
	}
	return nil
}

func (c *Command) runGuard(command *cobra.Command, args []string) error {
	selection, err := analysisSelection(command)
	if err != nil {
		return err
	}
	format, err := command.Flags().GetString("format")
	if err != nil || (format != "text" && format != "json") {
		return errInvalidInvocation
	}
	base, err := command.Flags().GetString("base")
	if err != nil {
		return errInvalidInvocation
	}
	candidate, err := command.Flags().GetString("candidate")
	if err != nil {
		return errInvalidInvocation
	}
	staged, err := command.Flags().GetBool("staged")
	if err != nil {
		return errInvalidInvocation
	}
	configFile, err := command.Flags().GetString("config")
	if err != nil {
		return errInvalidInvocation
	}
	controls, err := command.Flags().GetStringArray("control")
	if err != nil {
		return errInvalidInvocation
	}
	input := applicationchangeguard.RequestInput{
		Base:      base,
		Candidate: candidate,
		Staged:    staged,
		Config:    configFile,
		Controls:  controls,
	}
	if len(args) == 1 {
		input.Root = args[0]
	}
	consumers, err := c.selectionConsumers(selection, subjectRoots(input.Root))
	if err != nil {
		return err
	}
	input.Expected, err = guardExpected(command, selection, consumers)
	if err != nil {
		return err
	}
	request, err := applicationchangeguard.NewRequest(input)
	if err != nil {
		return errInvalidInvocation
	}
	renderer := c.guardText
	if format == "json" {
		renderer = c.guardJSON
	}
	result, err := consumers.Guard.Guard(command.Context(), request)
	if err != nil {
		if errors.Is(err, applicationpolicy.ErrInvalidInvocation) ||
			errors.Is(err, applicationchangeguard.ErrInvalidInvocation) {
			return errInvalidInvocation
		}
		return fmt.Errorf("%w: guard change", errExecution)
	}
	if err := renderer.RenderGuard(command.OutOrStdout(), result); err != nil {
		return fmt.Errorf("%w: render guard result", errOutput)
	}
	if !result.TechnicalReady() {
		c.exitCode = exitNonPass
	}
	return nil
}

func guardExpected(
	command *cobra.Command,
	selection applicationpolicy.AnalysisSelection,
	consumers SelectionConsumers,
) (applicationchangeguard.ExpectedContext, error) {
	if selection.Language() == applicationpolicy.AnalysisLanguageTypeScript {
		for _, name := range []string{"go-version", "goos", "goarch", "cgo"} {
			if command.Flags().Changed(name) {
				return applicationchangeguard.ExpectedContext{}, errInvalidInvocation
			}
		}
		if consumers.Expected.Language() != applicationchangeguard.ContextLanguageTypeScript {
			return applicationchangeguard.ExpectedContext{}, errInvalidInvocation
		}
		return consumers.Expected, nil
	}
	goVersion, err := command.Flags().GetString("go-version")
	if err != nil {
		return applicationchangeguard.ExpectedContext{}, errInvalidInvocation
	}
	goos, err := command.Flags().GetString("goos")
	if err != nil {
		return applicationchangeguard.ExpectedContext{}, errInvalidInvocation
	}
	goarch, err := command.Flags().GetString("goarch")
	if err != nil {
		return applicationchangeguard.ExpectedContext{}, errInvalidInvocation
	}
	rawCGO, err := command.Flags().GetString("cgo")
	if err != nil || (rawCGO != "0" && rawCGO != "1") {
		return applicationchangeguard.ExpectedContext{}, errInvalidInvocation
	}
	return applicationchangeguard.NewGoExpectedContext(applicationchangeguard.GoContext{
		GoVersion: goVersion,
		GOOS:      goos,
		GOARCH:    goarch,
		CGO:       rawCGO == "1",
	}), nil
}

func commandRequest(command *cobra.Command, args []string) (string, applicationpolicy.Request, error) {
	format, err := command.Flags().GetString("format")
	if err != nil || (format != "text" && format != "json") {
		return "", applicationpolicy.Request{}, errInvalidInvocation
	}
	configFile, err := command.Flags().GetString("config")
	if err != nil {
		return "", applicationpolicy.Request{}, errInvalidInvocation
	}
	request := applicationpolicy.Request{Config: configFile}
	if len(args) == 1 {
		request.Root = args[0]
	}
	return format, request, nil
}
