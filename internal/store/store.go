package store

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

const app = "lighthouse-tui"

const (
	writePermission = 0o600
	makePermission  = 0o750
)

// DefaultDir returns default app directory to store data. Create one if doesn't exist.
func DefaultDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("user home dir: %w", err)
	}

	if runtime.GOOS == "windows" {
		base := os.Getenv("LOCALAPPDATA")
		if base == "" {
			base = filepath.Join(home, "AppData", "Local")
		}
		return filepath.Join(base, app), nil
	}

	if base := os.Getenv("XDG_DATA_HOME"); base != "" {
		return filepath.Join(base, app), nil
	}
	return filepath.Join(home, ".local", "share", app), nil
}

// CreateDir creates dir with provided path.
func CreateDir(path string) error {
	if err := os.MkdirAll(path, makePermission); err != nil {
		return fmt.Errorf("failed to create dir at %s %w", path, err)
	}

	return nil
}
