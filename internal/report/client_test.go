package report

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"
)

const exampleURL = "https://example.com"

var reportJSON = []byte(`{
  "finalUrl": "https://example.com/",
  "fetchTime": "2026-12-12T10:30:00.000Z",
  "lighthouseVersion": "13.0.0",
  "audits": {
    "first-contentful-paint": {
      "title": "First Contentful Paint",
      "description": "Time at which the first text or image is painted.",
      "numericValue": 1020.5,
      "numericUnit": "millisecond",
      "displayValue": "1.0 s",
      "score": 0.98,
      "scoreDisplayMode": "numeric"
    },
    "largest-contentful-paint": {
      "title": "Largest Contentful Paint",
      "description": "Time at which the largest text or image is painted.",
      "numericValue": 2900,
      "numericUnit": "millisecond",
      "displayValue": "2.9 s",
      "score": 0.72,
      "scoreDisplayMode": "numeric"
    },
    "total-blocking-time": {
      "title": "Total Blocking Time",
      "description": "Sum of blocking time between FCP and Time to Interactive.",
      "numericValue": 140,
      "numericUnit": "millisecond",
      "displayValue": "140 ms",
      "score": 0.91,
      "scoreDisplayMode": "numeric"
    },
    "cumulative-layout-shift": {
      "title": "Cumulative Layout Shift",
      "description": "Measures the movement of visible elements.",
      "numericValue": 0.01,
      "numericUnit": "unitless",
      "displayValue": "0.01",
      "score": 1,
      "scoreDisplayMode": "numeric"
    },
    "speed-index": {
      "title": "Speed Index",
      "description": "How quickly page contents are visibly populated.",
      "numericValue": 1800,
      "numericUnit": "millisecond",
      "displayValue": "1.8 s",
      "score": 0.95,
      "scoreDisplayMode": "numeric"
    },
    "network-requests": {
      "title": "Network Requests",
      "description": "Lists the network requests made during page load.",
      "score": null,
      "scoreDisplayMode": "informative"
    }
  },
  "categories": {
    "performance": {
      "id": "performance",
      "title": "Performance",
      "score": 0.9,
      "auditRefs": [
        {"id": "first-contentful-paint", "weight": 10, "group": "metrics", "acronym": "FCP"},
        {"id": "largest-contentful-paint", "weight": 25, "group": "metrics", "acronym": "LCP"},
        {"id": "total-blocking-time", "weight": 30, "group": "metrics", "acronym": "TBT"},
        {"id": "cumulative-layout-shift", "weight": 25, "group": "metrics", "acronym": "CLS"},
        {"id": "speed-index", "weight": 10, "group": "metrics", "acronym": "SI"},
        {"id": "network-requests", "weight": 0, "group": "hidden"}
      ]
    }
  }
}`)

//nolint:unused
func killGroup(pid int) error {
	err := syscall.Kill(-pid, syscall.SIGKILL)
	if errors.Is(err, syscall.ESRCH) {
		return os.ErrProcessDone
	}
	return fmt.Errorf("kill group: %w", err)
}

//nolint:unused
func runTestLighthouse(ctx context.Context, url string) ([]byte, error) {
	return run(ctx, killGroup, "npx", "lighthouse", url,
		"--quiet", "--output=json", "--chrome-flags=--headless=new")
}

func run(ctx context.Context, kill func(int) error, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...) // #nosec G204
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = time.Second

	var cancelErr error
	cmd.Cancel = func() error {
		cancelErr = kill(cmd.Process.Pid)
		return cancelErr
	}

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("run %s: %w", name, errors.Join(ctx.Err(), cancelErr, err))
	}
	return output, nil
}

func Test_runLighthouse(t *testing.T) {
	t.Run("generate report", func(t *testing.T) {
		output, err := RunLighthouse(context.Background(), exampleURL)

		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if output == nil {
			t.Fatalf("expected get data, but got nil")
		}
	})

	t.Run("cancels report", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel() // cleanup

		timer := time.AfterFunc(2*time.Second, cancel)
		defer timer.Stop()

		start := time.Now()
		output, err := RunLighthouse(ctx, exampleURL)

		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
		if output != nil {
			t.Fatalf("expected nil output, got %d bytes", len(output))
		}
		if elapsed := time.Since(start); elapsed > 5*time.Second {
			t.Fatalf("cancellation took too long: %s", elapsed)
		}
	})

	t.Run("invalid url", func(t *testing.T) {
		output, err := RunLighthouse(context.Background(), "invalid.url")

		if err == nil {
			t.Fatalf("expected get error, but got nil")
		}
		if output != nil {
			t.Fatalf("expected get nil, but got %v", output)
		}
	})

	t.Run("reports failed cancel", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		timer := time.AfterFunc(200*time.Millisecond, cancel)
		defer timer.Stop()

		killErr := errors.New("kill failed")
		fakeKill := func(int) error { return killErr }

		start := time.Now()
		_, err := run(ctx, fakeKill, "sleep", "30")

		if !errors.Is(err, killErr) {
			t.Fatalf("expected kill error, got %v", err)
		}
		if elapsed := time.Since(start); elapsed > 5*time.Second {
			t.Fatalf("WaitDelay did not stop the process: %s", elapsed)
		}
	})
}

func Test_auditScorePriority(t *testing.T) {
	t.Run("should return 3 if Score is nil", func(t *testing.T) {
		a := Audit{
			Score: nil,
		}

		if p := a.ScorePriority(); p != 3 {
			t.Fatalf("expected 3 but got %v", p)
		}
	})

	t.Run("should return priority according to CWV thresholds", func(t *testing.T) {
		cases := map[float64]int{
			-0.9: 0,
			0:    0,
			0.49: 0,
			0.5:  1,
			0.89: 1,
			0.9:  2,
			1.0:  2,
			1.01: 0,
		}

		a := Audit{}

		for score, exptected := range cases {
			a.Score = &score

			if got := a.ScorePriority(); got != exptected {
				t.Fatalf("expected %v, but got %v", exptected, got)
			}
		}
	})
}

func Test_scoreToInt(t *testing.T) {
	t.Run("should return int according to expected one", func(t *testing.T) {
		cases := map[float64]int{
			-1.001: -100,
			-1:     -100,
			0:      0,
			0.94:   94,
			0.01:   1,
			1:      100,
			1.1:    110,
			1.001:  100,
		}

		for score, expected := range cases {
			if got := scoreToInt(score); got != expected {
				t.Fatalf("expected %v, but got %v", expected, got)
			}
		}
	})
}

func Test_categoryRank(t *testing.T) {
	// var CategoryOrder = map[CategoryID]int{
	// 	PerformanceCategoryID:     0,
	// 	AccessibilityCategoryID:   1,
	// 	BestPractisesCategoryID:   2,
	// 	SeoCategoryID:             3,
	// 	AgenticBrowsingCategoryID: 4,
	// }
	t.Run("should return result according to CategoryOrder", func(t *testing.T) {
		categories := []CategoryID{
			PerformanceCategoryID,
			AccessibilityCategoryID,
			BestPractisesCategoryID,
			SeoCategoryID,
			AgenticBrowsingCategoryID,
		}

		for _, c := range categories {
			if got := categoryRank(c); got != CategoryOrder[c] {
				t.Fatalf("expected %v, but got %v", CategoryOrder[c], got)
			}
		}
	})

	t.Run("should return MaxInt for unknown category", func(t *testing.T) {
		if got := categoryRank("test"); got != math.MaxInt {
			t.Fatalf("expected MaxInt but got %v", got)
		}
	})
}

func Test_sortCategories(t *testing.T) {
	const unknownID = "unknown"

	t.Run("should sort categories according to category rank", func(t *testing.T) {
		categories := []Category{
			Category{ID: PerformanceCategoryID},
			Category{ID: unknownID},
			Category{ID: PerformanceCategoryID},
			Category{ID: AgenticBrowsingCategoryID},
			Category{ID: unknownID},
			Category{ID: SeoCategoryID},
			Category{ID: AccessibilityCategoryID},
			Category{ID: BestPractisesCategoryID},
		}
		expectedOrder := []Category{
			Category{ID: PerformanceCategoryID},
			Category{ID: PerformanceCategoryID},
			Category{ID: AccessibilityCategoryID},
			Category{ID: BestPractisesCategoryID},
			Category{ID: SeoCategoryID},
			Category{ID: AgenticBrowsingCategoryID},
			Category{ID: unknownID},
			Category{ID: unknownID},
		}

		SortCategories(categories)

		for i, c := range categories {
			if c.ID != expectedOrder[i].ID {
				t.Fatalf("expected %v, but got %v", expectedOrder[i], c)
			}
		}
	})
}

func Test_parse(t *testing.T) {
	t.Run("should return nil", func(t *testing.T) {
		cases := []string{
			`{misformed`,
			`{test:"test"}`,
			``,
		}

		for _, data := range cases {
			got, err := Parse([]byte(data))

			if err == nil {
				t.Fatalf("exptected error, but got nil")
			}

			if got != nil {
				t.Fatalf("expected nil, but got %v", got)
			}
		}
	})

	t.Run("should return valid Report", func(t *testing.T) {
		got, err := Parse(reportJSON)

		if err != nil {
			t.Fatal(err)
		}

		if got == nil {
			t.Fatal("expected unmarshal report, but got nil")
		}
	})
}
