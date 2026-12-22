package cobracli

import (
	"errors"
	"fmt"
	"io"

	applicationinit "github.com/soulcodex/valado/internal/application/init"
	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	"github.com/spf13/cobra"
)

func (c *Command) runInit(command *cobra.Command, args []string) error {
	configFile, err := command.Flags().GetString("config")
	if err != nil {
		return errInvalidInvocation
	}
	hooks, err := command.Flags().GetBool("hooks")
	if err != nil {
		return errInvalidInvocation
	}
	request := applicationinit.Request{Config: configFile}
	if len(args) == 1 {
		request.Root = args[0]
	}
	result, err := c.initializer.Run(command.Context(), request)
	if err != nil {
		if errors.Is(err, applicationpolicy.ErrInvalidInvocation) {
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
