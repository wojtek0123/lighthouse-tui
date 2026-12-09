package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/google/go-cmp/cmp"
)

const exampleURL = "https://example.com"

func newTestSummaryStore(t *testing.T) (*SummaryStore, string) {
	dir := t.TempDir()

	s, err := NewSummaryStore(dir)
	if err != nil {
		t.Fatalf("NewReportStore() error = %v", err)
	}

	t.Cleanup(func() { _ = s.Close() })

	return s, dir
}

func writeTestFile(t *testing.T, path string) {
	t.Helper()

	if err := os.WriteFile(path, []byte("{}"), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func assertExists(t *testing.T, path string) {
	t.Helper()

	if _, err := os.Stat(path); err != nil {
		t.Errorf("expected %s to exist: %v", path, err)
	}
}

func assertNotExists(t *testing.T, path string) {
	t.Helper()

	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("expected %s to not exist, got: %v", path, err)
	}
}

func TestSummaryTest(t *testing.T) {
	t.Run("creating directory", func(t *testing.T) {
		base := t.TempDir()
		s, err := NewSummaryStore(base)

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if s == nil || s.root == nil {
			t.Fatalf("expected store with non-nil root")
		}
		info, err := os.Stat(base)
		if os.IsNotExist(err) {
			t.Fatalf("expected dir to exist: %v", err)
		}
		if !info.IsDir() {
			t.Fatalf("%s exists but is not a dir", base)
		}
		_ = s.Close()
	})

	t.Run("path is a file", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "file.txt")
		if err := os.WriteFile(file, []byte("x"), writePermission); err != nil {
			t.Fatal(err)
		}

		if s, err := NewSummaryStore(file); err == nil {
			_ = s.Close()
			t.Fatal("expected error when path is a file, got nil")
		}
	})
}

func TestSummaryTest_Save(t *testing.T) {
	t.Run("writes file", func(t *testing.T) {
		s, dir := newTestSummaryStore(t)

		id := uuid.NewV7()
		want := Summary{
			ID:        id,
			URL:       exampleURL,
			CreatedAt: time.Now().UTC().Local(),
			Scores: Score{
				Performance:     100,
				Accessibility:   100,
				BestPractices:   100,
				SEO:             100,
				AgenticBrowsing: 100,
			},
		}

		if err := s.Save(want); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(dir, id.String()+summaryFileSuffix)); err != nil {
			t.Errorf("not found saved summary, stat err = %v", err)
		}
		//nolint:gosec
		data, err := os.ReadFile(filepath.Join(dir, id.String()+summaryFileSuffix))

		if err != nil {
			t.Fatal(err)
		}

		var got Summary

		if err := json.NewDecoder(bytes.NewReader(data)).Decode(&got); err != nil {
			t.Fatalf("got misformed json file, %v", err)
		}

		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("empty struct", func(t *testing.T) {
		s, dir := newTestSummaryStore(t)

		want := Summary{}
		if err := s.Save(want); err != nil {
			t.Fatalf("saved empty summary, error expected")
		}

		if _, err := os.Stat(filepath.Join(dir, "00000000-0000-0000-0000-000000000000"+summaryFileSuffix)); err != nil {
			t.Errorf("not found saved summary, stat err = %v", err)
		}

		//nolint:gosec
		data, err := os.ReadFile(filepath.Join(dir, "00000000-0000-0000-0000-000000000000"+summaryFileSuffix))

		if err != nil {
			t.Fatal(err)
		}

		var got Summary

		if err := json.NewDecoder(bytes.NewReader(data)).Decode(&got); err != nil {
			t.Fatalf("got misformed json file, %v", err)
		}

		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("overwrite summary", func(t *testing.T) {
		s, dir := newTestSummaryStore(t)
		id := uuid.NewV7()
		initURL := exampleURL
		want := Summary{
			ID:        id,
			URL:       initURL,
			CreatedAt: time.Now().UTC().Local(),
			Scores: Score{
				Performance:     100,
				Accessibility:   100,
				BestPractices:   100,
				SEO:             100,
				AgenticBrowsing: 100,
			},
		}
		if err := s.Save(want); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(dir, id.String()+summaryFileSuffix)); err != nil {
			t.Errorf("not found saved summary, stat err = %v", err)
		}

		want.URL = "https://new-example.com"

		if err := s.Save(want); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(dir, id.String()+summaryFileSuffix)); err != nil {
			t.Errorf("not found saved summary, stat err = %v", err)
		}
		//nolint:gosec
		data, err := os.ReadFile(filepath.Join(dir, id.String()+summaryFileSuffix))

		if err != nil {
			t.Fatal(err)
		}

		var got Summary

		if err := json.NewDecoder(bytes.NewReader(data)).Decode(&got); err != nil {
			t.Fatalf("got misformed json file, %v", err)
		}

		if initURL == got.URL {
			t.Errorf("expected different URL got the same: %s", initURL)
		}
	})

	t.Run("missing some summary fields", func(t *testing.T) {
		store, dir := newTestSummaryStore(t)
		id := uuid.NewV7()
		initURL := exampleURL
		want := Summary{
			ID:  id,
			URL: initURL,
		}
		if err := store.Save(want); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(dir, id.String()+summaryFileSuffix)); err != nil {
			t.Errorf("not found saved summary, stat err = %v", err)
		}
	})
}

func TestSummaryStore_list(t *testing.T) {
	t.Run("no saved summaries", func(t *testing.T) {
		store, _ := newTestSummaryStore(t)

		ss, err := store.List()

		if err != nil {
			t.Fatal(err)
		}

		if len(ss) != 0 {
			t.Fatalf("expected empty list, got %d", len(ss))
		}
	})

	t.Run("reads summaries", func(t *testing.T) {
		store, dir := newTestSummaryStore(t)

		summary := Summary{
			ID:        uuid.NewV7(),
			URL:       exampleURL,
			CreatedAt: time.Now().UTC().Local(),
			Scores: Score{
				Performance:     100,
				Accessibility:   100,
				BestPractices:   100,
				SEO:             100,
				AgenticBrowsing: 100,
			},
		}

		for i := 0; i < 4; i++ {
			summary.ID = uuid.NewV7()

			if err := store.Save(summary); err != nil {
				t.Fatal(err)
			}
		}

		wrongs := []string{
			uuid.NewV7().String() + summaryTmpFileSuffix,
			uuid.NewV7().String() + ".json",
			uuid.NewV7().String() + ".summary.json.json",
			uuid.NewV7().String() + ".summary",
		}

		for _, name := range wrongs {
			if err := os.WriteFile(filepath.Join(dir, name), []byte{}, writePermission); err != nil {
				t.Errorf("write file: %v", err)
			}
		}

		if err := os.Mkdir(filepath.Join(dir, "summary"), writePermission); err != nil {
			t.Errorf("make dir: %v", err)
		}
		if err := os.Mkdir(filepath.Join(dir, "report"), writePermission); err != nil {
			t.Errorf("make dir: %v", err)
		}

		ss, err := store.List()
		if err != nil {
			t.Fatal(err)
		}
		if len(ss) != 4 {
			t.Fatalf("expected 4 summaries, but got %d", len(ss))
		}
	})
}

func TestSummaryStore_load(t *testing.T) {
	t.Run("loads file", func(t *testing.T) {
		store, _ := newTestSummaryStore(t)
		id := uuid.NewV7()
		want := Summary{
			ID:        id,
			URL:       exampleURL,
			CreatedAt: time.Now().UTC().Local(),
			Scores: Score{
				Performance:     100,
				Accessibility:   100,
				BestPractices:   100,
				SEO:             100,
				AgenticBrowsing: 100,
			},
		}

		if err := store.Save(want); err != nil {
			t.Fatal(err)
		}

		got, err := store.Load(id)

		if err != nil {
			t.Fatal(err)
		}

		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("file not exists", func(t *testing.T) {
		store, dir := newTestSummaryStore(t)
		id := uuid.NewV7()
		want := Summary{}

		got, err := store.Load(id)

		//nolint:gosec
		if _, err := os.ReadFile(filepath.Join(dir, id.String()+summaryFileSuffix)); os.IsExist(err) {
			t.Fatalf("expected to not found summary")
		}
		if err == nil {
			t.Fatal("expected to got error")
		}
		if got != want {
			t.Fatalf("expected %v, got %v", want, got)
		}
	})

	t.Run("empty json file", func(t *testing.T) {
		store, dir := newTestSummaryStore(t)
		id := uuid.NewV7()

		if err := os.WriteFile(filepath.Join(dir, id.String()+summaryFileSuffix), []byte{}, writePermission); err != nil {
			t.Fatal(err)
		}

		_, err := store.Load(id)

		if err == nil {
			t.Fatal("expected to get error")
		}
	})

	t.Run("default values", func(t *testing.T) {
		store, _ := newTestSummaryStore(t)
		id, err := uuid.Parse("00000000-0000-0000-0000-000000000000")

		if err != nil {
			t.Fatal(err)
		}

		want := Summary{}
		if err := store.Save(want); err != nil {
			t.Fatal(err)
		}

		got, err := store.Load(id)
		if err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff(got, want); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("malformed json", func(t *testing.T) {
		store, dir := newTestSummaryStore(t)

		cases := []struct {
			name    string
			content []byte
		}{
			{"empty", nil},
			{"truncated json", []byte("{nope")},
			{"invalid json", []byte("{ID: '',}")},
		}

		for _, tc := range cases {
			id := uuid.NewV7()
			path := filepath.Join(dir, id.String()+summaryFileSuffix)

			if err := os.WriteFile(path, tc.content, 0o600); err != nil {
				t.Fatalf("write %s file: %v", tc.name, err)
			}

			_, err := store.Load(id)

			if err == nil {
				t.Errorf("expected to get an error for %v", tc.content)
			}
		}
	})
}

func TestSummaryStore_loadByName(t *testing.T) {
	// t.Run("loads file", func(t *testing.T) {
	//
	// })

	t.Run("invalid file names", func(t *testing.T) {
		s, dir := newTestSummaryStore(t)

		// fixtures
		_ = os.Mkdir(filepath.Join(dir, "adir"), 0o700)
		_ = os.WriteFile(filepath.Join(dir, "empty.json"), nil, 0o600)
		_ = os.WriteFile(filepath.Join(dir, "bad.json"), []byte("{nope"), 0o600)

		outside := filepath.Join(t.TempDir(), "outside.json")
		_ = os.WriteFile(outside, []byte(`{}`), 0o600)
		if err := os.Symlink(outside, filepath.Join(dir, "escape.json")); err != nil {
			t.Logf("symlink unsupported: %v", err) // skip that case on Windows
		}

		tests := []struct {
			name string
			file string
		}{
			{"empty name", ""},
			{"missing", "missing.json"},
			{"parent traversal", "../outside.json"},
			{"nested traversal", "a/../../outside.json"},
			{"absolute path", outside},
			{"symlink escaping root", "escape.json"},
			{"NUL byte", "bad\x00.json"},
			{"too long", strings.Repeat("a", 300) + ".json"},
			{"parent is a file", "bad.json/child"},
			{"directory", "adir"},
			{"empty file", "empty.json"},
			{"invalid json", "bad.json"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				got, err := s.loadByName(tt.file)
				if err == nil {
					t.Fatalf("loadByName(%q) = %+v, want error", tt.file, got)
				}
				if diff := cmp.Diff(got, Summary{}); diff != "" {
					t.Errorf("mismatch (-want +got):\n%s", diff)
				}
			})
		}
	})
}

func TestSummaryStore_softDelete(t *testing.T) {
	t.Run("deletes summary", func(t *testing.T) {
		store, dir := newTestSummaryStore(t)
		id := uuid.NewV7()
		data := []byte(`{test:"OK"}`)

		if err := os.WriteFile(filepath.Join(dir, id.String()+summaryFileSuffix), data, 0o600); err != nil {
			t.Fatal(err)
		}

		if err := store.SoftDelete(id); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(dir, id.String()+summaryTmpFileSuffix)); err != nil {
			t.Fatal(err)
		}

		//nolint:gosec
		got, err := os.ReadFile(filepath.Join(dir, id.String()+summaryTmpFileSuffix))
		if err != nil {
			t.Fatalf("tmp file missing: %v", err)
		}
		if string(got) != string(data) {
			t.Errorf("tmp content = %q, want %q", got, data)
		}
	})

	t.Run("missing summary", func(t *testing.T) {
		store, dir := newTestSummaryStore(t)

		if entries, _ := os.ReadDir(dir); len(entries) != 0 {
			t.Fatalf("expected to have empty directory")
		}

		if err := store.SoftDelete(uuid.NewV7()); err == nil {
			t.Errorf("expected to not get an error when summary doesn't exist")
		}
	})
}

func TestSummaryStore_restore(t *testing.T) {
	t.Run("restores summary", func(t *testing.T) {
		store, dir := newTestSummaryStore(t)
		id := uuid.NewV7()

		if err := os.WriteFile(filepath.Join(dir, id.String()+summaryTmpFileSuffix), []byte{}, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := store.Restore(id); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(dir, id.String()+summaryTmpFileSuffix)); os.IsExist(err) {
			t.Error("summary has not been restored")
		}
		if _, err := os.Stat(filepath.Join(dir, id.String()+summaryFileSuffix)); os.IsNotExist(err) {
			t.Errorf("failed to restore summary")
		}

		if err := store.Restore(id); err == nil {
			t.Errorf("expected error for second restore call, got nil ")
		}
	})

	t.Run("returns error when file does not exist", func(t *testing.T) {
		store, dir := newTestSummaryStore(t)
		id := uuid.NewV7()

		if entries, _ := os.ReadDir(dir); len(entries) != 0 {
			t.Errorf("expected to have empty directory but got %d entries", len(entries))
		}
		if err := store.Restore(id); err == nil {
			t.Errorf("expected to got an error but don't")
		}
	})

	t.Run("leaves other summaries untouched", func(t *testing.T) {
		store, dir := newTestSummaryStore(t)
		id1 := uuid.NewV7()
		id2 := uuid.NewV7()

		if err := os.WriteFile(filepath.Join(dir, id1.String()+summaryTmpFileSuffix), []byte{}, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, id2.String()+summaryTmpFileSuffix), []byte{}, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := store.Restore(id1); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(dir, id2.String()+summaryTmpFileSuffix)); os.IsNotExist(err) {
			t.Errorf("expected not restored summary to be untouched")
		}
	})
}

func TestSummaryStore_hardDelete(t *testing.T) {
	t.Run("removes onlyTarget tmp file", func(t *testing.T) {
		s, dir := newTestSummaryStore(t)
		id, otherID := uuid.New(), uuid.New()

		tmp := filepath.Join(dir, id.String()+summaryTmpFileSuffix)
		summary := filepath.Join(dir, id.String()+summaryFileSuffix)
		otherTmp := filepath.Join(dir, otherID.String()+summaryTmpFileSuffix)

		writeTestFile(t, tmp)
		writeTestFile(t, summary)
		writeTestFile(t, otherTmp)

		if err := s.HardDelete(id); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		assertNotExists(t, tmp)
		assertExists(t, summary)
		assertExists(t, otherTmp)
	})

	t.Run("return nil for tmp file which doesn't exist", func(t *testing.T) {
		store, _ := newTestSummaryStore(t)
		id := uuid.NewV7()

		if err := store.HardDelete(id); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}
