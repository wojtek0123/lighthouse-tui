package store

import (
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

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

func newTestSummaryStore(t *testing.T) (*SummaryStore, string) {
	t.Helper()

	dir := t.TempDir()

	s, err := NewSummaryStore(dir)
	if err != nil {
		t.Fatalf("NewSummaryStore() error = %v", err)
	}

	t.Cleanup(func() { _ = s.Close() })

	return s, dir
}

// newTestSummary returns a fully populated summary with the given id.
func newTestSummary(id uuid.UUID) Summary {
	return Summary{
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
}

func summaryPath(dir string, id uuid.UUID) string {
	return filepath.Join(dir, id.String()+summaryFileSuffix)
}

func tmpPath(dir string, id uuid.UUID) string {
	return filepath.Join(dir, id.String()+summaryTmpFileSuffix)
}

func writeFile(t *testing.T, path string, content []byte) {
	t.Helper()

	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func readSummaryFile(t *testing.T, path string) Summary {
	t.Helper()

	//nolint:gosec
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	var got Summary
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("got misformed json file, %v", err)
	}

	return got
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

func assertSummaryEqual(t *testing.T, want, got Summary) {
	t.Helper()

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

// ---------------------------------------------------------------------------
// tests
// ---------------------------------------------------------------------------

func TestNewSummaryStore(t *testing.T) {
	t.Run("creating directory", func(t *testing.T) {
		base := t.TempDir()

		s, err := NewSummaryStore(base)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		t.Cleanup(func() { _ = s.Close() })

		if s == nil || s.root == nil {
			t.Fatalf("expected store with non-nil root")
		}

		info, err := os.Stat(base)
		if err != nil {
			t.Fatalf("expected dir to exist: %v", err)
		}
		if !info.IsDir() {
			t.Fatalf("%s exists but is not a dir", base)
		}
	})

	t.Run("path is a file", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "file.txt")
		writeFile(t, file, []byte("x"))

		if s, err := NewSummaryStore(file); err == nil {
			_ = s.Close()
			t.Fatal("expected error when path is a file, got nil")
		}
	})
}

func TestSummaryStore_Save(t *testing.T) {
	var zeroID uuid.UUID

	tests := []struct {
		name string
		in   Summary
	}{
		{"writes file", newTestSummary(uuid.NewV7())},
		{"empty struct", Summary{}},
		{"missing some summary fields", Summary{ID: uuid.NewV7(), URL: exampleURL}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, dir := newTestSummaryStore(t)

			if err := s.Save(tt.in); err != nil {
				t.Fatal(err)
			}

			path := summaryPath(dir, tt.in.ID) // zero ID for the empty struct
			assertExists(t, path)
			assertSummaryEqual(t, tt.in, readSummaryFile(t, path))
		})
	}

	t.Run("empty struct is stored under the zero id", func(t *testing.T) {
		s, dir := newTestSummaryStore(t)

		if err := s.Save(Summary{}); err != nil {
			t.Fatal(err)
		}

		assertExists(t, summaryPath(dir, zeroID))
	})

	t.Run("overwrite summary", func(t *testing.T) {
		s, dir := newTestSummaryStore(t)

		want := newTestSummary(uuid.NewV7())
		if err := s.Save(want); err != nil {
			t.Fatal(err)
		}
		assertExists(t, summaryPath(dir, want.ID))

		want.URL = "https://new-example.com"
		if err := s.Save(want); err != nil {
			t.Fatal(err)
		}

		got := readSummaryFile(t, summaryPath(dir, want.ID))
		if got.URL != want.URL {
			t.Errorf("URL = %q, want %q", got.URL, want.URL)
		}
	})
}

func TestSummaryStore_List(t *testing.T) {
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

	t.Run("reads only valid summaries", func(t *testing.T) {
		store, dir := newTestSummaryStore(t)

		for range 4 {
			if err := store.Save(newTestSummary(uuid.NewV7())); err != nil {
				t.Fatal(err)
			}
		}

		// files that must be ignored
		for _, name := range []string{
			uuid.NewV7().String() + summaryTmpFileSuffix,
			uuid.NewV7().String() + ".json",
			uuid.NewV7().String() + ".summary.json.json",
			uuid.NewV7().String() + ".summary",
		} {
			writeFile(t, filepath.Join(dir, name), nil)
		}

		// directories that must be ignored
		for _, name := range []string{"summary", "report"} {
			if err := os.Mkdir(filepath.Join(dir, name), 0o700); err != nil {
				t.Fatalf("make dir: %v", err)
			}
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

func TestSummaryStore_Load(t *testing.T) {
	roundTrips := []struct {
		name string
		in   Summary
	}{
		{"loads file", newTestSummary(uuid.NewV7())},
		{"default values", Summary{}},
	}

	for _, tt := range roundTrips {
		t.Run(tt.name, func(t *testing.T) {
			store, _ := newTestSummaryStore(t)

			if err := store.Save(tt.in); err != nil {
				t.Fatal(err)
			}

			got, err := store.Load(tt.in.ID)
			if err != nil {
				t.Fatal(err)
			}

			assertSummaryEqual(t, tt.in, got)
		})
	}

	t.Run("file not exists", func(t *testing.T) {
		store, dir := newTestSummaryStore(t)
		id := uuid.NewV7()

		got, err := store.Load(id)

		assertNotExists(t, summaryPath(dir, id))
		if err == nil {
			t.Fatal("expected to get error")
		}
		if got != (Summary{}) {
			t.Fatalf("expected zero summary, got %v", got)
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
			t.Run(tc.name, func(t *testing.T) {
				id := uuid.NewV7()
				writeFile(t, summaryPath(dir, id), tc.content)

				if _, err := store.Load(id); err == nil {
					t.Errorf("expected to get an error for %q", tc.content)
				}
			})
		}
	})
}

func TestSummaryStore_loadByName(t *testing.T) {
	t.Run("invalid file names", func(t *testing.T) {
		s, dir := newTestSummaryStore(t)

		// fixtures
		if err := os.Mkdir(filepath.Join(dir, "adir"), 0o700); err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(dir, "empty.json"), nil)
		writeFile(t, filepath.Join(dir, "bad.json"), []byte("{nope"))

		outside := filepath.Join(t.TempDir(), "outside.json")
		writeFile(t, outside, []byte(`{}`))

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
				assertSummaryEqual(t, Summary{}, got)
			})
		}
	})
}

func TestSummaryStore_SoftDelete(t *testing.T) {
	t.Run("deletes summary", func(t *testing.T) {
		store, dir := newTestSummaryStore(t)
		id := uuid.NewV7()
		data := []byte(`{test:"OK"}`)

		writeFile(t, summaryPath(dir, id), data)

		if err := store.SoftDelete(id); err != nil {
			t.Fatal(err)
		}

		tmp := tmpPath(dir, id)
		assertExists(t, tmp)

		//nolint:gosec
		got, err := os.ReadFile(tmp)
		if err != nil {
			t.Fatalf("tmp file missing: %v", err)
		}
		if string(got) != string(data) {
			t.Errorf("tmp content = %q, want %q", got, data)
		}
	})

	t.Run("missing summary", func(t *testing.T) {
		store, _ := newTestSummaryStore(t)

		if err := store.SoftDelete(uuid.NewV7()); err == nil {
			t.Error("expected an error when summary doesn't exist")
		}
	})
}

func TestSummaryStore_Restore(t *testing.T) {
	t.Run("restores summary", func(t *testing.T) {
		store, dir := newTestSummaryStore(t)
		id := uuid.NewV7()

		writeFile(t, tmpPath(dir, id), nil)

		if err := store.Restore(id); err != nil {
			t.Fatal(err)
		}

		assertNotExists(t, tmpPath(dir, id))
		assertExists(t, summaryPath(dir, id))

		if err := store.Restore(id); err == nil {
			t.Error("expected error for second restore call, got nil")
		}
	})

	t.Run("returns error when file does not exist", func(t *testing.T) {
		store, _ := newTestSummaryStore(t)

		if err := store.Restore(uuid.NewV7()); err == nil {
			t.Error("expected an error, got nil")
		}
	})

	t.Run("leaves other summaries untouched", func(t *testing.T) {
		store, dir := newTestSummaryStore(t)
		id1, id2 := uuid.NewV7(), uuid.NewV7()

		writeFile(t, tmpPath(dir, id1), nil)
		writeFile(t, tmpPath(dir, id2), nil)

		if err := store.Restore(id1); err != nil {
			t.Fatal(err)
		}

		assertExists(t, tmpPath(dir, id2))
		assertNotExists(t, summaryPath(dir, id2))
	})
}

func TestSummaryStore_HardDelete(t *testing.T) {
	t.Run("removes only target tmp file", func(t *testing.T) {
		s, dir := newTestSummaryStore(t)
		id, otherID := uuid.NewV7(), uuid.NewV7()

		targetTmp := tmpPath(dir, id)
		targetSummary := summaryPath(dir, id)
		otherTmp := tmpPath(dir, otherID)

		for _, p := range []string{targetTmp, targetSummary, otherTmp} {
			writeFile(t, p, []byte("{}"))
		}

		if err := s.HardDelete(id); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		assertNotExists(t, targetTmp)
		assertExists(t, targetSummary)
		assertExists(t, otherTmp)
	})

	t.Run("returns nil for tmp file which doesn't exist", func(t *testing.T) {
		store, _ := newTestSummaryStore(t)

		if err := store.HardDelete(uuid.NewV7()); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}
