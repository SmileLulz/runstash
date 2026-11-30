// Package runner discovers and executes scripts from a configured directory.
package runner

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Streams defines the standard streams used by script processes.
type Streams struct {
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
}

// Runner discovers and executes scripts from ScriptsDir.
type Runner struct {
	scriptsDir string
	streams    Streams
}

// New creates a Runner using the current process's standard streams.
func New(scriptsDir string) (*Runner, error) {
	return NewWithStreams(scriptsDir, Streams{})
}

// NewWithStreams creates a Runner with custom standard streams.
// Nil streams fall back to the current process's standard streams.
func NewWithStreams(scriptsDir string, streams Streams) (*Runner, error) {
	if strings.TrimSpace(scriptsDir) == "" {
		return nil, fmt.Errorf("scripts directory must not be empty")
	}

	abs, err := filepath.Abs(scriptsDir)
	if err != nil {
		return nil, fmt.Errorf("resolve scripts directory: %w", err)
	}

	if streams.Stdin == nil {
		streams.Stdin = os.Stdin
	}

	if streams.Stdout == nil {
		streams.Stdout = os.Stdout
	}

	if streams.Stderr == nil {
		streams.Stderr = os.Stderr
	}

	return &Runner{
		scriptsDir: filepath.Clean(abs),
		streams:    streams,
	}, nil
}

// ScriptsDir returns the absolute scripts directory used by the Runner.
func (r *Runner) ScriptsDir() string {
	return r.scriptsDir
}

// Resolve resolves a script using a relative path from the scripts directory.
//
// Examples:
//
//	backup
//	git/backup
//	git/linux/backup
//	development/games/minecraft/launch
//
// The final path component may omit its extension if the match is unique.
func (r *Runner) Resolve(scriptPath string) (string, error) {
	if r == nil {
		return "", fmt.Errorf("runner is nil")
	}

	parts, err := splitScriptPath(scriptPath)
	if err != nil {
		return "", err
	}

	info, err := os.Stat(r.scriptsDir)
	if err != nil {
		return "", fmt.Errorf("access scripts directory %q: %w", r.scriptsDir, err)
	}

	if !info.IsDir() {
		return "", fmt.Errorf("scripts path %q is not a directory", r.scriptsDir)
	}

	searchDir := r.scriptsDir

	for _, component := range parts[:len(parts)-1] {
		folderPath := filepath.Join(searchDir, component)

		folderInfo, err := os.Lstat(folderPath)
		if err != nil {
			return "", fmt.Errorf("access script folder %q: %w", component, err)
		}

		if folderInfo.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("script folder %q must not be a symbolic link", component)
		}

		if !folderInfo.IsDir() {
			return "", fmt.Errorf("script folder %q is not a directory", component)
		}

		searchDir = folderPath
	}

	return resolveScript(searchDir, parts[len(parts)-1])
}

// ResolveIn resolves a script inside a relative directory path.
//
// Nested folders are supported:
//
//	ResolveIn("git/linux", "backup")
func (r *Runner) ResolveIn(folderPath, scriptName string) (string, error) {
	if err := validateName("script", scriptName); err != nil {
		return "", err
	}

	parts, err := splitScriptPath(folderPath)
	if err != nil {
		return "", fmt.Errorf("invalid folder path: %w", err)
	}

	return r.Resolve(strings.Join(append(parts, scriptName), "/"))
}

// Run resolves and executes a script using its relative path.
func (r *Runner) Run(ctx context.Context, scriptPath string, args ...string) error {
	if ctx == nil {
		return fmt.Errorf("execution context must not be nil")
	}

	path, err := r.Resolve(scriptPath)
	if err != nil {
		return err
	}

	return r.execute(ctx, path, args...)
}

// RunIn resolves and executes a script inside a relative directory path.
func (r *Runner) RunIn(ctx context.Context, folderPath string, scriptName string, args ...string) error {
	if ctx == nil {
		return fmt.Errorf("execution context must not be nil")
	}

	path, err := r.ResolveIn(folderPath, scriptName)
	if err != nil {
		return err
	}

	return r.execute(ctx, path, args...)
}

// splitScriptPath validates and splits a relative script path.
//
// Forward slashes are the portable path separator used by Runstash.
// Backslashes, absolute paths and traversal components are rejected.
func splitScriptPath(scriptPath string) ([]string, error) {
	if strings.TrimSpace(scriptPath) == "" {
		return nil, fmt.Errorf("script path must not be empty")
	}

	if strings.ContainsAny(scriptPath, "\\:\x00") {
		return nil, fmt.Errorf(
			"invalid script path %q: backslashes and volume delimiters are not allowed",
			scriptPath,
		)
	}

	if strings.HasPrefix(scriptPath, "/") {
		return nil, fmt.Errorf("script path must be relative: %q", scriptPath)
	}

	parts := strings.Split(scriptPath, "/")

	for _, part := range parts {
		if err := validateName("path component", part); err != nil {
			return nil, err
		}
	}

	return parts, nil
}

// validateName ensures that a name represents exactly one path component.
func validateName(kind, name string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("%s name must not be empty", kind)
	}

	if name == "." || name == ".." {
		return fmt.Errorf("invalid %s name %q", kind, name)
	}

	if strings.ContainsAny(name, "/\\:\x00") {
		return fmt.Errorf(
			"invalid %s name %q: path separators and volume delimiters are not allowed",
			kind,
			name,
		)
	}

	if filepath.IsAbs(name) ||
		filepath.VolumeName(name) != "" ||
		filepath.Base(name) != name {
		return fmt.Errorf("invalid %s name %q", kind, name)
	}

	return nil
}

// resolveScript resolves an exact filename or a unique extensionless match.
func resolveScript(dir, name string) (string, error) {
	exactPath := filepath.Join(dir, name)

	info, err := os.Lstat(exactPath)
	if err == nil {
		return validateScript(exactPath, info)
	}

	if !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("inspect script %q: %w", name, err)
	}

	if filepath.Ext(name) != "" {
		return "", scriptNotFound(dir, name)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", fmt.Errorf("read scripts directory %q: %w", dir, err)
	}

	var matches []string

	for _, entry := range entries {
		entryName := entry.Name()
		ext := filepath.Ext(entryName)

		if ext == "" {
			continue
		}

		if strings.TrimSuffix(entryName, ext) != name {
			continue
		}

		entryPath := filepath.Join(dir, entryName)

		entryInfo, err := os.Lstat(entryPath)
		if err != nil {
			return "", fmt.Errorf("inspect script candidate %q: %w", entryName, err)
		}

		if entryInfo.IsDir() {
			continue
		}

		if entryInfo.Mode()&os.ModeSymlink != 0 ||
			entryInfo.Mode().IsRegular() {
			matches = append(matches, entryPath)
		}
	}

	switch len(matches) {
	case 0:
		return "", scriptNotFound(dir, name)

	case 1:
		info, err := os.Lstat(matches[0])
		if err != nil {
			return "", fmt.Errorf("inspect script %q: %w", name, err)
		}

		return validateScript(matches[0], info)

	default:
		names := make([]string, 0, len(matches))

		for _, match := range matches {
			names = append(names, filepath.Base(match))
		}

		return "", fmt.Errorf(
			"script name %q is ambiguous in %q (matches: %s); specify an extension",
			name,
			dir,
			strings.Join(names, ", "),
		)
	}
}

// validateScript ensures the resolved path is a regular, non-symlink file.
func validateScript(path string, info os.FileInfo) (string, error) {
	if info.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("script %q must not be a symbolic link", filepath.Base(path))
	}

	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("script %q is not a regular file", filepath.Base(path))
	}

	return path, nil
}

// scriptNotFound creates a consistent script-not-found error.
func scriptNotFound(dir, name string) error {
	return fmt.Errorf("script %q not found in %q", name, dir)
}

// execute starts the resolved script directly, without invoking a shell.
func (r *Runner) execute(ctx context.Context, path string, args ...string) error {
	if ctx == nil {
		return fmt.Errorf("execution context must not be nil")
	}

	info, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("access script %q: %w", filepath.Base(path), err)
	}

	if _, err := validateScript(path, info); err != nil {
		return err
	}

	if runtime.GOOS != "windows" &&
		info.Mode().Perm()&0o111 == 0 {
		return fmt.Errorf(
			"script %q is not executable; run chmod +x %q",
			filepath.Base(path),
			path,
		)
	}

	cmd := exec.CommandContext(ctx, path, args...)

	cmd.Stdin = r.streams.Stdin
	cmd.Stdout = r.streams.Stdout
	cmd.Stderr = r.streams.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("run script %q: %w", filepath.Base(path), err)
	}

	return nil
}
