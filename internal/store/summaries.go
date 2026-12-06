package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"
	"uuid"
)

const (
	summaryFileSuffix    = ".summary.json"
	summaryTmpFileSuffix = ".summary.json.tmp"
)

// SummaryStore represents store state.
type SummaryStore struct {
	root *os.Root
}

// Score represents field in summary which holds basic score of lighthouse categories.
type Score struct {
	Performance     int `json:"performance"`
	Accessibility   int `json:"accessibility"`
	BestPractices   int `json:"best_practices"`
	SEO             int `json:"seo"`
	AgenticBrowsing int `json:"agentic_browsing"`
}

// Summary represents basic metadata about a lighthouse report.
type Summary struct {
	ID        uuid.UUID `json:"id"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
	Scores    Score     `json:"scores"`
}

// Summaries represents slice of summaries.
type Summaries []Summary

// GroupedSummaries represents grouped summaries by hostname.
type GroupedSummaries map[string]Summaries

// NewGroupedSummaries creates new instance of GroupedSummaries.
func NewGroupedSummaries() GroupedSummaries {
	return make(GroupedSummaries)
}

// NewSummaryStore creates summary store instance.
func NewSummaryStore(dir string) (*SummaryStore, error) {
	if err := os.MkdirAll(dir, makePermission); err != nil {
		return nil, fmt.Errorf("create app dir: %w", err)
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("open store root: %w", err)
	}

	return &SummaryStore{root: root}, nil
}

// Save writes file with summary.json suffix on local disk.
func (s *SummaryStore) Save(summary *Summary) error {
	data, err := json.Marshal(summary)

	if err != nil {
		return fmt.Errorf("failed to marshal summary %w", err)
	}

	if err := s.root.WriteFile(summary.ID.String()+summaryFileSuffix, data, writePermission); err != nil {
		return fmt.Errorf("failed to save report summary %w", err)
	}

	return nil
}

// List returns slice of summaries which are saved on local disk.
func (s *SummaryStore) List() (Summaries, error) {
	entries, err := os.ReadDir(s.root.Name())

	if err != nil {
		return nil, fmt.Errorf("failed to read summary files at application directory %w", err)
	}

	if len(entries) == 0 {
		return Summaries{}, nil
	}

	summaries := make(Summaries, 0, len(entries))

	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), summaryFileSuffix) {
			continue
		}

		summary, err := s.loadByName(e.Name())

		if err != nil {
			return nil, fmt.Errorf("summary read: %w", err)
		}

		summaries = append(summaries, summary)
	}

	return summaries, nil
}

// SoftDelete moves report summary to temporary trash dir.
func (s *SummaryStore) SoftDelete(id uuid.UUID) error {
	if err := s.root.Rename(id.String()+summaryFileSuffix, id.String()+summaryTmpFileSuffix); err != nil {
		return fmt.Errorf("moving report summary: %w", err)
	}

	return nil
}

// Restore restores report summary from temporary trash dir.
func (s *SummaryStore) Restore(id uuid.UUID) error {
	if err := s.root.Rename(id.String()+summaryTmpFileSuffix, id.String()+summaryFileSuffix); err != nil {
		return fmt.Errorf("restoring summary with %s ID: %w", id, err)
	}

	return nil
}

// HardDelete permanently delets report and summary files.
func (s *SummaryStore) HardDelete(id uuid.UUID) error {
	files := []string{
		id.String() + reportTmpFileSuffix,
		id.String() + summaryTmpFileSuffix,
	}

	errs := make([]error, 0, len(files))

	for _, f := range files {
		if err := s.root.Remove(f); err != nil {
			errs = append(errs, fmt.Errorf("deleting %s from trash: %w", f, err))
		}
	}

	if len(errs) != 0 {
		return errors.Join(errs...)
	}

	return nil
}

// Load reads a summary by ID from the store's base directory.
func (s *SummaryStore) Load(id uuid.UUID) (Summary, error) {
	return s.loadByName(id.String() + summaryFileSuffix)
}

// loadByName reads a summary from the named JSON file inside the store's
// base directory. The name is resolved through os.Root, so it cannot escape
// the directory (e.g. via "../" or symlinks).
func (s *SummaryStore) loadByName(name string) (summary Summary, err error) {
	f, err := s.root.Open(name)
	if err != nil {
		return Summary{}, fmt.Errorf("open file %s: %w", name, err)
	}

	defer func() {
		if cerr := f.Close(); cerr != nil {
			err = errors.Join(err, fmt.Errorf("close file %s: %w", name, cerr))
		}
	}()

	if err = json.NewDecoder(f).Decode(&summary); err != nil {
		return Summary{}, fmt.Errorf("decode summary %s: %w", name, err)
	}

	return
}

// Close closes the summary store root.
func (s *SummaryStore) Close() error {
	if err := s.root.Close(); err != nil {
		return fmt.Errorf("summary store root close: %w", err)
	}
	return nil
}

// Path returns path from summary.
func (s Summary) Path() string {
	u, err := url.Parse(s.URL)

	if err != nil {
		return ""
	}

	return u.Path
}

// Hostname returns hostname of a summary url.
func (s Summary) Hostname() string {
	u, err := url.Parse(s.URL)

	if err != nil {
		return ""
	}

	return u.Hostname()
}

// GroupByHostname groups summaries by hostname.
func (ss Summaries) GroupByHostname() GroupedSummaries {
	summaryByHostname := map[string]Summaries{}

	for _, summary := range ss {
		summaryByHostname[summary.Hostname()] = append(summaryByHostname[summary.Hostname()], summary)
	}

	return summaryByHostname
}

// Sort sort summaries by created at field.
func (ss Summaries) Sort() {
	slices.SortFunc(ss, func(i, j Summary) int {
		return j.CreatedAt.Compare(i.CreatedAt)
	})
}
