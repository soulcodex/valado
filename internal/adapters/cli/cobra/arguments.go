package cobracli

import (
	"fmt"

	"github.com/spf13/cobra"
)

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

func guardArguments(_ *cobra.Command, args []string) error {
	if len(args) > 1 {
		return errInvalidInvocation
	}
	if len(args) == 1 && args[0] == "" {
		return errInvalidInvocation
	}
	return nil
}

func hooksSetupArguments(_ *cobra.Command, args []string) error {
	if len(args) > 1 {
		return errInvalidInvocation
	}
	if len(args) == 1 && args[0] == "" {
		return errInvalidInvocation
	}
	return nil
}

func hooksRemoveArguments(_ *cobra.Command, args []string) error {
	if len(args) > 1 {
		return errInvalidInvocation
	}
	if len(args) == 1 && args[0] == "" {
		return errInvalidInvocation
	}
	return nil
}

func hooksCheckArguments(_ *cobra.Command, args []string) error {
	if len(args) != 0 {
		return errInvalidInvocation
	}
	return nil
}
