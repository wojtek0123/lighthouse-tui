package ui

import (
	"slices"

	"charm.land/lipgloss/v2"
	"github.com/wojtek0123/lighthouse-tui/internal/report"
	"github.com/wojtek0123/lighthouse-tui/internal/ui/styles"
)

var metricValueStyle = lipgloss.NewStyle()

// ReportHeader represents metadata and summary of a report.
type ReportHeader struct {
	labels []string
	values []string

	width         int
	maxLabelWidth int
}

// NewReportHeader creates new class of ReportHeader.
func NewReportHeader() *ReportHeader {
	return &ReportHeader{
		labels: []string{},
		values: []string{},
	}
}

// Init initializes report header class.
func (r *ReportHeader) Init(report report.Report, categories []report.Category) {
	labels := []string{
		"URL", "Fetch time",
	}
	values := []string{
		report.FinalURL, report.FetchTime,
	}

	r.labels = labels
	r.values = values
	r.maxLabelWidth = maxLabelWidth(labels)
}

func maxLabelWidth(labels []string) int {
	if len(labels) == 0 {
		return 0
	}

	widths := []int{}

	for _, l := range labels {
		widths = append(widths, lipgloss.Width(l))
	}

	return slices.Max(widths)
}

// View return ReportHeader view.
func (r *ReportHeader) View() string {
	rows := make([]string, 0, len(r.labels))

	for i, l := range r.labels {
		rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Left, styles.LabelStyles.Width(r.maxLabelWidth).Render(l), r.values[i]))
	}

	return styles.BottomBorder.Width(r.width).Render(lipgloss.JoinVertical(lipgloss.Top, rows...))
}

// SetWidth sets width.
func (r *ReportHeader) SetWidth(w int) {
	r.width = w
}
