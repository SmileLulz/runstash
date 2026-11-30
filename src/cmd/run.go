package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"

	"github.com/spf13/cobra"

	"github.com/SmileLulz/runstash/src/config"
	"github.com/SmileLulz/runstash/src/runner"
)

// runScript is the default root command action.
func runScript(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return cmd.Help()
	}

	scriptPath, scriptArgs, err := parseScriptInvocation(
		args,
		cmd.Flags().ArgsLenAtDash(),
	)
	if err != nil {
		return err
	}

	if _, err := config.Ensure(); err != nil {
		return fmt.Errorf("initialize configuration: %w", err)
	}

	cfg, _, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	r, err := runner.NewWithStreams(
		cfg.ScriptsFolder,
		runner.Streams{
			Stdin:  cmd.InOrStdin(),
			Stdout: cmd.OutOrStdout(),
			Stderr: cmd.ErrOrStderr(),
		},
	)
	if err != nil {
		return fmt.Errorf("initialize script runner: %w", err)
	}

	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}

	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt)
	defer cancel()

	return r.Run(ctx, scriptPath, scriptArgs...)
}

// parseScriptInvocation separates the script path from its arguments.
//
// ArgsLenAtDash returns the number of positional arguments before --.
// A value of -1 means no separator was supplied.
func parseScriptInvocation(args []string, argsLenAtDash int) (string, []string, error) {
	pathEnd := len(args)

	if argsLenAtDash >= 0 {
		if argsLenAtDash > len(args) {
			return "", nil, fmt.Errorf("invalid script argument separator")
		}

		pathEnd = argsLenAtDash
	}

	pathParts := args[:pathEnd]

	if len(pathParts) == 0 {
		return "", nil, fmt.Errorf("no script specified")
	}

	scriptPath := strings.Join(pathParts, "/")
	scriptArgs := append([]string(nil), args[pathEnd:]...)

	return scriptPath, scriptArgs, nil
}
