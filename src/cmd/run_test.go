package cmd

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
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
		t.Errorf("help output missing version command")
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
