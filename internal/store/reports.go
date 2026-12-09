// Package store provides based operations to manage local files.
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"uuid"

	"github.com/wojtek0123/lighthouse-tui/internal/report"
)

const (
	reportFileSuffix    = ".report.json"
	reportTmpFileSuffix = ".report.json.tmp"
)

// ReportStore manages reports on local disk.
type ReportStore struct {
	root *os.Root
}

// NewReportStore creates report store to manage report locally.
func NewReportStore(dir string) (*ReportStore, error) {
	if err := os.MkdirAll(dir, makePermission); err != nil {
		return nil, fmt.Errorf("create app dir: %w", err)
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("open store root: %w", err)
	}

	return &ReportStore{root: root}, nil
}

// Save stores a report on local disk in app dir.
func (s *ReportStore) Save(id uuid.UUID, data []byte) error {
	name := id.String() + reportFileSuffix

	if err := s.root.WriteFile(name, data, writePermission); err != nil {
		return fmt.Errorf("failed to save report %w", err)
	}

	return nil
}

// SoftDelete renames report by adding a suffix ".tmp". Make sure you deleted a report summary of this report.
func (s *ReportStore) SoftDelete(id uuid.UUID) error {
	if err := s.root.Rename(id.String()+reportFileSuffix, id.String()+reportTmpFileSuffix); err != nil {
		return fmt.Errorf("error moving report summary: %w", err)
	}

	return nil
}

// HardDelete permanently deletes the tmp file.
// Files that do not exist are ignored.
func (s *ReportStore) HardDelete(id uuid.UUID) error {
	name := id.String() + reportTmpFileSuffix

	if err := s.root.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("deleting %s: %w", name, err)
	}

	return nil
}

// Load reads report from local disk based on ID.
func (s *ReportStore) Load(id uuid.UUID) (*report.Report, error) {
	name := id.String() + reportFileSuffix
	f, err := s.root.Open(name)

	if err != nil {
		return nil, fmt.Errorf("open report %s: %w", name, err)
	}

	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("close file open: %w", cerr)
		}
	}()

	var r report.Report

	if err := json.NewDecoder(f).Decode(&r); err != nil {
		return nil, fmt.Errorf("decode report %s: %w", name, err)
	}

	return &r, nil
}

// Close closes the report store root.
func (s *ReportStore) Close() error {
	if err := s.root.Close(); err != nil {
		return fmt.Errorf("report store root close: %w", err)
	}
	return nil
}
