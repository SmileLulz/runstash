package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/SmileLulz/runstash/src/config"
)

// NewRootCommand creates the root Runstash command
func NewRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:   "runstash <path-component> [path-component ...] [-- script-args...]",
		Short: "Execute scripts from your personal script collection",
		Long: `Runstash executes scripts stored in a configurable directory.

Scripts can be organized into directories of unlimited depth.
Each directory component is supplied as a positional argument,
with the final component identifying the script.

Use -- to separate the script path from its arguments.

Examples:
  runstash backup
  runstash git backup
  runstash git linux backup
  runstash development games minecraft launch
  runstash backup -- --force --verbose
  runstash git linux backup -- --dry-run
`,
		Version: Version,

		Args: cobra.ArbitraryArgs,

		RunE: runScript,

		SilenceErrors: true,
		SilenceUsage:  true,

		DisableAutoGenTag: true,
	}

	root.SetVersionTemplate("Runstash {{.Version}}\n")

	root.CompletionOptions.DisableDefaultCmd = true

	root.AddCommand(
		newVersionCommand(),
		newManCommand(root),
		newCompletionCommand(root),
	)

	return root
}

// Execute initializes Runstash and executes the root command
func Execute() error {
	if _, err := config.Ensure(); err != nil {
		return fmt.Errorf("initialize Runstash: %w", err)
	}

	return NewRootCommand().Execute()
}
