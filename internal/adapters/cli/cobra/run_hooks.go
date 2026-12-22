package cobracli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	applicationlocalhooks "github.com/soulcodex/valado/internal/application/localhooks"
	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

func (c *Command) runHooksSetup(command *cobra.Command, args []string) error {
	base, err := command.Flags().GetString("base")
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
	yes, err := command.Flags().GetBool("yes")
	if err != nil {
		return errInvalidInvocation
	}
	selection, err := analysisSelection(command)
	if err != nil {
		return err
	}
	if !yes && !interactiveInput(command.InOrStdin()) {
		return errConsentRequired
	}
	input := applicationlocalhooks.SetupRequest{
		Base: base, Config: configFile, Controls: controls, Selection: selection,
	}
	if len(args) == 1 {
		input.Root = args[0]
	}
	prepared, err := c.hooks.PrepareSetup(command.Context(), input)
	if err != nil {
		return c.completeHooksFailure(command, err)
	}
	if prepared.AlreadyInstalled() {
		return writeHooksAlreadyInstalled(command.OutOrStdout(), prepared)
	}
	if err := writeSetupDisclosure(command.OutOrStdout(), prepared); err != nil {
		return fmt.Errorf("%w: render hooks disclosure", errOutput)
	}
	if !yes {
		approved, err := promptHooksConsent(command)
		if err != nil {
			return err
		}
		if !approved {
			return writeHooksString(command.OutOrStdout(), "hooks: not installed\n")
		}
	}
	result, err := c.hooks.Install(command.Context(), prepared)
	if err != nil {
		return c.completeHooksFailure(command, err)
	}
	return writeSetupResult(command.OutOrStdout(), result)
}

func (c *Command) runHooksRemove(command *cobra.Command, args []string) error {
	yes, err := command.Flags().GetBool("yes")
	if err != nil {
		return errInvalidInvocation
	}
	if !yes && !interactiveInput(command.InOrStdin()) {
		return errConsentRequired
	}
	input := applicationlocalhooks.RemovalRequest{}
	if len(args) == 1 {
		input.Root = args[0]
	}
	prepared, err := c.hooks.PrepareRemoval(command.Context(), input)
	if err != nil {
		return c.completeHooksFailure(command, err)
	}
	if prepared.NothingToRemove() {
		return writeHooksString(command.OutOrStdout(), "hooks: nothing to remove\n")
	}
	if err := writeHooksString(
		command.OutOrStdout(),
		"hooks: remove\n"+
			"scope: removes only the unchanged Valado-managed pair from the repository's shared "+
			"default Git hooks directory, and applies to this repository and every linked worktree\n",
	); err != nil {
		return fmt.Errorf("%w: render hooks disclosure", errOutput)
	}
	if !yes {
		approved, err := promptHooksConsent(command)
		if err != nil {
			return err
		}
		if !approved {
			return writeHooksString(command.OutOrStdout(), "hooks: not removed\n")
		}
	}
	result, err := c.hooks.Remove(command.Context(), prepared)
	if err != nil {
		return c.completeHooksFailure(command, err)
	}
	if result.State() == applicationlocalhooks.RemovalRemoved {
		return writeHooksString(command.OutOrStdout(), "hooks: removed\n")
	}
	return writeHooksString(command.OutOrStdout(), "hooks: nothing to remove\n")
}

func (c *Command) runHooksCheck(command *cobra.Command, args []string) error {
	format, err := command.Flags().GetString("format")
	if err != nil || (format != "text" && format != "json") {
		return errInvalidInvocation
	}
	digest, err := command.Flags().GetString("receipt-sha256")
	if err != nil {
		return errInvalidInvocation
	}
	result, err := c.hooks.Check(command.Context(), applicationlocalhooks.CheckRequest{Digest: digest})
	if err != nil {
		return c.completeHooksFailure(command, err)
	}
	renderer := c.guardText
	if format == "json" {
		renderer = c.guardJSON
	}
	if err := renderer.RenderGuard(command.OutOrStdout(), result.Guard()); err != nil {
		return fmt.Errorf("%w: render hooks check result", errOutput)
	}
	if !result.Permitted() {
		c.exitCode = exitNonPass
	}
	return nil
}

func interactiveInput(input io.Reader) bool {
	file, ok := input.(interface{ Fd() uintptr })
	return ok && term.IsTerminal(int(file.Fd()))
}

func promptHooksConsent(command *cobra.Command) (bool, error) {
	output := command.OutOrStdout()
	if _, err := io.WriteString(output, "Proceed? [y/N] "); err != nil {
		return false, fmt.Errorf("%w: render hooks prompt", errOutput)
	}
	reader := bufio.NewReader(command.InOrStdin())
	line, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return false, fmt.Errorf("%w: read hooks consent", errExecution)
	}
	if _, err := io.WriteString(output, "\n"); err != nil {
		return false, fmt.Errorf("%w: render hooks prompt", errOutput)
	}
	if command.Context().Err() != nil {
		return false, fmt.Errorf("%w: hooks consent canceled", errExecution)
	}
	if errors.Is(err, io.EOF) {
		return false, nil
	}
	answer := strings.ToLower(strings.TrimSpace(line))
	return answer == "y" || answer == "yes", nil
}

func (c *Command) completeHooksFailure(command *cobra.Command, err error) error {
	switch {
	case errors.Is(err, applicationlocalhooks.ErrInvalidInvocation),
		errors.Is(err, applicationpolicy.ErrInvalidInvocation):
		return errInvalidInvocation
	case errors.Is(err, applicationlocalhooks.ErrHooksUnavailable),
		errors.Is(err, applicationlocalhooks.ErrHooksUnsupported),
		errors.Is(err, applicationlocalhooks.ErrBaselineInvalid),
		errors.Is(err, applicationlocalhooks.ErrInstallationChanged),
		errors.Is(err, applicationlocalhooks.ErrInstallationInvalid),
		errors.Is(err, applicationlocalhooks.ErrInstallationFailed),
		errors.Is(err, applicationlocalhooks.ErrExecutableUnavailable),
		errors.Is(err, applicationlocalhooks.ErrCheckFailed):
		writeSafe(command.ErrOrStderr(), hooksFailureMessage(err))
		c.exitCode = exitNonPass
		return nil
	default:
		return fmt.Errorf("%w: hooks operation", errExecution)
	}
}

func hooksFailureMessage(err error) string {
	switch {
	case errors.Is(err, applicationlocalhooks.ErrHooksUnavailable):
		return "hooks: native Git hooks configuration could not be read, so no changes were made\n"
	case errors.Is(err, applicationlocalhooks.ErrHooksUnsupported):
		return "hooks: no changes were made. Valado installs only into the default shared hooks " +
			"directory when there is no core.hooksPath override, configured native hook, or existing " +
			"pre-commit hook. Keep existing hooks unchanged and call Valado's guard explicitly if desired.\n"
	case errors.Is(err, applicationlocalhooks.ErrBaselineInvalid):
		return "hooks setup: the baseline is not a committed ancestor of HEAD with a valid applicable " +
			"policy, so no changes were made\n"
	case errors.Is(err, applicationlocalhooks.ErrInstallationChanged):
		return "hooks: existing managed files are changed or ambiguous, so nothing was overwritten or removed\n"
	case errors.Is(err, applicationlocalhooks.ErrInstallationFailed):
		return "hooks: the managed file operation could not be completed, so verify the installation state\n"
	case errors.Is(err, applicationlocalhooks.ErrExecutableUnavailable):
		return "hooks setup: the running Valado executable could not be bound, so no changes were made\n"
	case errors.Is(err, applicationlocalhooks.ErrInstallationInvalid):
		return "hooks: managed hook installation is invalid\n"
	case errors.Is(err, applicationlocalhooks.ErrCheckFailed):
		return "hooks check: blocked because the managed hook receipt, baseline, or staged evidence is unavailable\n"
	default:
		return "hooks: command could not be completed\n"
	}
}

func writeSetupDisclosure(writer io.Writer, prepared applicationlocalhooks.PreparedSetup) error {
	text := fmt.Sprintf("hooks: setup\nbase: %s\npolicy: %s\n", prepared.Base(), prepared.Policy())
	if goContext, ok := prepared.Context().Go(); ok {
		text += fmt.Sprintf(
			"context: go=%s goos=%s goarch=%s cgo=%t\n",
			goContext.GoVersion, goContext.GOOS, goContext.GOARCH, goContext.CGO,
		)
	} else if typeScript, ok := prepared.Context().TypeScript(); ok {
		text += fmt.Sprintf(
			"context: adapter=typescript/v1 protocol=%s profile=%s projects=[%s] build=%s lock=%s target=%s executable=%s\n",
			typeScript.Protocol, typeScript.Profile, strings.Join(typeScript.Projects, ","),
			typeScript.BuildID, typeScript.LockSHA256, typeScript.Target, typeScript.ExecutableSHA256,
		)
	}
	if controls := prepared.Controls(); len(controls) > 0 {
		text += "controls: " + strings.Join(controls, ", ") + "\n"
	}
	text += "scope: installs only in the repository's shared default Git hooks directory, and applies " +
		"to this repository and every linked worktree\n"
	return writeHooksString(writer, text)
}

func writeSetupResult(writer io.Writer, result applicationlocalhooks.SetupResult) error {
	if result.State() == applicationlocalhooks.SetupAlreadyInstalled {
		return writeHooksString(writer, "hooks: already installed and unchanged\n")
	}
	return writeHooksString(writer, "hooks: installed for the repository and every linked worktree\n")
}

func writeHooksAlreadyInstalled(writer io.Writer, prepared applicationlocalhooks.PreparedSetup) error {
	text := "hooks: already installed and unchanged\nbase: " + prepared.Base() + "\n"
	return writeHooksString(writer, text)
}

func writeHooksString(writer io.Writer, text string) error {
	if _, err := io.WriteString(writer, text); err != nil {
		return fmt.Errorf("%w: render hooks result", errOutput)
	}
	return nil
}
