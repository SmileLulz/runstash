package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	// Application version
	Version = "dev"

	// Git commit used to build the application
	Commit = "unknown"

	// Application's build timestamp
	BuildDate = "unknown"
)

func newVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Display Runstash version information",
		Args:  cobra.NoArgs,

		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := fmt.Fprintf(
				cmd.OutOrStdout(),
				"Runstash %s\nCommit: %s\nBuilt: %s\n",
				Version,
				Commit,
				BuildDate,
			)

			return err
		},
	}
}
