package cobracli

import (
	"errors"
	"fmt"
	"io"

	"github.com/soulcodex/valado/internal/application/changeguard"
	"github.com/soulcodex/valado/internal/application/explain"
	initapp "github.com/soulcodex/valado/internal/application/init"
	"github.com/soulcodex/valado/internal/application/policydiff"
	"github.com/soulcodex/valado/internal/application/port"
	"github.com/spf13/cobra"
)

func (c *Command) runConfigCheck(command *cobra.Command, args []string) error {
	format, request, err := commandRequest(command, args)
	if err != nil {
		return err
	}
	renderer := c.configText
	if format == "json" {
		renderer = c.configJSON
	}
	result, err := c.configCheck.Check(command.Context(), request)
	if err != nil {
		if errors.Is(err, port.ErrInvalidInvocation) {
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
	format, request, err := commandRequest(command, args)
	if err != nil {
		return err
	}
	renderer := c.checkText
	if format == "json" {
		renderer = c.checkJSON
	}
	result, err := c.check.Check(command.Context(), request)
	if err != nil {
		if errors.Is(err, port.ErrInvalidInvocation) {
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
	format, err := command.Flags().GetString("format")
	if err != nil || (format != "text" && format != "json") {
		return errInvalidInvocation
	}
	configFile, err := command.Flags().GetString("config")
	if err != nil {
		return errInvalidInvocation
	}
	request := explain.Request{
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
	result, err := c.explain.Explain(command.Context(), request)
	if err != nil {
		if errors.Is(err, port.ErrInvalidInvocation) {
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

func (c *Command) runInit(command *cobra.Command, args []string) error {
	configFile, err := command.Flags().GetString("config")
	if err != nil {
		return errInvalidInvocation
	}
	hooks, err := command.Flags().GetBool("hooks")
	if err != nil {
		return errInvalidInvocation
	}
	request := initapp.Request{Config: configFile}
	if len(args) == 1 {
		request.Root = args[0]
	}
	result, err := c.initializer.Run(command.Context(), request)
	if err != nil {
		if errors.Is(err, port.ErrInvalidInvocation) {
			return errInvalidInvocation
		}
		return fmt.Errorf("%w: initialize policy", errExecution)
	}
	render := writeInitGuidance
	if hooks {
		render = writeInitHooksGuidance
	}
	if err := render(command.OutOrStdout(), result.Config().String()); err != nil {
		return fmt.Errorf("%w: render init result", errOutput)
	}
	return nil
}

func writeInitGuidance(writer io.Writer, config string) error {
	_, err := fmt.Fprintf(
		writer,
		"created: %s\n\nNext steps:\n"+
			"  - Declare components and rules in %s.\n"+
			"  - Run: valado config check\n"+
			"  - Commands and policy format: https://github.com/soulcodex/valado#readme\n",
		config,
		config,
	)
	return err
}

func writeInitHooksGuidance(writer io.Writer, config string) error {
	_, err := fmt.Fprintf(
		writer,
		"created: %s\n\nNext steps:\n"+
			"  - Declare components and rules in %s.\n"+
			"  - Run: valado config check\n"+
			"  - Review and commit the policy so the repository has a trusted committed baseline.\n"+
			"  - Then enable managed local hooks against that baseline:\n"+
			"      valado hooks setup --base <commit OID> --config %s\n"+
			"  - Managed hooks are not installed yet. No files were staged or committed.\n",
		config,
		config,
		config,
	)
	return err
}

func (c *Command) runPolicyDiff(command *cobra.Command, args []string) error {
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
	result, err := c.policyDiff.Compare(command.Context(), policydiff.Request{
		BaseRoot:        args[0],
		CandidateRoot:   args[1],
		BaseConfig:      baseConfig,
		CandidateConfig: candidateConfig,
	})
	if err != nil {
		if errors.Is(err, port.ErrInvalidInvocation) {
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
	goVersion, err := command.Flags().GetString("go-version")
	if err != nil {
		return errInvalidInvocation
	}
	goos, err := command.Flags().GetString("goos")
	if err != nil {
		return errInvalidInvocation
	}
	goarch, err := command.Flags().GetString("goarch")
	if err != nil {
		return errInvalidInvocation
	}
	rawCGO, err := command.Flags().GetString("cgo")
	if err != nil || (rawCGO != "0" && rawCGO != "1") {
		return errInvalidInvocation
	}
	controls, err := command.Flags().GetStringArray("control")
	if err != nil {
		return errInvalidInvocation
	}
	input := changeguard.RequestInput{
		Base:      base,
		Candidate: candidate,
		Staged:    staged,
		Config:    configFile,
		Controls:  controls,
		Expected: changeguard.ExpectedContext{
			GoVersion: goVersion,
			GOOS:      goos,
			GOARCH:    goarch,
			CGO:       rawCGO == "1",
		},
	}
	if len(args) == 1 {
		input.Root = args[0]
	}
	request, err := changeguard.NewRequest(input)
	if err != nil {
		return errInvalidInvocation
	}
	renderer := c.guardText
	if format == "json" {
		renderer = c.guardJSON
	}
	result, err := c.guard.Guard(command.Context(), request)
	if err != nil {
		if errors.Is(err, port.ErrInvalidInvocation) ||
			errors.Is(err, changeguard.ErrInvalidInvocation) {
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

func commandRequest(command *cobra.Command, args []string) (string, port.Request, error) {
	format, err := command.Flags().GetString("format")
	if err != nil || (format != "text" && format != "json") {
		return "", port.Request{}, errInvalidInvocation
	}
	configFile, err := command.Flags().GetString("config")
	if err != nil {
		return "", port.Request{}, errInvalidInvocation
	}
	request := port.Request{Config: configFile}
	if len(args) == 1 {
		request.Root = args[0]
	}
	return format, request, nil
}
