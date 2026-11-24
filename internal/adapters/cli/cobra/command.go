package cobracli

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/soulcodex/valado/internal/application/configcheck"
	"github.com/spf13/cobra"
)

const (
	exitSuccess             = 0
	exitNonPass             = 1
	exitInvalidInvocation   = 2
	invalidInvocationOutput = "valado: invalid invocation\n"
	outputFailureOutput     = "valado: output could not be written\n"
	executionFailureOutput  = "valado: command could not be completed\n"
)

var (
	errInvalidInvocation = errors.New("invalid invocation")
	errOutput            = errors.New("output unavailable")
	errExecution         = errors.New("execution failed")
)

// Renderer renders one completed configuration-check result.
type Renderer interface {
	Render(io.Writer, configcheck.Result) error
}

// Command adapts configuration-check requests and rendering to the CLI.
type Command struct {
	checker  *configcheck.ConfigCheck
	text     Renderer
	json     Renderer
	exitCode int
}

// New constructs the CLI adapter from the composed use case and output
// renderers.
func New(checker *configcheck.ConfigCheck, text, json Renderer) *Command {
	return &Command{checker: checker, text: text, json: json}
}

// Execute parses one command invocation and returns the process status.
func (c *Command) Execute(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	c.exitCode = exitSuccess
	root := c.rootCommand()
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)
	if err := root.ExecuteContext(ctx); err != nil {
		return c.reportError(stderr, err)
	}
	return c.exitCode
}

func (c *Command) rootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:               "valado",
		Short:             "Advisory Go dependency-boundary CLI",
		SilenceErrors:     true,
		SilenceUsage:      true,
		CompletionOptions: cobra.CompletionOptions{DisableDefaultCmd: true},
		Args:              noArguments,
		RunE:              helpRunE,
	}
	root.SetFlagErrorFunc(func(*cobra.Command, error) error {
		return errInvalidInvocation
	})
	config := &cobra.Command{
		Use:   "config",
		Short: "Inspect policy configuration",
		Args:  noArguments,
		RunE:  helpRunE,
	}
	check := &cobra.Command{
		Use:   "check [root]",
		Short: "Check a policy manifest and adapter compatibility",
		Long: "Check that the policy manifest compiles and is compatible with the configured " +
			"analysis adapter without evaluating ordinary dependency permissions.\n\n" +
			"For scripts and CI, use --format json. Text output is for people.",
		Args: checkArguments,
		RunE: c.runCheck,
	}
	check.Flags().String("config", "", "policy file relative to the repository root")
	check.Flags().String("format", "text", "output format: text or json")
	config.AddCommand(check)
	root.AddCommand(config)
	return root
}

func (c *Command) runCheck(command *cobra.Command, args []string) error {
	format, err := command.Flags().GetString("format")
	if err != nil || (format != "text" && format != "json") {
		return errInvalidInvocation
	}
	configFile, err := command.Flags().GetString("config")
	if err != nil {
		return errInvalidInvocation
	}
	renderer := c.text
	if format == "json" {
		renderer = c.json
	}
	request := configcheck.Request{Config: configFile}
	if len(args) == 1 {
		request.Root = args[0]
	}
	result, err := c.checker.Check(command.Context(), request)
	if err != nil {
		if errors.Is(err, configcheck.ErrInvalidInvocation) {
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

func (c *Command) reportError(stderr io.Writer, err error) int {
	switch {
	case errors.Is(err, errOutput):
		writeSafe(stderr, outputFailureOutput)
	case errors.Is(err, errExecution):
		writeSafe(stderr, executionFailureOutput)
	case errors.Is(err, errInvalidInvocation), errors.Is(err, configcheck.ErrInvalidInvocation):
		writeSafe(stderr, invalidInvocationOutput)
	default:
		writeSafe(stderr, invalidInvocationOutput)
	}
	return exitInvalidInvocation
}

func helpRunE(command *cobra.Command, _ []string) error {
	if err := command.Help(); err != nil {
		return fmt.Errorf("%w: write help", errOutput)
	}
	return nil
}

func noArguments(_ *cobra.Command, args []string) error {
	if len(args) != 0 {
		return errInvalidInvocation
	}
	return nil
}

func checkArguments(_ *cobra.Command, args []string) error {
	if len(args) > 1 {
		return errInvalidInvocation
	}
	return nil
}

func writeSafe(writer io.Writer, message string) {
	if _, err := io.WriteString(writer, message); err != nil {
		return
	}
}
