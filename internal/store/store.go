package store

import (
	"fmt"
	"os"
	"path/filepath"
)

const app = "lighthouse-tui"

const (
	writePermission = 0o600
	makePermission  = 0o750
)

// DefaultDir returns default app directory to store data.
func DefaultDir() (string, error) {
	home, err := os.UserHomeDir()

	if err != nil {
		return "", fmt.Errorf("failed to get home dir %w", err)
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

// EmptyTrash pernamently deletes file from trash dir.
func EmptyTrash() error {
	dir, err := DefaultDir()

	if err != nil {
		return fmt.Errorf("empty trash default dir: %w", err)
	}

	if err := os.RemoveAll(filepath.Join(dir, "trash")); err != nil {
		return fmt.Errorf("hard delete: %w", err)
	}
	return nil
}
