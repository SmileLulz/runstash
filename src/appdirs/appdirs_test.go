package appdirs

import (
	"path/filepath"
	"runtime"
	"testing"
)

func TestHomePrefersHOME(t *testing.T) {
	want := t.TempDir()
	t.Setenv("HOME", want)

	got, err := Home()
	if err != nil {
		t.Fatalf("Home() error = %v", err)
	}

	if got != want {
		t.Fatalf("Home() = %q, want %q", got, want)
	}
}

func TestConfigDirUsesPlatformEnvironment(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	app := "runstash-test"
	var want string

	if runtime.GOOS == "windows" {
		appData := filepath.Join(home, "AppData", "Roaming")
		t.Setenv("APPDATA", appData)

		want = filepath.Join(appData, app)
	} else {
		xdg := filepath.Join(home, "xdg-config")
		t.Setenv("XDG_CONFIG_HOME", xdg)

		want = filepath.Join(xdg, app)
	}

	got, err := ConfigDir(app)
	if err != nil {
		t.Fatalf("ConfigDir() error = %v", err)
	}

	if got != want {
		t.Fatalf("ConfigDir() = %q, want %q", got, want)
	}
}

func TestConfigDirFallsBackToHomeConfig(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows uses APPDATA when available")
	}

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")

	got, err := ConfigDir("runstash-test")
	if err != nil {
		t.Fatalf("ConfigDir() error = %v", err)
	}

	want := filepath.Join(home, ".config", "runstash-test")

	if got != want {
		t.Fatalf("ConfigDir() = %q, want %q", got, want)
	}
}

func TestConfigDirRejectsEmptyAppName(t *testing.T) {
	if _, err := ConfigDir(" "); err == nil {
		t.Fatal("ConfigDir() error = nil, want an error")
	}
}

func TestExpandHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	tests := []struct {
		name string
		path string
		want string
	}{
		{
			name: "home only",
			path: "~",
			want: home,
		},
		{
			name: "home relative path",
			path: "~/scripts/backup.sh",
			want: filepath.Join(home, "scripts", "backup.sh"),
		},
		{
			name: "ordinary relative path",
			path: filepath.Join("scripts", "backup.sh"),
			want: filepath.Join("scripts", "backup.sh"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ExpandHome(tt.path)
			if err != nil {
				t.Fatalf("ExpandHome(%q) error = %v", tt.path, err)
			}

			if got != tt.want {
				t.Errorf(
					"ExpandHome(%q) = %q, want %q",
					tt.path,
					got,
					tt.want,
				)
			}
		})
	}
}

func TestExpandHomeRejectsNamedUser(t *testing.T) {
	if _, err := ExpandHome("~someone/scripts"); err == nil {
		t.Fatal("ExpandHome() error = nil, want an error")
	}
}
