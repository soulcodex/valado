package cobracli

import (
	"context"
	"errors"
	"fmt"
	"io"

	checkapp "github.com/soulcodex/valado/internal/application/check"
	"github.com/soulcodex/valado/internal/application/configcheck"
	"github.com/soulcodex/valado/internal/application/explain"
	initapp "github.com/soulcodex/valado/internal/application/init"
	"github.com/soulcodex/valado/internal/application/policydiff"
	"github.com/soulcodex/valado/internal/application/port"
	"github.com/soulcodex/valado/internal/pkg/buildversion"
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

// ExplainRenderer renders one completed explain result.
type ExplainRenderer interface {
	RenderExplain(io.Writer, explain.Result) error
}

// Command adapts application use cases and rendering to the CLI.
type Command struct {
	configCheck *configcheck.ConfigCheck
	check       *checkapp.Check
	policyDiff  *policydiff.Diff
	explain     *explain.Explain
	initializer *initapp.Init
	configText  ConfigCheckRenderer
	configJSON  ConfigCheckRenderer
	checkText   CheckRenderer
	checkJSON   CheckRenderer
	diffText    PolicyDiffRenderer
	diffJSON    PolicyDiffRenderer
	explainText ExplainRenderer
	explainJSON ExplainRenderer
	version     buildversion.Version
	exitCode    int
}

// New constructs the CLI adapter from the composed use cases and output
// renderers.
func New(
	configChecker *configcheck.ConfigCheck,
	checker *checkapp.Check,
	policyDiffer *policydiff.Diff,
	findingExplainer *explain.Explain,
	policyInitializer *initapp.Init,
	configText, configJSON ConfigCheckRenderer,
	checkText, checkJSON CheckRenderer,
	diffText, diffJSON PolicyDiffRenderer,
	explainText, explainJSON ExplainRenderer,
	version buildversion.Version,
) *Command {
	return &Command{
		configCheck: configChecker,
		check:       checker,
		policyDiff:  policyDiffer,
		explain:     findingExplainer,
		initializer: policyInitializer,
		configText:  configText,
		configJSON:  configJSON,
		checkText:   checkText,
		checkJSON:   checkJSON,
		diffText:    diffText,
		diffJSON:    diffJSON,
		explainText: explainText,
		explainJSON: explainJSON,
		version:     version,
	}
}

// Execute parses one command invocation and returns the process status.
func (c *Command) Execute(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	c.exitCode = exitSuccess
	root := c.rootCommand()
	root.SetArgs(args)
	root.SetOut(&outputWriter{writer: stdout})
	root.SetErr(stderr)
	if err := root.ExecuteContext(ctx); err != nil {
		return c.reportError(stderr, err)
	}
	return c.exitCode
}

// Cobra writes version output directly and echoes a failed write, so the first
// error also suppresses later writes to stdout.
type outputWriter struct {
	writer io.Writer
	err    error
}

func (w *outputWriter) Write(p []byte) (int, error) {
	if w.err != nil {
		return 0, w.err
	}
	n, err := w.writer.Write(p)
	if err != nil {
		w.err = fmt.Errorf("%w: write output", errOutput)
		return n, w.err
	}
	return n, nil
}

func (c *Command) rootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:     "valado",
		Short:   "Advisory dependency-boundary CLI",
		Version: c.version.Display(),
		Long: "Valado has a language-independent policy core and adapter contract. " +
			"It compiles a declared dependency policy into an analysis plan and checks direct " +
			"dependencies against it. This release ships one analysis adapter, the Go adapter, " +
			"which analyzes direct imports in the selected local Go build context without network " +
			"resolution.\n\n" +
			"Valado reports results. It does not enforce policy or modify source.",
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

	findingExplain := &cobra.Command{
		Use:   "explain <finding-id> [root]",
		Short: "Explain one stable finding by replaying the full analysis",
		Long: "Re-run the complete direct-dependency analysis and explain one stable finding ID.\n\n" +
			"The finding ID never narrows the analyzed repository, packages, or edges. " +
			"Malformed finding IDs, an unsupported format, or bad arguments exit 2. " +
			"A completed run that does not observe the finding returns finding-not-observed " +
			"as incomplete and exits 1.\n\n" +
			"For scripts and CI, use --format json. Text output is for people.",
		Args: explainArguments,
		RunE: c.runExplain,
	}
	findingExplain.Flags().String("config", "", "policy file relative to the repository root")
	findingExplain.Flags().String("format", "text", "output format: text or json")

	initialize := &cobra.Command{
		Use:   "init [root]",
		Short: "Create a starter policy manifest",
		Long: "Create one policy file with a starter manifest that is valid for an empty repository.\n\n" +
			"The target parent must already exist. An existing file or symlink is never overwritten.\n\n" +
			"Write a starter policy, then run: valado config check",
		Args: initArguments,
		RunE: c.runInit,
	}
	initialize.Flags().String("config", "", "policy file relative to the repository root")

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
	root.AddCommand(findingExplain)
	root.AddCommand(initialize)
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
	if err := writeInitGuidance(command.OutOrStdout(), result.Config().String()); err != nil {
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

func initArguments(_ *cobra.Command, args []string) error {
	if len(args) > 1 {
		return errInvalidInvocation
	}
	if len(args) == 1 && args[0] == "" {
		return errInvalidInvocation
	}
	return nil
}

func explainArguments(_ *cobra.Command, args []string) error {
	if len(args) < 1 || len(args) > 2 || args[0] == "" {
		return errInvalidInvocation
	}
	if len(args) == 2 && args[1] == "" {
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
