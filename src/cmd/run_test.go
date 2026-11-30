package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/SmileLulz/runstash/src/config"
)

func TestParseScriptInvocation(t *testing.T) {
	tests := []struct {
		name          string
		args          []string
		argsLenAtDash int
		wantPath      string
		wantArgs      []string
		wantErr       bool
	}{
		{
			name:          "root script",
			args:          []string{"backup"},
			argsLenAtDash: -1,
			wantPath:      "backup",
		},
		{
			name:          "one directory",
			args:          []string{"git", "backup"},
			argsLenAtDash: -1,
			wantPath:      "git/backup",
		},
		{
			name:          "recursive directory",
			args:          []string{"git", "linux", "backup"},
			argsLenAtDash: -1,
			wantPath:      "git/linux/backup",
		},
		{
			name:          "script arguments",
			args:          []string{"backup", "--force", "--verbose"},
			argsLenAtDash: 1,
			wantPath:      "backup",
			wantArgs:      []string{"--force", "--verbose"},
		},
		{
			name:          "recursive path and arguments",
			args:          []string{"git", "linux", "backup", "--dry-run"},
			argsLenAtDash: 3,
			wantPath:      "git/linux/backup",
			wantArgs:      []string{"--dry-run"},
		},
		{
			name:          "no script",
			args:          []string{},
			argsLenAtDash: -1,
			wantErr:       true,
		},
		{
			name:          "separator before script",
			args:          []string{"--force"},
			argsLenAtDash: 0,
			wantErr:       true,
		},
		{
			name:          "invalid separator index",
			args:          []string{"backup"},
			argsLenAtDash: 5,
			wantErr:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotPath, gotArgs, err := parseScriptInvocation(tt.args, tt.argsLenAtDash)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if gotPath != tt.wantPath {
				t.Errorf("path = %q, want %q", gotPath, tt.wantPath)
			}

			if !reflect.DeepEqual(gotArgs, tt.wantArgs) {
				t.Errorf("args = %#v, want %#v", gotArgs, tt.wantArgs)
			}
		})
	}
}

func TestRootCommandHelp(t *testing.T) {
	root := NewRootCommand()

	var output bytes.Buffer
	root.SetOut(&output)
	root.SetErr(&output)
	root.SetArgs(nil)

	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if !strings.Contains(output.String(), "Usage:") {
		t.Errorf("help output missing Usage: %s", output.String())
	}

	if !strings.Contains(output.String(), "version") {
		t.Error("help output missing version command")
	}
}

func TestVersionFlag(t *testing.T) {
	root := NewRootCommand()

	var output bytes.Buffer
	root.SetOut(&output)
	root.SetArgs([]string{"--version"})

	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if !strings.Contains(output.String(), Version) {
		t.Errorf("version output = %q, want version %q", output.String(), Version)
	}
}

func TestVersionCommand(t *testing.T) {
	root := NewRootCommand()

	var output bytes.Buffer
	root.SetOut(&output)
	root.SetArgs([]string{"version"})

	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	result := output.String()

	for _, expected := range []string{
		Version,
		"Commit:",
		"Built:",
	} {
		if !strings.Contains(result, expected) {
			t.Errorf("version output missing %q: %s", expected, result)
		}
	}
}

func TestCompletionCommandGeneratesBash(t *testing.T) {
	root := NewRootCommand()

	var output bytes.Buffer
	root.SetOut(&output)
	root.SetErr(&output)
	root.SetArgs([]string{"completion", "bash"})

	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if !strings.Contains(output.String(), "runstash") {
		t.Error("Bash completion output does not reference runstash")
	}
}

func TestCompletionCommandRejectsUnknownShell(t *testing.T) {
	root := NewRootCommand()

	root.SetArgs([]string{"completion", "unknown"})

	if err := root.Execute(); err == nil {
		t.Fatal("expected an error for unsupported shell")
	}
}

// setupExecuteEnvironment creates an isolated application environment
// for testing Execute().
func setupExecuteEnvironment(t *testing.T) string {
	t.Helper()

	home := t.TempDir()
	t.Setenv("HOME", home)

	if runtime.GOOS == "windows" {
		appData := filepath.Join(home, "AppData", "Roaming")

		t.Setenv("APPDATA", appData)
		t.Setenv("XDG_CONFIG_HOME", "")
	} else {
		xdgConfig := filepath.Join(home, "xdg-config")
		t.Setenv("XDG_CONFIG_HOME", xdgConfig)
	}

	configPath, err := config.Path()
	if err != nil {
		t.Fatalf("config.Path() error = %v", err)
	}

	return configPath
}

func TestExecuteInitializesBeforeEveryInvocation(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{
			name: "short help flag",
			args: []string{"-h"},
		},
		{
			name: "long help flag",
			args: []string{"--help"},
		},
		{
			name: "short version flag",
			args: []string{"-v"},
		},
		{
			name: "long version flag",
			args: []string{"--version"},
		},
		{
			name: "version command",
			args: []string{"version"},
		},
		{
			name: "no arguments",
			args: nil,
		},
		{
			name: "completion command",
			args: []string{"completion", "bash"},
		},
		{
			name:    "missing script",
			args:    []string{"runstash-test-nonexistent-script"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			configPath := setupExecuteEnvironment(t)

			oldArgs := os.Args
			os.Args = append([]string{"runstash"}, tt.args...)

			defer func() {
				os.Args = oldArgs
			}()

			err := Execute()

			if tt.wantErr {
				if err == nil {
					t.Fatal("Execute() error = nil, want an error")
				}
			} else if err != nil {
				t.Fatalf("Execute() error = %v", err)
			}

			if _, err := os.Stat(configPath); err != nil {
				t.Fatalf("config was not created before command execution: %v", err)
			}

			cfg, _, err := config.Load()
			if err != nil {
				t.Fatalf("config.Load() error = %v", err)
			}

			info, err := os.Stat(cfg.ScriptsFolder)
			if err != nil {
				t.Fatalf("scripts directory was not created: %v", err)
			}

			if !info.IsDir() {
				t.Fatalf("scripts path %q is not a directory", cfg.ScriptsFolder)
			}
		})
	}
}
