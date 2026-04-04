package cmd

import "github.com/spf13/cobra"

var (
	version = "v0.1.0"
	commit  = "dev"
	date    = "unknown"
)

var showVersion bool

var rootCmd = &cobra.Command{
	Use:           "pomo",
	Short:         "A terminal Pomodoro timer",
	Args:          cobra.NoArgs,
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		if showVersion {
			return printVersion(cmd.OutOrStdout())
		}

		return runStartCommand()
	},
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&showVersion, "version", "v", false, "Print the version")
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}

// SetBuildInfo updates linker-injected build metadata used by commands.
func SetBuildInfo(buildVersion, buildCommit, buildDate string) {
	if buildVersion != "" {
		version = buildVersion
	}
	if buildCommit != "" {
		commit = buildCommit
	}
	if buildDate != "" {
		date = buildDate
	}
}
