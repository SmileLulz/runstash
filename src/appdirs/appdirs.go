// Package appdirs resolves Runstash's per-user application directories.
package appdirs

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Home returns the user's home directory, preferring HOME.
// This is important on Termux, where HOME is generally
// the most reliable source.
func Home() (string, error) {
	if home := os.Getenv("HOME"); home != "" {
		return home, nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}

	return home, nil
}

// ConfigDir returns the per-application configuration directory.
//
// Linux, macOS, and Termux:
//
//	$XDG_CONFIG_HOME/<app> or ~/.config/<app>
//
// Windows:
//
//	%APPDATA%\<app>
func ConfigDir(app string) (string, error) {
	if strings.TrimSpace(app) == "" {
		return "", fmt.Errorf("application directory name must not be empty")
	}

	if runtime.GOOS == "windows" {
		if appData := os.Getenv("APPDATA"); appData != "" {
			return filepath.Join(appData, app), nil
		}
	}

	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, app), nil
	}

	home, err := Home()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, ".config", app), nil
}

// ExpandHome expands a leading ~ or ~/ using the current
// user's home directory.
//
// Tilde expansion for another user's home (such as ~alice)
// is intentionally unsupported.
func ExpandHome(path string) (string, error) {
	if path == "" {
		return "", nil
	}

	if path[0] != '~' {
		return filepath.Clean(path), nil
	}

	if path != "~" && !strings.HasPrefix(path, "~/") {
		return "", fmt.Errorf("unsupported home expansion %q: use ~ or ~/path", path)
	}

	home, err := Home()
	if err != nil {
		return "", err
	}

	if path == "~" {
		return filepath.Clean(home), nil
	}

	return filepath.Clean(filepath.Join(home, filepath.FromSlash(path[2:]))), nil
}
