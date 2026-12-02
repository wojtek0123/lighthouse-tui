// Package store provides based operations to manage local files.
package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"uuid"

	"github.com/wojtek0123/lighthouse-tui/internal/report"
)

const (
	reportFileSuffix    = ".report.json"
	reportTmpFileSuffix = ".report.json.tmp"
)

// ReportStore manages reports on local disk.
type ReportStore struct {
	dir string
}

// NewReportStore creates report store to manage report locally.
func NewReportStore(dir string) *ReportStore {
	return &ReportStore{dir: dir}
}

// Save stores a report on local disk in app dir.
func (s *ReportStore) Save(id uuid.UUID, data []byte) error {
	path := filepath.Join(s.dir, id.String()+reportFileSuffix)

	if err := os.WriteFile(path, data, writePermission); err != nil {
		return fmt.Errorf("failed to save report %w", err)
	}

	return nil
}

// Delete delets report from local disk. Make sure you deleted a report summary of this report.
func (s *ReportStore) SoftDelete(id uuid.UUID) error {
	if err := os.Rename(filepath.Join(s.dir, id.String()+reportFileSuffix), filepath.Join(s.dir, id.String()+reportTmpFileSuffix)); err != nil {
		return fmt.Errorf("error moving report summary: %w", err)
	}

	return nil
}

// Load reads report from local disk based on ID.
func (s *ReportStore) Load(id uuid.UUID) (*report.Report, error) {
	path := filepath.Join(s.dir, id.String()+reportFileSuffix)

	f, err := os.Open(path)

	if err != nil {
		return nil, fmt.Errorf("open report %s: %w", path, err)
	}

	defer f.Close()

	var r report.Report

	if err := json.NewDecoder(f).Decode(&r); err != nil {
		return nil, fmt.Errorf("decode report %s: %w", path, err)
	}

	return &r, nil
}
