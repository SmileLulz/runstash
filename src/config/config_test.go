package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/SmileLulz/runstash/src/appdirs"
)

func setupConfigEnvironment(t *testing.T) (string, string) {
	t.Helper()

	home := t.TempDir()
	t.Setenv("HOME", home)

	if runtime.GOOS == "windows" {
		t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
		t.Setenv("XDG_CONFIG_HOME", "")
	} else {
		t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "xdg-config"))
	}

	path, err := Path()
	if err != nil {
		t.Fatalf("Path() error = %v", err)
	}

	return filepath.Dir(path), path
}

func writeTestConfig(t *testing.T, path, contents string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("create config directory: %v", err)
	}

	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
}

func TestPath(t *testing.T) {
	configDir, path := setupConfigEnvironment(t)

	got, err := Path()
	if err != nil {
		t.Fatalf("Path() error = %v", err)
	}

	want := filepath.Join(configDir, "config.toml")

	if got != want || got != path {
		t.Fatalf("Path() = %q, want %q", got, want)
	}
}

func TestLoadReturnsDefaultsWhenConfigIsMissing(t *testing.T) {
	configDir, path := setupConfigEnvironment(t)

	cfg, gotPath, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if gotPath != path {
		t.Fatalf("Load() path = %q, want %q", gotPath, path)
	}

	want := filepath.Join(configDir, scriptsDirName)

	if cfg.ScriptsFolder != want {
		t.Fatalf("ScriptsFolder = %q, want %q", cfg.ScriptsFolder, want)
	}

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("Load() should not create config; stat error = %v", err)
	}

	if _, err := os.Stat(want); !os.IsNotExist(err) {
		t.Fatalf("Load() should not create scripts directory; stat error = %v", err)
	}
}

func TestEnsureCreatesDefaultConfig(t *testing.T) {
	configDir, expectedPath := setupConfigEnvironment(t)

	gotPath, err := Ensure()
	if err != nil {
		t.Fatalf("Ensure() error = %v", err)
	}

	if gotPath != expectedPath {
		t.Fatalf("Ensure() path = %q, want %q", gotPath, expectedPath)
	}

	data, err := os.ReadFile(gotPath)
	if err != nil {
		t.Fatalf("read config created by Ensure(): %v", err)
	}

	if !strings.Contains(string(data), "scripts_folder") {
		t.Fatalf("created config lacks scripts_folder: %s", data)
	}

	cfg, path, err := Load()
	if err != nil {
		t.Fatalf("Load() after Ensure() error = %v", err)
	}

	if path != expectedPath {
		t.Fatalf("Load() path = %q, want %q", path, expectedPath)
	}

	want := filepath.Join(configDir, scriptsDirName)

	if cfg.ScriptsFolder != want {
		t.Fatalf("ScriptsFolder = %q, want %q", cfg.ScriptsFolder, want)
	}

	info, err := os.Stat(cfg.ScriptsFolder)
	if err != nil {
		t.Fatalf("scripts directory was not created: %v", err)
	}

	if !info.IsDir() {
		t.Fatalf("scripts path %q is not a directory", cfg.ScriptsFolder)
	}
}

func TestEnsureCreatesDefaultScriptsDirectory(t *testing.T) {
	configDir, _ := setupConfigEnvironment(t)

	if _, err := Ensure(); err != nil {
		t.Fatalf("Ensure() error = %v", err)
	}

	cfg, _, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	want := filepath.Join(configDir, scriptsDirName)

	if cfg.ScriptsFolder != want {
		t.Fatalf("ScriptsFolder = %q, want %q", cfg.ScriptsFolder, want)
	}

	info, err := os.Stat(want)
	if err != nil {
		t.Fatalf("scripts directory was not created: %v", err)
	}

	if !info.IsDir() {
		t.Fatalf("%q is not a directory", want)
	}
}

func TestLoadAbsoluteScriptsFolder(t *testing.T) {
	_, path := setupConfigEnvironment(t)

	customDir := filepath.Join(t.TempDir(), "my-scripts")

	writeTestConfig(t, path, "scripts_folder = "+strconv.Quote(customDir)+"\n")

	cfg, _, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.ScriptsFolder != customDir {
		t.Fatalf("ScriptsFolder = %q, want %q", cfg.ScriptsFolder, customDir)
	}
}

func TestLoadExpandsHome(t *testing.T) {
	_, path := setupConfigEnvironment(t)

	home, err := appdirs.Home()
	if err != nil {
		t.Fatalf("appdirs.Home() error = %v", err)
	}

	writeTestConfig(t, path, "scripts_folder = \"~/my-scripts\"\n")

	cfg, _, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	want := filepath.Join(home, "my-scripts")

	if cfg.ScriptsFolder != want {
		t.Fatalf("ScriptsFolder = %q, want %q", cfg.ScriptsFolder, want)
	}
}

func TestLoadResolvesRelativePathBesideConfig(t *testing.T) {
	configDir, path := setupConfigEnvironment(t)

	writeTestConfig(t, path, "scripts_folder = \"scripts-local\"\n")

	cfg, _, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	want := filepath.Join(configDir, "scripts-local")

	if cfg.ScriptsFolder != want {
		t.Fatalf("ScriptsFolder = %q, want %q", cfg.ScriptsFolder, want)
	}
}

func TestLoadDefaultsOmittedScriptsFolder(t *testing.T) {
	configDir, path := setupConfigEnvironment(t)

	writeTestConfig(t, path, "# Empty config is valid; defaults are applied.\n")

	cfg, _, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	want := filepath.Join(configDir, scriptsDirName)

	if cfg.ScriptsFolder != want {
		t.Fatalf("ScriptsFolder = %q, want %q", cfg.ScriptsFolder, want)
	}
}

func TestLoadRejectsMalformedTOML(t *testing.T) {
	_, path := setupConfigEnvironment(t)

	writeTestConfig(t, path, "scripts_folder = [\n")

	if _, _, err := Load(); err == nil {
		t.Fatal("Load() error = nil, want malformed TOML error")
	}
}

func TestLoadRejectsUnknownKey(t *testing.T) {
	_, path := setupConfigEnvironment(t)

	writeTestConfig(
		t,
		path,
		"scripts_folder = \"scripts\"\n"+
			"script_folder = \"typo\"\n",
	)

	if _, _, err := Load(); err == nil ||
		!strings.Contains(err.Error(), "script_folder") {
		t.Fatalf("Load() error = %v, want unknown-key error", err)
	}
}

func TestLoadRejectsEmptyScriptsFolder(t *testing.T) {
	_, path := setupConfigEnvironment(t)

	writeTestConfig(t, path, "scripts_folder = \"  \"\n")

	if _, _, err := Load(); err == nil ||
		!strings.Contains(err.Error(), "must not be empty") {
		t.Fatalf("Load() error = %v, want empty scripts_folder error", err)
	}
}

func TestLoadRejectsUnsupportedTildeExpansion(t *testing.T) {
	_, path := setupConfigEnvironment(t)

	writeTestConfig(t, path, "scripts_folder = \"~other/scripts\"\n")

	if _, _, err := Load(); err == nil ||
		!strings.Contains(err.Error(), "unsupported home expansion") {
		t.Fatalf("Load() error = %v, want unsupported tilde expansion error", err)
	}
}

func TestEnsureDoesNotOverwriteExistingConfig(t *testing.T) {
	configDir, path := setupConfigEnvironment(t)

	contents := "scripts_folder = \"custom\"\n"
	writeTestConfig(t, path, contents)

	if _, err := Ensure(); err != nil {
		t.Fatalf("Ensure() error = %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read existing config: %v", err)
	}

	if string(data) != contents {
		t.Fatalf(
			"Ensure() changed existing config: got %q, want %q",
			data,
			contents,
		)
	}

	customDir := filepath.Join(configDir, "custom")

	info, err := os.Stat(customDir)
	if err != nil {
		t.Fatalf("custom scripts directory was not created: %v", err)
	}

	if !info.IsDir() {
		t.Fatalf("%q is not a directory", customDir)
	}
}

func TestEnsureCreatesCustomScriptsDirectory(t *testing.T) {
	_, path := setupConfigEnvironment(t)

	customDir := filepath.Join(
		t.TempDir(),
		"custom",
		"nested",
		"scripts",
	)

	writeTestConfig(t, path, "scripts_folder = "+strconv.Quote(customDir)+"\n")

	if _, err := Ensure(); err != nil {
		t.Fatalf("Ensure() error = %v", err)
	}

	info, err := os.Stat(customDir)
	if err != nil {
		t.Fatalf("custom scripts directory was not created: %v", err)
	}

	if !info.IsDir() {
		t.Fatalf("%q is not a directory", customDir)
	}
}

func TestEnsureRecreatesMissingScriptsDirectory(t *testing.T) {
	_, path := setupConfigEnvironment(t)

	customDir := filepath.Join(t.TempDir(), "custom-scripts")

	contents := "scripts_folder = " + strconv.Quote(customDir) + "\n"
	writeTestConfig(t, path, contents)

	if _, err := Ensure(); err != nil {
		t.Fatalf("first Ensure() error = %v", err)
	}

	if err := os.RemoveAll(customDir); err != nil {
		t.Fatal(err)
	}

	if _, err := Ensure(); err != nil {
		t.Fatalf("second Ensure() error = %v", err)
	}

	info, err := os.Stat(customDir)
	if err != nil {
		t.Fatalf("scripts directory was not recreated: %v", err)
	}

	if !info.IsDir() {
		t.Fatalf("%q is not a directory", customDir)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != contents {
		t.Fatalf("Ensure() modified existing config: got %q, want %q", data, contents)
	}
}
