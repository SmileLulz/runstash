package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func newTestRunner(t *testing.T, dir string) *Runner {
	t.Helper()

	r, err := New(dir)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	return r
}

func writeTestScript(t *testing.T, path string, mode os.FileMode) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("create script directory: %v", err)
	}

	if err := os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), mode); err != nil {
		t.Fatalf("write script: %v", err)
	}
}

func TestNew(t *testing.T) {
	dir := t.TempDir()

	r, err := New(dir)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	abs, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}

	if r.ScriptsDir() != filepath.Clean(abs) {
		t.Errorf("ScriptsDir() = %q, want %q", r.ScriptsDir(), filepath.Clean(abs))
	}
}

func TestNewRejectsEmptyDirectory(t *testing.T) {
	if _, err := New(" "); err == nil {
		t.Fatal("New() error = nil, want an error")
	}
}

func TestResolveRootScript(t *testing.T) {
	dir := t.TempDir()

	script := filepath.Join(dir, "backup.sh")
	writeTestScript(t, script, 0o755)

	r := newTestRunner(t, dir)

	got, err := r.Resolve("backup.sh")
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}

	if got != script {
		t.Errorf("Resolve() = %q, want %q", got, script)
	}
}

func TestResolveRootScriptWithoutExtension(t *testing.T) {
	dir := t.TempDir()

	script := filepath.Join(dir, "backup.sh")
	writeTestScript(t, script, 0o755)

	r := newTestRunner(t, dir)

	got, err := r.Resolve("backup")
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}

	if got != script {
		t.Errorf("Resolve() = %q, want %q", got, script)
	}
}

func TestResolvePrefersExactFilename(t *testing.T) {
	dir := t.TempDir()

	exact := filepath.Join(dir, "backup")
	withExtension := filepath.Join(dir, "backup.sh")

	writeTestScript(t, exact, 0o755)
	writeTestScript(t, withExtension, 0o755)

	r := newTestRunner(t, dir)

	got, err := r.Resolve("backup")
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}

	if got != exact {
		t.Errorf("Resolve() = %q, want exact match %q", got, exact)
	}
}

func TestResolveRejectsAmbiguousScriptName(t *testing.T) {
	dir := t.TempDir()

	writeTestScript(t, filepath.Join(dir, "backup.sh"), 0o755)
	writeTestScript(t, filepath.Join(dir, "backup.py"), 0o755)

	r := newTestRunner(t, dir)

	_, err := r.Resolve("backup")
	if err == nil {
		t.Fatal("Resolve() error = nil, want ambiguity error")
	}

	if !strings.Contains(err.Error(), "ambiguous") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestResolveIn(t *testing.T) {
	dir := t.TempDir()

	script := filepath.Join(dir, "git", "backup.sh")
	writeTestScript(t, script, 0o755)

	r := newTestRunner(t, dir)

	got, err := r.ResolveIn("git", "backup")
	if err != nil {
		t.Fatalf("ResolveIn() error = %v", err)
	}

	if got != script {
		t.Errorf("ResolveIn() = %q, want %q", got, script)
	}
}

func TestResolveInSupportsNestedDirectories(t *testing.T) {
	dir := t.TempDir()

	script := filepath.Join(dir, "git", "linux", "backup.sh")
	writeTestScript(t, script, 0o755)

	r := newTestRunner(t, dir)

	got, err := r.ResolveIn("git/linux", "backup")
	if err != nil {
		t.Fatalf("ResolveIn() error = %v", err)
	}

	if got != script {
		t.Errorf("ResolveIn() = %q, want %q", got, script)
	}
}

func TestResolveDoesNotSearchRecursively(t *testing.T) {
	dir := t.TempDir()

	writeTestScript(t, filepath.Join(dir, "git", "backup.sh"), 0o755)

	r := newTestRunner(t, dir)

	_, err := r.Resolve("backup")
	if err == nil {
		t.Fatal("Resolve() found nested script; recursive search is unsupported")
	}
}

func TestResolveSupportsRecursivePaths(t *testing.T) {
	dir := t.TempDir()

	script := filepath.Join(
		dir,
		"development",
		"games",
		"minecraft",
		"launch.sh",
	)

	writeTestScript(t, script, 0o755)

	r := newTestRunner(t, dir)

	got, err := r.Resolve("development/games/minecraft/launch")
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}

	if got != script {
		t.Errorf("Resolve() = %q, want %q", got, script)
	}
}

func TestResolveRejectsInvalidNames(t *testing.T) {
	dir := t.TempDir()
	r := newTestRunner(t, dir)

	tests := []string{
		"",
		" ",
		".",
		"..",
		"../outside.sh",
		"nested/script.sh",
		`nested\script.sh`,
		"/etc/passwd",
		`C:\Windows\system32`,
	}

	for _, name := range tests {
		t.Run(strconv.Quote(name), func(t *testing.T) {
			_, err := r.Resolve(name)
			if err == nil {
				t.Errorf("Resolve(%q) error = nil, want validation error", name)
			}
		})
	}
}

func TestResolveRejectsTraversalInNestedPaths(t *testing.T) {
	dir := t.TempDir()
	r := newTestRunner(t, dir)

	paths := []string{
		"../backup",
		"git/../backup",
		"git/../../backup",
		"git//backup",
		"git/./backup",
		"/etc/passwd",
		"",
	}

	for _, path := range paths {
		t.Run(strconv.Quote(path), func(t *testing.T) {
			_, err := r.Resolve(path)
			if err == nil {
				t.Errorf("Resolve(%q) error = nil, want validation error", path)
			}
		})
	}
}

func TestResolveRejectsMissingScriptsDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "missing")
	r := newTestRunner(t, dir)

	_, err := r.Resolve("backup")
	if err == nil {
		t.Fatal("Resolve() error = nil, want missing directory error")
	}
}

func TestResolveRejectsNonDirectoryScriptsPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "not-a-directory")

	if err := os.WriteFile(path, []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}

	r := newTestRunner(t, path)

	_, err := r.Resolve("backup")
	if err == nil {
		t.Fatal("Resolve() error = nil, want not-a-directory error")
	}
}

func TestResolveRejectsScriptSymlink(t *testing.T) {
	dir := t.TempDir()

	outside := filepath.Join(t.TempDir(), "outside.sh")
	writeTestScript(t, outside, 0o755)

	link := filepath.Join(dir, "backup.sh")

	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}

	r := newTestRunner(t, dir)

	_, err := r.Resolve("backup.sh")
	if err == nil || !strings.Contains(err.Error(), "symbolic link") {
		t.Fatalf("Resolve() error = %v, want symbolic link error", err)
	}
}

func TestResolveRejectsFolderSymlink(t *testing.T) {
	dir := t.TempDir()

	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.Mkdir(outside, 0o700); err != nil {
		t.Fatal(err)
	}

	writeTestScript(t, filepath.Join(outside, "backup.sh"), 0o755)

	link := filepath.Join(dir, "git")

	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}

	r := newTestRunner(t, dir)

	_, err := r.ResolveIn("git", "backup.sh")
	if err == nil || !strings.Contains(err.Error(), "symbolic link") {
		t.Fatalf("ResolveIn() error = %v, want symbolic link error", err)
	}
}

func TestResolveRejectsNestedFolderSymlink(t *testing.T) {
	dir := t.TempDir()

	outside := t.TempDir()

	writeTestScript(t, filepath.Join(outside, "backup.sh"), 0o755)

	gitDir := filepath.Join(dir, "git")
	if err := os.Mkdir(gitDir, 0o700); err != nil {
		t.Fatal(err)
	}

	link := filepath.Join(gitDir, "linux")

	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}

	r := newTestRunner(t, dir)

	_, err := r.Resolve("git/linux/backup.sh")
	if err == nil || !strings.Contains(err.Error(), "symbolic link") {
		t.Fatalf("Resolve() error = %v, want symbolic link error", err)
	}
}

func TestRunRejectsNonExecutableScript(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix executable permissions do not apply to Windows")
	}

	dir := t.TempDir()

	writeTestScript(t, filepath.Join(dir, "backup.sh"), 0o600)

	r := newTestRunner(t, dir)

	err := r.Run(context.Background(), "backup.sh")
	if err == nil || !strings.Contains(err.Error(), "not executable") {
		t.Fatalf("Run() error = %v, want executable permission error", err)
	}
}

func TestRunRejectsNilContext(t *testing.T) {
	dir := t.TempDir()
	r := newTestRunner(t, dir)

	tests := []struct {
		name string
		run  func() error
	}{
		{
			name: "root script",
			run: func() error {
				return r.Run(nil, "backup")
			},
		},
		{
			name: "nested script",
			run: func() error {
				return r.RunIn(nil, "git/linux", "backup")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.run()

			if err == nil {
				t.Fatal("expected nil context error, got nil")
			}

			if !strings.Contains(err.Error(), "context") {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

// TestRunnerHelperProcess is invoked in a child copy of the test binary.
func TestRunnerHelperProcess(t *testing.T) {
	if os.Getenv("RUNSTASH_HELPER_PROCESS") != "1" {
		return
	}

	fmt.Fprintln(os.Stdout, "stdout-marker")
	fmt.Fprintln(os.Stderr, "stderr-marker")
	fmt.Fprintln(os.Stdout, strings.Join(os.Args, " "))

	if code := os.Getenv("RUNSTASH_HELPER_EXIT"); code != "" {
		exitCode, err := strconv.Atoi(code)
		if err != nil {
			os.Exit(99)
		}

		os.Exit(exitCode)
	}

	os.Exit(0)
}

// helperScript creates a copy of the current test executable.
func helperScript(t *testing.T, dir string) string {
	t.Helper()

	source, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable() error = %v", err)
	}

	data, err := os.ReadFile(source)
	if err != nil {
		t.Fatalf("read test executable: %v", err)
	}

	name := "helper"

	if runtime.GOOS == "windows" {
		name += ".exe"
	}

	path := filepath.Join(dir, name)

	if err := os.WriteFile(path, data, 0o700); err != nil {
		t.Fatalf("write helper executable: %v", err)
	}

	return name
}

func TestRunForwardsStreamsAndArguments(t *testing.T) {
	dir := t.TempDir()
	scriptName := helperScript(t, dir)

	t.Setenv("RUNSTASH_HELPER_PROCESS", "1")
	t.Setenv("RUNSTASH_HELPER_EXIT", "")

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	r, err := NewWithStreams(dir, Streams{
		Stdin:  os.Stdin,
		Stdout: &stdout,
		Stderr: &stderr,
	})
	if err != nil {
		t.Fatal(err)
	}

	err = r.Run(
		context.Background(),
		scriptName,
		"-test.run=^TestRunnerHelperProcess$",
		"--",
		"forwarded-argument",
	)

	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if !strings.Contains(stdout.String(), "stdout-marker") {
		t.Errorf("stdout was not forwarded: %q", stdout.String())
	}

	if !strings.Contains(stderr.String(), "stderr-marker") {
		t.Errorf("stderr was not forwarded: %q", stderr.String())
	}

	if !strings.Contains(stdout.String(), "forwarded-argument") {
		t.Errorf("arguments were not forwarded: %q", stdout.String())
	}
}

func TestRunReturnsExitCode(t *testing.T) {
	dir := t.TempDir()
	scriptName := helperScript(t, dir)

	t.Setenv("RUNSTASH_HELPER_PROCESS", "1")
	t.Setenv("RUNSTASH_HELPER_EXIT", "7")

	r, err := NewWithStreams(dir, Streams{
		Stdin:  os.Stdin,
		Stdout: io.Discard,
		Stderr: io.Discard,
	})
	if err != nil {
		t.Fatal(err)
	}

	err = r.Run(
		context.Background(),
		scriptName,
		"-test.run=^TestRunnerHelperProcess$",
	)

	if err == nil {
		t.Fatal("Run() error = nil, want process exit error")
	}

	var exitErr *exec.ExitError

	if !errors.As(err, &exitErr) {
		t.Fatalf("Run() error = %T, want *exec.ExitError", err)
	}

	if exitErr.ExitCode() != 7 {
		t.Errorf("ExitCode() = %d, want 7", exitErr.ExitCode())
	}
}
