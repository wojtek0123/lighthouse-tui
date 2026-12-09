package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
	"uuid"

	"github.com/wojtek0123/lighthouse-tui/internal/report"
)

func newTestReportStore(t *testing.T) (*ReportStore, string) {
	t.Helper()

	dir := t.TempDir()

	s, err := NewReportStore(dir)
	if err != nil {
		t.Fatalf("NewReportStore() error = %v", err)
	}

	t.Cleanup(func() { _ = s.Close() })

	return s, dir
}

func TestNewReportStore(t *testing.T) {
	t.Run("creating directory", func(t *testing.T) {
		base := t.TempDir()
		s, err := NewReportStore(base)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if s == nil || s.root == nil {
			t.Fatal("expected store with non-nil root")
		}
		info, err := os.Stat(base)
		if err != nil {
			t.Fatalf("expected dir to exist: %v", err)
		}
		if !info.IsDir() {
			t.Fatalf("%s exists but is not a directory", base)
		}
		_ = s.Close()
	})

	t.Run("path is a file", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "file.txt")
		if err := os.WriteFile(file, []byte("x"), writePermission); err != nil {
			t.Fatal(err)
		}

		if s, err := NewReportStore(file); err == nil {
			_ = s.Close()
			t.Fatal("expected error when path is a file, got nil")
		}
	})
}

func TestReportStore_Save(t *testing.T) {
	t.Run("writes file with expected name and content", func(t *testing.T) {
		s, dir := newTestReportStore(t)
		id := uuid.New()
		data := []byte(`{"hello":"world"}`)

		if err := s.Save(id, data); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		//nolint:gosec
		got, err := os.ReadFile(filepath.Join(dir, id.String()+reportFileSuffix))
		if err != nil {
			t.Fatalf("reading saved file: %v", err)
		}
		if string(got) != string(data) {
			t.Errorf("content = %q, want %q", got, data)
		}
	})

	t.Run("overwrites existing report", func(t *testing.T) {
		s, dir := newTestReportStore(t)
		id := uuid.New()

		if err := s.Save(id, []byte("first-version-longer")); err != nil {
			t.Fatal(err)
		}
		if err := s.Save(id, []byte("second")); err != nil {
			t.Fatalf("Save() overwrite error = %v", err)
		}

		//nolint:gosec
		got, err := os.ReadFile(filepath.Join(dir, id.String()+reportFileSuffix))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != "second" {
			t.Errorf("content = %q, want %q", got, "second")
		}
	})

	t.Run("empty data", func(t *testing.T) {
		s, dir := newTestReportStore(t)
		id := uuid.New()

		if err := s.Save(id, nil); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		info, err := os.Stat(filepath.Join(dir, id.String()+reportFileSuffix))
		if err != nil {
			t.Fatal(err)
		}
		if info.Size() != 0 {
			t.Errorf("size = %d, want 0", info.Size())
		}
	})

	t.Run("error after close", func(t *testing.T) {
		s, _ := newTestReportStore(t)
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}

		if err := s.Save(uuid.New(), []byte("x")); err == nil {
			t.Fatal("expected error saving to closed store, got nil")
		}
	})
}

func TestReportStore_SoftDelete(t *testing.T) {
	t.Run("renames report to tmp suffix", func(t *testing.T) {
		s, dir := newTestReportStore(t)
		id := uuid.New()
		data := []byte(`{"a":1}`)

		if err := s.Save(id, data); err != nil {
			t.Fatal(err)
		}
		if err := s.SoftDelete(id); err != nil {
			t.Fatalf("SoftDelete() error = %v", err)
		}

		if _, err := os.Stat(filepath.Join(dir, id.String()+reportFileSuffix)); !os.IsNotExist(err) {
			t.Errorf("original file should be gone, stat err = %v", err)
		}

		//nolint:gosec
		got, err := os.ReadFile(filepath.Join(dir, id.String()+reportTmpFileSuffix))
		if err != nil {
			t.Fatalf("tmp file missing: %v", err)
		}
		if string(got) != string(data) {
			t.Errorf("tmp content = %q, want %q", got, data)
		}
	})

	t.Run("missing report returns error", func(t *testing.T) {
		s, _ := newTestReportStore(t)

		if err := s.SoftDelete(uuid.New()); err == nil {
			t.Fatal("expected error for non-existent report, got nil")
		}
	})

	t.Run("deleted report can no longer be loaded", func(t *testing.T) {
		s, _ := newTestReportStore(t)
		id := uuid.New()

		if err := s.Save(id, []byte(`{}`)); err != nil {
			t.Fatal(err)
		}
		if err := s.SoftDelete(id); err != nil {
			t.Fatal(err)
		}

		if _, err := s.Load(id); err == nil {
			t.Fatal("expected Load to fail after SoftDelete, got nil")
		}
	})
}

func TestReportStore_Load(t *testing.T) {
	t.Run("round trip", func(t *testing.T) {
		s, _ := newTestReportStore(t)
		id := uuid.New()

		want := report.Report{
			FinalURL:          "https://example.com",
			FetchTime:         time.Now().String(),
			LighthouseVersion: "0.13.1",
		}

		data, err := json.Marshal(want)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Save(id, data); err != nil {
			t.Fatal(err)
		}

		got, err := s.Load(id)
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if got == nil {
			t.Fatal("Load() returned nil report")
		}
		if !reflect.DeepEqual(*got, want) {
			t.Errorf("Load() = %+v, want %+v", *got, want)
		}
	})

	t.Run("missing report", func(t *testing.T) {
		s, _ := newTestReportStore(t)

		got, err := s.Load(uuid.New())
		if err == nil {
			t.Fatal("expected error for missing report, got nil")
		}
		if got != nil {
			t.Errorf("expected nil report, got %+v", got)
		}
		if !os.IsNotExist(unwrapAll(err)) {
			t.Logf("note: error is not an IsNotExist error: %v", err)
		}
	})

	t.Run("invalid json", func(t *testing.T) {
		s, _ := newTestReportStore(t)
		id := uuid.New()

		if err := s.Save(id, []byte(`{not valid json`)); err != nil {
			t.Fatal(err)
		}

		got, err := s.Load(id)
		if err == nil {
			t.Fatal("expected decode error, got nil")
		}
		if got != nil {
			t.Errorf("expected nil report, got %+v", got)
		}
	})

	t.Run("empty file", func(t *testing.T) {
		s, _ := newTestReportStore(t)
		id := uuid.New()

		if err := s.Save(id, nil); err != nil {
			t.Fatal(err)
		}

		if _, err := s.Load(id); err == nil {
			t.Fatal("expected EOF decode error for empty file, got nil")
		}
	})
}

func TestReportStore_Close(t *testing.T) {
	t.Run("first close succeeds", func(t *testing.T) {
		s, err := NewReportStore(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}

		if err := s.Close(); err != nil {
			t.Fatalf("Close() error = %v", err)
		}
	})

	t.Run("second close is a no-op", func(t *testing.T) {
		s, err := NewReportStore(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}

		// os.Root.Close is idempotent, so closing again must not fail or panic.
		if err := s.Close(); err != nil {
			t.Fatalf("second Close() error = %v, want nil", err)
		}
	})

	t.Run("operations fail after close", func(t *testing.T) {
		s, err := NewReportStore(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}

		id := uuid.New()

		if err := s.Save(id, []byte("x")); err == nil {
			t.Error("Save() on closed store: expected error, got nil")
		}
		if _, err := s.Load(id); err == nil {
			t.Error("Load() on closed store: expected error, got nil")
		}
		if err := s.SoftDelete(id); err == nil {
			t.Error("SoftDelete() on closed store: expected error, got nil")
		}
	})
}

// unwrapAll digs to the innermost error so os.IsNotExist works on wrapped errors.
func unwrapAll(err error) error {
	for {
		u, ok := err.(interface{ Unwrap() error })
		if !ok {
			return err
		}
		err = u.Unwrap()
	}
}
