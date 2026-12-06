package cobracli

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/soulcodex/valado/internal/application/changeguard"
	checkapp "github.com/soulcodex/valado/internal/application/check"
	"github.com/soulcodex/valado/internal/application/configcheck"
	"github.com/soulcodex/valado/internal/application/explain"
	initapp "github.com/soulcodex/valado/internal/application/init"
	"github.com/soulcodex/valado/internal/application/localhooks"
	"github.com/soulcodex/valado/internal/application/policydiff"
	"github.com/soulcodex/valado/internal/application/port"
	"github.com/soulcodex/valado/internal/pkg/buildversion"
)

const (
	exitSuccess             = 0
	exitNonPass             = 1
	exitInvalidInvocation   = 2
	invalidInvocationOutput = "valado: invalid invocation\n"
	consentRequiredOutput   = "valado: hooks setup or removal needs --yes when input is not a terminal\n"
	outputFailureOutput     = "valado: output could not be written\n"
	executionFailureOutput  = "valado: command could not be completed\n"
)

var (
	errInvalidInvocation = errors.New("invalid invocation")
	errConsentRequired   = errors.New("explicit hook consent is required")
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

type GuardRenderer interface {
	RenderGuard(io.Writer, changeguard.Result) error
}

// Command adapts application use cases and rendering to the CLI.
type Command struct {
	configCheck *configcheck.ConfigCheck
	check       *checkapp.Check
	policyDiff  *policydiff.Diff
	explain     *explain.Explain
	initializer *initapp.Init
	guard       *changeguard.Guard
	hooks       *localhooks.Hooks
	configText  ConfigCheckRenderer
	configJSON  ConfigCheckRenderer
	checkText   CheckRenderer
	checkJSON   CheckRenderer
	diffText    PolicyDiffRenderer
	diffJSON    PolicyDiffRenderer
	explainText ExplainRenderer
	explainJSON ExplainRenderer
	guardText   GuardRenderer
	guardJSON   GuardRenderer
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
	guard *changeguard.Guard,
	hooks *localhooks.Hooks,
	configText, configJSON ConfigCheckRenderer,
	checkText, checkJSON CheckRenderer,
	diffText, diffJSON PolicyDiffRenderer,
	explainText, explainJSON ExplainRenderer,
	guardText, guardJSON GuardRenderer,
	version buildversion.Version,
) *Command {
	return &Command{
		configCheck: configChecker,
		check:       checker,
		policyDiff:  policyDiffer,
		explain:     findingExplainer,
		initializer: policyInitializer,
		guard:       guard,
		hooks:       hooks,
		configText:  configText,
		configJSON:  configJSON,
		checkText:   checkText,
		checkJSON:   checkJSON,
		diffText:    diffText,
		diffJSON:    diffJSON,
		explainText: explainText,
		explainJSON: explainJSON,
		guardText:   guardText,
		guardJSON:   guardJSON,
		version:     version,
	}
}

// Execute parses one command invocation and returns the process status.
func (c *Command) Execute(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	c.exitCode = exitSuccess
	root := c.rootCommand()
	root.SetArgs(args)
	root.SetIn(stdin)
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

func (c *Command) reportError(stderr io.Writer, err error) int {
	switch {
	case errors.Is(err, errOutput):
		writeSafe(stderr, outputFailureOutput)
	case errors.Is(err, errExecution):
		writeSafe(stderr, executionFailureOutput)
	case errors.Is(err, errConsentRequired):
		writeSafe(stderr, consentRequiredOutput)
	case errors.Is(err, errInvalidInvocation), errors.Is(err, port.ErrInvalidInvocation):
		writeSafe(stderr, invalidInvocationOutput)
	default:
		writeSafe(stderr, invalidInvocationOutput)
	}
	return exitInvalidInvocation
}

func writeSafe(writer io.Writer, message string) {
	if _, err := io.WriteString(writer, message); err != nil {
		return
	}
}
