package store

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

const windowsOS = "windows"

func homeEnvVar() string {
	switch runtime.GOOS {
	case windowsOS:
		return "USERPROFILE"
	case "plan9":
		return "home"
	default:
		return "HOME"
	}
}

func TestDefaultDir(t *testing.T) {
	t.Run("builds path under home dir", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv(homeEnvVar(), home)

		want := filepath.Join(home, ".local", "share", app)
		if runtime.GOOS == windowsOS {
			localAppData := filepath.Join(home, "AppData", "Local")
			t.Setenv("LOCALAPPDATA", localAppData)
			want = filepath.Join(localAppData, app)
		}

		got, err := DefaultDir()
		if err != nil {
			t.Fatalf("DefaultDir() error = %v", err)
		}
		if got != want {
			t.Errorf("DefaultDir() = %q, want %q", got, want)
		}
	})

	t.Run("no home dir", func(t *testing.T) {
		t.Setenv(homeEnvVar(), "")

		dir, err := DefaultDir()

		if err == nil {
			t.Fatalf("expected error")
		}
		if dir != "" {
			t.Fatalf("expected empty string")
		}
	})

	t.Run("set XDG_DATA_HOME env", func(t *testing.T) {
		if runtime.GOOS == windowsOS {
			t.Skip("you have wrong os")
		}
		home := t.TempDir()
		t.Setenv("XDG_DATA_HOME", home)

		got, err := DefaultDir()

		if err != nil {
			t.Fatalf("UserHomeDir() error = %v", err)
		}
		want := filepath.Join(home, app)
		if got != want {
			t.Errorf("DefaultDir() = %q, want %q", got, want)
		}
	})

	t.Run("no XDG_DATA_HOME env", func(t *testing.T) {
		if runtime.GOOS == windowsOS {
			t.Skip("you have wrong os")
		}
		home, err := os.UserHomeDir()

		if err != nil {
			t.Fatalf("UserHomeDir() error = %v", err)
		}

		t.Setenv("XDG_DATA_HOME", "")
		got, err := DefaultDir()

		if err != nil {
			t.Fatalf("DefaultDir() error = %v", err)
		}

		want := filepath.Join(home, ".local", "share", app)
		if got != want {
			t.Errorf("DefaultDir() = %q, want %q", got, want)
		}
	})

	t.Run("windows LOCALAPPDATA env", func(t *testing.T) {
		if runtime.GOOS != windowsOS {
			t.Skip("only windows test, you have wrong os")
		}
		home := t.TempDir()
		localAppData := filepath.Join(home, "AppData", "Local")
		t.Setenv("LOCALAPPDATA", localAppData)
		got, err := DefaultDir()

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		want := filepath.Join(home, "AppData", "Local", app)
		if got != want {
			t.Errorf("DefaultDir() = %q, want %q", got, want)
		}
	})

	t.Run("windows NO LOCALAPPDATA env", func(t *testing.T) {
		if runtime.GOOS != windowsOS {
			t.Skip("windows-only test")
		}
		home := t.TempDir()
		t.Setenv("USERPROFILE", home)
		t.Setenv("LOCALAPPDATA", "")

		got, err := DefaultDir()
		if err != nil {
			t.Fatalf("DefaultDir() error = %v", err)
		}

		want := filepath.Join(home, "AppData", "Local", app)
		if got != want {
			t.Errorf("DefaultDir() = %q, want %q", got, want)
		}
	})
}
