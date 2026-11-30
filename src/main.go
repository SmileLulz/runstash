package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/SmileLulz/runstash/src/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		var exitErr *exec.ExitError

		if errors.As(err, &exitErr) {
			if code := exitErr.ExitCode(); code >= 0 {
				os.Exit(code)
			}
		}

		fmt.Fprintf(os.Stderr, "runstash: %v\n", err)
		os.Exit(1)
	}
}
