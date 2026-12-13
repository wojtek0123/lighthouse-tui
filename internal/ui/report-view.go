package ui

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/progress"
	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/wojtek0123/lighthouse-tui/internal/report"
	"github.com/wojtek0123/lighthouse-tui/internal/store"
	"github.com/wojtek0123/lighthouse-tui/internal/ui/components"
)

var (
	missingIndicatorStyle = lipgloss.NewStyle().Foreground(lipgloss.BrightBlack)
	goodIndicatorStyle    = lipgloss.NewStyle().Foreground(lipgloss.Green)
	averageIndicatorStyle = lipgloss.NewStyle().Foreground(lipgloss.Yellow)
	poorIndicatorStyle    = lipgloss.NewStyle().Foreground(lipgloss.Red)
)

const progressMaxWidth = 75

type progressMetric struct {
	label string
	score float64
}

// ClosedDetailsMsg is a Bubble Tea message dispatched when report is closed.
type ClosedDetailsMsg struct{}

// ReportView represents the view model for displaying report results.
type ReportView struct {
	focused bool

	categories []report.Category

	err            error
	report         *report.Report
	metrics        []progressMetric
	overviewScores []progressMetric

	reportStore *store.ReportStore

	showHeader bool
	header     *ReportHeader
	tabs       *components.Tab
	table      table.Model

	width  int
	height int
}

// NewReportView creates result view.
func NewReportView(reportStore *store.ReportStore) *ReportView {
	t := table.New(
		table.WithFocused(true),
	)
	s := table.DefaultStyles()
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("240")).
		Background(lipgloss.Black).
		Bold(false)
	t.SetStyles(s)

	return &ReportView{
		tabs:        components.NewTabs(),
		table:       t,
		focused:     false,
		report:      nil,
		header:      NewReportHeader(),
		showHeader:  true,
		reportStore: reportStore,
	}
}

// Update updates result view state.
func (v ReportView) Update(msg tea.Msg) (ReportView, tea.Cmd) {
	if !v.focused {
		return v, nil
	}

	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "c":
			v.showHeader = !v.showHeader
			v.updateTableHeight()
			return v, nil
		case "esc":
			return v, func() tea.Msg { return ClosedDetailsMsg{} }
		case "[":
			v.tabs.Previous()

			return v, v.buildAudits()
		case "]":
			v.tabs.Next()

			return v, v.buildAudits()
		}
	case OpenReportMsg:
		categories := slices.Collect(maps.Values(msg.Report.Categories))

		v.setCategories(categories)
		v.report = &msg.Report
		v.header.Init(msg.Report, categories)
		v.showHeader = true

		return v, v.buildAudits()
	}

	v.table, cmd = v.table.Update(msg)

	return v, cmd
}

func (v *ReportView) setCategories(categories []report.Category) {
	tabs := make([]string, 0, len(categories))
	report.SortCategories(categories)

	for _, c := range categories {
		tabs = append(tabs, c.Title)
	}

	if len(tabs) == 0 {
		return
	}

	v.tabs.SetTabs(tabs)
	v.tabs.SetActive(0)
	v.categories = categories
}

// View returns ui of ReportView as string.
func (v ReportView) View() string {
	if v.err != nil {
		return lipgloss.Place(
			v.width, v.height,
			lipgloss.Center, lipgloss.Center,
			lipgloss.NewStyle().Foreground(lipgloss.Red).
				Render(v.err.Error()),
		)
	}

	if v.report == nil {
		return lipgloss.Place(
			v.width, v.height,
			lipgloss.Center, lipgloss.Center,
			lipgloss.NewStyle().Foreground(lipgloss.BrightBlack).
				Render(lipgloss.JoinVertical(lipgloss.Center, "No results", "", "Press 'n' to enter url and measure metrics")),
		)
	}

	parts := []string{v.tabs.View()}

	if v.showHeader {
		metadata := v.header.View()
		parts = append([]string{metadata}, parts...)
	}
	if metrics := renderProgressMetrics(v.metrics, min(v.width, 30)); metrics != "" {
		parts = append(parts, metrics)
	}
	if overviewScore := renderProgressMetrics(v.overviewScores, min(v.width, 31)); overviewScore != "" {
		parts = append(parts, overviewScore)
	}
	parts = append(parts, v.table.View())

	return lipgloss.JoinVertical(lipgloss.Top, parts...)
}

func (v *ReportView) updateTableHeight() {
	headerHeight := 0
	metricsHeight := lipgloss.Height(renderProgressMetrics(v.metrics, min(v.width, 30)))

	if v.showHeader {
		headerHeight = lipgloss.Height(v.header.View())
	}

	v.table.SetHeight(max(v.height-lipgloss.Height(v.tabs.View())-headerHeight-metricsHeight, 1))
}

func (v *ReportView) buildAudits() tea.Cmd {
	v.table.SetRows([]table.Row{})
	v.metrics = make([]progressMetric, 0)
	v.overviewScores = make([]progressMetric, 0)

	if v.report == nil {
		return nil
	}

	category := v.categories[v.tabs.Index()]
	rows := []table.Row{}

	for _, ref := range category.AuditRefs {
		if ref.Group == "metrics" {
			metric, ok := v.report.Audits[ref.ID]

			if !ok {
				return ThrowError(fmt.Errorf("expected Audit %T", metric))
			}

			v.metrics = append(v.metrics, progressMetric{label: metric.Title, score: *metric.Score})
		} else if ref.Group != "hidden" && ref.Group != "" {
			audit, ok := v.report.Audits[ref.ID]

			if !ok {
				return ThrowError(fmt.Errorf("expected Audit but got %T", audit))
			}

			indicator := scoreIndicator(audit.Score)
			priority := strconv.Itoa(audit.ScorePriority())

			row := table.Row{
				priority,
				indicator,
				ref.Group,
				audit.Title,
			}

			if v.IsActiveTab(report.PerformanceCategoryID) || v.IsActiveTab(report.AgenticBrowsingCategoryID) {
				row = table.Row{priority, indicator, audit.DisplayValue, ref.Group, audit.Title}
			}

			rows = append(rows, row)
		}
	}

	slices.SortFunc(rows, func(i, j table.Row) int {
		return cmp.Compare(i[0], j[0])
	})

	for i := range rows {
		if len(rows[i]) > 0 {
			rows[i] = rows[i][1:]
		}
	}

	v.table.SetColumns(buildColumns(v.tabs.Active(), v.width))
	v.table.SetRows(rows)
	v.table.SetCursor(0)

	return nil
}

// IsActiveTab checks if provided category is active.
func (v ReportView) IsActiveTab(c report.CategoryID) bool {
	return v.tabs.Active() == report.CategoryOrder[c]
}

func buildColumns(activeTab, width int) []table.Column {
	columns := []table.Column{
		{Title: "", Width: 1},
		{Title: "Category", Width: 30},
		{Title: "Name", Width: width - 39},
	}

	if activeTab == report.CategoryOrder[report.PerformanceCategoryID] || activeTab == report.CategoryOrder[report.AgenticBrowsingCategoryID] {
		columns = slices.Insert(columns, 1, table.Column{Title: "Savings", Width: 26})
		columns[3].Width = width - 67
	}

	return columns
}

func fg(code, s string) string {
	return "\x1b[" + code + "m" + s + "\x1b[39m"
}

func scoreIndicator(s *float64) string {
	if s == nil {
		return fg("90", "○") // bright black
	}

	switch {
	case *s >= report.NeedImprovementThreshold:
		return fg("32", "●") // green
	case *s >= report.PoorThreshold:
		return fg("33", "■") // yellow
	default:
		return fg("31", "▲") // red
	}
}

func renderProgressMetrics(metrics []progressMetric, w int) string {
	if len(metrics) == 0 {
		return ""
	}

	views := []string{}

	for _, metric := range metrics {
		color := lipgloss.Red

		if metric.score >= report.NeedImprovementThreshold {
			color = lipgloss.Green
		} else if metric.score >= report.PoorThreshold {
			color = lipgloss.Yellow
		}

		p := progress.New(progress.WithColors(color))
		p.SetWidth(min(w, progressMaxWidth))

		freeSpace := 60 - lipgloss.Width(metric.label) - lipgloss.Width(p.ViewAs(metric.score))

		separator := strings.Repeat(" ", freeSpace)

		views = append(views, lipgloss.JoinHorizontal(lipgloss.Left, metric.label, separator, p.ViewAs(metric.score)))
	}

	return lipgloss.JoinVertical(lipgloss.Top, views...)
}

// RenderPane renders pane with borders. Border color change based on focus state.
func RenderPane(header, content string, width, height int, focus bool) string {
	borderColor := inactiveBorderColor
	titleColor := inactiveTitleColor

	if focus {
		borderColor = activeBorderColor
		titleColor = lipgloss.Color("170")
	}

	borderStyle := lipgloss.NewStyle().Foreground(borderColor)
	border := lipgloss.RoundedBorder()
	renderedTitle := lipgloss.NewStyle().Padding(0, 1).Foreground(titleColor).Render(header)

	leftDashCount := 3
	corners := 2

	spareSpace := width - lipgloss.Width(renderedTitle) - leftDashCount - corners

	topLeftBorder := borderStyle.Render(border.TopLeft)
	leftDash := strings.Repeat(borderStyle.Render(border.Top), leftDashCount)
	rightDash := strings.Repeat(borderStyle.Render(border.Top), max(spareSpace, 5))
	topRightBorder := borderStyle.Render(border.TopRight)

	topBorder := topLeftBorder + leftDash + renderedTitle + rightDash + topRightBorder

	body := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Width(width).Height(height).BorderTop(false).BorderForeground(borderColor).Render(content)

	return lipgloss.NewStyle().Width(width).Height(height).Render(lipgloss.JoinVertical(lipgloss.Left, topBorder, body))
}

// SetFocus sets if report view is focus or not.
func (v *ReportView) SetFocus(f bool) {
	v.focused = f
}

// SetSize sets width and height.
func (v *ReportView) SetSize(w, h int) {
	v.width = w
	v.height = h
	v.updateTableHeight()
	v.table.SetWidth(w)
}
