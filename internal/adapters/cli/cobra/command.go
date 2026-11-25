package cobracli

import (
	"context"
	"errors"
	"fmt"
	"io"

	checkapp "github.com/soulcodex/valado/internal/application/check"
	"github.com/soulcodex/valado/internal/application/configcheck"
	"github.com/soulcodex/valado/internal/application/policydiff"
	"github.com/soulcodex/valado/internal/application/port"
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

// ConfigCheckRenderer renders one completed configuration-check result.
type ConfigCheckRenderer interface {
	Render(io.Writer, configcheck.Result) error
}

// CheckRenderer renders one completed dependency-check result.
type CheckRenderer interface {
	RenderCheck(io.Writer, checkapp.Result) error
}

// PolicyDiffRenderer renders one completed policy-diff result.
type PolicyDiffRenderer interface {
	RenderDiff(io.Writer, policydiff.Result) error
}

// Command adapts application use cases and rendering to the CLI.
type Command struct {
	configCheck *configcheck.ConfigCheck
	check       *checkapp.Check
	policyDiff  *policydiff.Diff
	configText  ConfigCheckRenderer
	configJSON  ConfigCheckRenderer
	checkText   CheckRenderer
	checkJSON   CheckRenderer
	diffText    PolicyDiffRenderer
	diffJSON    PolicyDiffRenderer
	exitCode    int
}

// New constructs the CLI adapter from the composed use cases and output
// renderers.
func New(
	configChecker *configcheck.ConfigCheck,
	checker *checkapp.Check,
	policyDiffer *policydiff.Diff,
	configText, configJSON ConfigCheckRenderer,
	checkText, checkJSON CheckRenderer,
	diffText, diffJSON PolicyDiffRenderer,
) *Command {
	return &Command{
		configCheck: configChecker,
		check:       checker,
		policyDiff:  policyDiffer,
		configText:  configText,
		configJSON:  configJSON,
		checkText:   checkText,
		checkJSON:   checkJSON,
		diffText:    diffText,
		diffJSON:    diffJSON,
	}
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
	configCheck := &cobra.Command{
		Use:   "check [root]",
		Short: "Check a policy manifest and adapter compatibility",
		Long: "Check that the policy manifest compiles and is compatible with the configured " +
			"analysis adapter without evaluating ordinary dependency permissions.\n\n" +
			"For scripts and CI, use --format json. Text output is for people.",
		Args: checkArguments,
		RunE: c.runConfigCheck,
	}
	configCheck.Flags().String("config", "", "policy file relative to the repository root")
	configCheck.Flags().String("format", "text", "output format: text or json")
	config.AddCommand(configCheck)

	dependencyCheck := &cobra.Command{
		Use:   "check [root]",
		Short: "Check direct dependency permissions",
		Long: "Check verified direct dependencies against the compiled dependency policy.\n\n" +
			"For scripts and CI, use --format json. Text output is for people.",
		Args: checkArguments,
		RunE: c.runCheck,
	}
	dependencyCheck.Flags().String("config", "", "policy file relative to the repository root")
	dependencyCheck.Flags().String("format", "text", "output format: text or json")

	policy := &cobra.Command{
		Use:   "policy",
		Short: "Compare policy manifests",
		Args:  noArguments,
		RunE:  helpRunE,
	}
	policyDiff := &cobra.Command{
		Use:   "diff <base-root> <candidate-root>",
		Short: "Compare semantic policies across two repository roots",
		Long: "Validate both explicit repository roots and compare their semantic policies.\n\n" +
			"This command never invokes Git or compares source code. A completed comparison " +
			"exits 0 even when the policies differ; invalid or incomplete inputs exit 1.\n\n" +
			"For scripts and CI, use --format json. Text output is for people.",
		Args: diffArguments,
		RunE: c.runPolicyDiff,
	}
	policyDiff.Flags().String("base-config", "", "base policy file relative to the base root")
	policyDiff.Flags().String("candidate-config", "", "candidate policy file relative to the candidate root")
	policyDiff.Flags().String("format", "text", "output format: text or json")
	policy.AddCommand(policyDiff)

	root.AddCommand(config)
	root.AddCommand(dependencyCheck)
	root.AddCommand(policy)
	return root
}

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

func (c *Command) reportError(stderr io.Writer, err error) int {
	switch {
	case errors.Is(err, errOutput):
		writeSafe(stderr, outputFailureOutput)
	case errors.Is(err, errExecution):
		writeSafe(stderr, executionFailureOutput)
	case errors.Is(err, errInvalidInvocation), errors.Is(err, port.ErrInvalidInvocation):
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

func diffArguments(_ *cobra.Command, args []string) error {
	if len(args) != 2 || args[0] == "" || args[1] == "" {
		return errInvalidInvocation
	}
	return nil
}

func writeSafe(writer io.Writer, message string) {
	if _, err := io.WriteString(writer, message); err != nil {
		return
	}
}
