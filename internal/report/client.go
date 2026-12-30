// Package report provides based operations to generate lighthouse report, save report and get reports.
package report

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"slices"
	"syscall"
	"time"

	"github.com/wojtek0123/lighthouse-tui/internal/report/details"
)

// CategoryID represents core web vitals category ID in lighthouse report.
type CategoryID string

const (
	// PerformanceCategoryID represents performance category in lighthouse report.
	PerformanceCategoryID CategoryID = "performance"

	// AccessibilityCategoryID represents accessibility category in lighthouse report.
	AccessibilityCategoryID CategoryID = "accessibility"

	// BestPractisesCategoryID represents best practises category in lighthouse report.
	BestPractisesCategoryID CategoryID = "best-practices"

	// SeoCategoryID represents seo category in lighthouse report.
	SeoCategoryID CategoryID = "seo"

	// AgenticBrowsingCategoryID represents agentic browsing category in lighthouse report.
	AgenticBrowsingCategoryID CategoryID = "agentic-browsing"
)

// Result represents report of lighthouse package and report name.
type Result struct {
	Report     *Report
	ReportName string
}

// ScoreDisplayMode specifies how a score or metric result is rendered in the UI.
type ScoreDisplayMode string

const (
	// MetricSavings displays the score formatted as calculated metric savings.
	//
	// Audit result score is determined by the metric savings and product score:
	//   - 1   - audit passed based on product score
	//   - 0.5 - audit failed and had no metric savings
	//   - 0   - audit failed and had metric savings
	//
	MetricSavings ScoreDisplayMode = "metricSavings"

	// NonApplicable indicates that the score does not apply to the current context.
	// The audit turned out to not apply to the page. Score is null and should be ignored.
	NonApplicable ScoreDisplayMode = "notApplicable"

	// Informative presents the score as contextual information rather than a numerical grade.
	// The audit is an FYI only, and can't be interpreted as pass/fail. Score is null and should be ignored.
	Informative ScoreDisplayMode = "informative"

	// Numeric displays the score as a quantitative numerical value.
	// Scores of 0-1 (map to displayed scores of 0-100).
	Numeric ScoreDisplayMode = "numeric"

	// Binary displays the score as a simple pass/fail or true/false outcome.
	// Pass/fail audit (0 and 1 are only possible scores).
	Binary ScoreDisplayMode = "binary"

	// Manual indicates that the score requires manual evaluation or visual entry.
	// The audit exists only to tell you to review something yourself. Score is null and should be ignored.
	Manual ScoreDisplayMode = "manual"

	// Error indicates that an error occurred while calculating or displaying the score.
	// There was an error while running the audit (check `errorMessage` for details). Score is null and should be ignored.
	Error ScoreDisplayMode = "error"
)

// Report represents lighthouse reports in json format.
type Report struct {
	FinalURL          string           `json:"finalUrl"`
	FetchTime         string           `json:"fetchTime"`
	LighthouseVersion string           `json:"lighthouseVersion"`
	Audits            map[string]Audit `json:"audits"`
	Categories        map[CategoryID]Category
}

// Audit represents lighthouse audit details.
// Audit result returned in Lighthouse report. All audits offer a description and score of 0-1.
type Audit struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Score       *float64 `json:"score"`
	// ScoreDisplayMode is a string identifying how the score should be interpreted:
	//   - 'binary': pass/fail audit (0 and 1 are only possible scores).
	//   - 'numeric': scores of 0-1 (map to displayed scores of 0-100).
	// 	 - 'informative': the audit is an FYI only, and can't be interpreted as pass/fail. Score is null and should be ignored.
	//   - 'notApplicable': the audit turned out to not apply to the page. Score is null and should be ignored.
	//   - 'manual': The audit exists only to tell you to review something yourself. Score is null and should be ignored.
	//   - 'error': There was an error while running the audit (check `errorMessage` for details). Score is null and should be ignored.
	ScoreDisplayMode ScoreDisplayMode    `json:"scoreDisplayMode"`
	Details          details.Details     `json:"details,omitempty"`
	NumericValue     *float64            `json:"numericValue"`
	DisplayValue     *string             `json:"displayValue"`
	Unit             *string             `json:"numericUnit"`
	MetricSavings    *map[string]float64 `json:"metricSavings"`
	// Explanation explains why the audit failed on the test page.
	Explanation *string `json:"explanation"`
	// ScoreOptions includs p10 and median for calculating an audit's log-normal score.
	ScoringOptions *struct {
		P10    float64 `json:"p10"`
		Median float64 `json:"median"`
	} `json:"scoringOptions"`
	// GuidanceLevel is a number indicating how much guidance Lighthouse provides to solve the problem in this audit on a 1-3 scale. Higher means more guidance.
	GuidanceLevel *int `json:"guidanceLevel"`
}

// UnmarshalJSON decodes an Audit from JSON.
//
// The "details" property is a union whose concrete type depends on its "type"
// field, so it is captured as raw JSON and decoded with details.UnmarshalDetails.
// A missing or null "details" leaves Details nil. The local plain type drops
// Audit's methods so the embedded decode does not call UnmarshalJSON
// recursively.
func (a *Audit) UnmarshalJSON(b []byte) error {
	type plain Audit

	aux := struct {
		*plain
		Details json.RawMessage `json:"details"`
	}{plain: (*plain)(a)}

	if err := json.Unmarshal(b, &aux); err != nil {
		return fmt.Errorf("unmarshal audit: %w", err)
	}

	a.Details = nil
	if len(aux.Details) > 0 && !bytes.Equal(aux.Details, []byte("null")) {
		d, err := details.UnmarshalDetails(aux.Details)
		if err != nil {
			return fmt.Errorf("audit %q: %w", a.ID, err)
		}
		a.Details = d
	}
	return nil
}

// Category represents specific category structure.
type Category struct {
	Title     string     `json:"title"`
	ID        CategoryID `json:"id"`
	Score     float64    `json:"score"`
	AuditRefs []AuditRefs
}

// AuditRefs represents available audits for category.
type AuditRefs struct {
	ID      string  `json:"id"`
	Weight  float64 `json:"weight"`
	Group   string  `json:"group"`
	Acronym string  `json:"acronym"`
}

// AuditGroup represents the category of audit logging or diagnostics grouping.
type AuditGroup string

const (
	// MetricsGroup identifies audit events related to performance and operational metrics.
	MetricsGroup AuditGroup = "metrics"

	// InsightGroup identifies audit events related to high-level system insights and analytics.
	InsightGroup AuditGroup = "insight"

	// DiagnosticsGroup identifies audit events used for technical troubleshooting and diagnostics.
	DiagnosticsGroup AuditGroup = "diagnostics"

	// HiddenGroup identifies audit events that are internal or hidden from standard user views.
	HiddenGroup AuditGroup = "hidden"
)

const (
	// PoorThreshold is the upper bound (exclusive) for poor Lighthouse scores (0.0 to less than 0.5).
	PoorThreshold = 0.5

	// NeedImprovementThreshold is the upper bound (exclusive) for needs-improvement scores (0.5 to less than 0.9).
	NeedImprovementThreshold = 0.9

	// GoodThreshold is the upper bound (inclusive) for good Lighthouse scores (0.9 to 1.0).
	GoodThreshold = 1
)

// ScorePriority returns a rank integer where lower numbers appear higher in the list:
// 0 = Poor (< 0.5)
// 1 = Needs Improvement (0.5 - 0.89)
// 2 = Good (0.9 - 1.0)
// 3 = Informative/N/A (nil).
func (a Audit) ScorePriority() int {
	if a.Score == nil {
		return 3
	}

	switch {
	case *a.Score < 0 || *a.Score > GoodThreshold:
		return 0
	case *a.Score >= NeedImprovementThreshold:
		return 2
	case *a.Score >= PoorThreshold:
		return 1
	default:
		return 0
	}
}

// CategoryOrder maps each audit category to its zero-based display or sort priority.
var CategoryOrder = map[CategoryID]int{
	PerformanceCategoryID:     0,
	AccessibilityCategoryID:   1,
	BestPractisesCategoryID:   2,
	SeoCategoryID:             3,
	AgenticBrowsingCategoryID: 4,
}

// RunLighthouse starts lighthouse command in headless mode to get report for specific website. Running more than one can have influence on report scores.
func RunLighthouse(ctx context.Context, target string) ([]byte, error) {
	// #nosec G204
	cmd := exec.CommandContext(ctx, "lighthouse", target,
		"--quiet",
		"--output=json",
		"--chrome-flags=--headless=new",
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	cmd.Cancel = func() error {
		err := syscall.Kill(-cmd.Process.Pid, syscall.SIGINT)
		if err == nil {
			return nil
		}
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return fmt.Errorf("lighthouse cancel: %w", err)
	}
	cmd.WaitDelay = 5 * time.Second

	output, err := cmd.Output()

	// Kill anything left in the group after cancellation
	if ctx.Err() != nil && cmd.Process != nil {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}

	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			err = fmt.Errorf("%w: %s", err, bytes.TrimSpace(exitErr.Stderr))
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			err = errors.Join(ctxErr, err)
		}
		return nil, fmt.Errorf("lighthouse report for %s: %w", target, err)
	}

	return output, nil
}

// Parse parses lighthouse output to report struct.
func Parse(data []byte) (*Report, error) {
	var report Report
	if err := json.NewDecoder(bytes.NewReader(data)).Decode(&report); err != nil {
		return nil, fmt.Errorf("failed to unmarshal report: %w", err)
	}

	return &report, nil
}

// categoryRank returns the sort position for id, placing unknown categories after known ones.
func categoryRank(id CategoryID) int {
	if rank, ok := CategoryOrder[id]; ok {
		return rank
	}
	return math.MaxInt
}

// SortCategories sorts categories in place according to CategoryOrder,
// placing unknown categories at the end and breaking ties by ID.
func SortCategories(categories []Category) {
	slices.SortFunc(categories, func(a, b Category) int {
		if c := cmp.Compare(categoryRank(a.ID), categoryRank(b.ID)); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})
}

// Metric return score of provided category.
func (r *Report) Metric(c CategoryID) int {
	return scoreToInt(r.Categories[c].Score)
}

func scoreToInt(score float64) int {
	return int(math.Round(score * 100))
}
