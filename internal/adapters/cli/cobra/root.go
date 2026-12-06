package cobracli

import "github.com/spf13/cobra"

func (c *Command) rootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:     "valado",
		Short:   "Advisory architectural fitness CLI",
		Version: c.version.Display(),
		Long: "Valado checks developer-declared architectural boundaries through declarative " +
			"fitness functions. A Go-owned, language-independent policy core compiles the declared " +
			"dependency policy into an analysis plan and checks components against their allowed " +
			"direct dependencies. This release ships one analysis adapter, the Go adapter, which " +
			"performs native in-process analysis of direct imports in the selected local Go build " +
			"context without network resolution.\n\n" +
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

	guard := &cobra.Command{
		Use:   "guard [root]",
		Short: "Classify a complete baseline-to-candidate change",
		Long: "Compare complete Git revisions or the caller's staged index against a trusted baseline.\n\n" +
			"Detect semantic policy changes, reached control changes and mixed changes from cumulative\n" +
			"content. A semantic policy change with any other changed path is rejected even when the\n" +
			"candidate code passes under the weaker policy. Policy-only proposals and reached control\n" +
			"changes require independent review; technical readiness is not approval.\n\n" +
			"For scripts and CI, use --format json. Text output is for people.",
		Args: guardArguments,
		RunE: c.runGuard,
	}
	guard.Flags().String("base", "", "baseline commit object id")
	guard.Flags().String("candidate", "", "candidate commit object id")
	guard.Flags().Bool("staged", false, "use the caller's staged index as the candidate")
	guard.Flags().String("config", "", "policy file relative to the repository root")
	guard.Flags().String("format", "text", "output format: text or json")
	guard.Flags().String("go-version", "", "expected native Go version")
	guard.Flags().String("goos", "", "expected native GOOS")
	guard.Flags().String("goarch", "", "expected native GOARCH")
	guard.Flags().String("cgo", "", "expected native CGO setting: 0 or 1")
	guard.Flags().StringArray("control", nil, "trusted repository-relative control file")

	root.AddCommand(config)
	root.AddCommand(dependencyCheck)
	root.AddCommand(findingExplain)
	root.AddCommand(initialize)
	root.AddCommand(policy)
	root.AddCommand(guard)
	return root
}
