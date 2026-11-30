// Package config loads, validates, and creates Runstash's TOML configuration.
package config

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/SmileLulz/runstash/src/appdirs"
)

const (
	appName        = "runstash"
	configFileName = "config.toml"
	scriptsDirName = "scripts"
)

// Config contains Runstash's user-configurable settings.
type Config struct {
	// ScriptsFolder is the directory in which Runstash searches for scripts.
	// Load resolves this to an absolute, cleaned filesystem path.
	ScriptsFolder string `toml:"scripts_folder"`
}

// Path returns the location of Runstash's TOML configuration file.
func Path() (string, error) {
	dir, err := appdirs.ConfigDir(appName)
	if err != nil {
		return "", err
	}

	return filepath.Join(dir, configFileName), nil
}

// Default returns the default configuration for the current user
func Default() (*Config, error) {
	path, err := Path()
	if err != nil {
		return nil, err
	}

	return &Config{
		ScriptsFolder: filepath.Join(filepath.Dir(path), scriptsDirName),
	}, nil
}

// Load reads the configuration file. If it does not exist, Load returns
// the default configuration without creating a file. Use Ensure to create it.
//
// The returned path is included even when parsing or validation fails.
func Load() (*Config, string, error) {
	path, err := Path()
	if err != nil {
		return nil, "", err
	}

	cfg, err := Default()
	if err != nil {
		return nil, path, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, path, nil
		}

		return nil, path, fmt.Errorf("read %s: %w", path, err)
	}

	metadata, err := toml.Decode(string(data), cfg)
	if err != nil {
		return nil, path, fmt.Errorf("parse %s: %w", path, err)
	}

	unknownKeys := metadata.Undecoded()
	if len(unknownKeys) > 0 {
		keys := make([]string, 0, len(unknownKeys))

		for _, key := range unknownKeys {
			keys = append(keys, key.String())
		}

		sort.Strings(keys)

		return nil, path, fmt.Errorf(
			"%s: unknown configuration key(s): %s",
			path,
			strings.Join(keys, ", "),
		)
	}

	if strings.TrimSpace(cfg.ScriptsFolder) == "" {
		return nil, path, fmt.Errorf("%s: scripts_folder must not be empty", path)
	}

	resolvedPath, err := appdirs.ExpandHome(cfg.ScriptsFolder)
	if err != nil {
		return nil, path, fmt.Errorf("%s: invalid scripts_folder: %w", path, err)
	}

	if !filepath.IsAbs(resolvedPath) {
		resolvedPath = filepath.Join(filepath.Dir(path), resolvedPath)
	}

	resolvedPath, err = filepath.Abs(resolvedPath)
	if err != nil {
		return nil, path, fmt.Errorf("%s: resolve scripts_folder: %w", path, err)
	}

	cfg.ScriptsFolder = filepath.Clean(resolvedPath)

	return cfg, path, nil
}

// Ensure creates Runstash's configuration file and scripts directory
// if they do not already exist.
//
// Existing configuration files are never overwritten.
// The configured scripts directory is created even when the
// configuration file already exists.
func Ensure() (string, error) {
	path, err := Path()
	if err != nil {
		return "", err
	}

	if _, err := os.Stat(path); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return path, fmt.Errorf(
				"inspect config %q: %w",
				path,
				err,
			)
		}

		cfg, err := Default()
		if err != nil {
			return path, err
		}

		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return path, fmt.Errorf(
				"create config directory: %w",
				err,
			)
		}

		if err := writeDefaultConfig(path, cfg); err != nil {
			if !errors.Is(err, os.ErrExist) {
				return path, fmt.Errorf(
					"create config: %w",
					err,
				)
			}
		}
	}

	cfg, _, err := Load()
	if err != nil {
		return path, err
	}

	if err := os.MkdirAll(cfg.ScriptsFolder, 0o700); err != nil {
		return path, fmt.Errorf(
			"create scripts directory %q: %w",
			cfg.ScriptsFolder,
			err,
		)
	}

	info, err := os.Stat(cfg.ScriptsFolder)
	if err != nil {
		return path, fmt.Errorf(
			"inspect scripts directory %q: %w",
			cfg.ScriptsFolder,
			err,
		)
	}

	if !info.IsDir() {
		return path, fmt.Errorf(
			"scripts path %q is not a directory",
			cfg.ScriptsFolder,
		)
	}

	return path, nil
}

func writeDefaultConfig(path string, cfg *Config) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}

	created := true

	defer func() {
		if created {
			_ = file.Close()
			_ = os.Remove(path)
		}
	}()

	_, err = io.WriteString(
		file,
		"# Runstash configuration\n\n"+
			"# Directory containing your scripts.\n"+
			"# Supports ~ expansion; relative paths are resolved beside this file.\n",
	)
	if err != nil {
		return fmt.Errorf("write config header: %w", err)
	}

	if err := toml.NewEncoder(file).Encode(cfg); err != nil {
		return fmt.Errorf("encode default config: %w", err)
	}

	if err := file.Sync(); err != nil {
		return fmt.Errorf("sync config: %w", err)
	}

	if err := file.Close(); err != nil {
		return fmt.Errorf("close config: %w", err)
	}

	created = false

	return nil
}
