package ui

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"charm.land/bubbles/v2/progress"
	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/wojtek0123/lighthouse-tui/internal/report"
	"github.com/wojtek0123/lighthouse-tui/internal/store"
	"github.com/wojtek0123/lighthouse-tui/internal/ui/components"
)

const progressMaxWidth = 75

type progressMetric struct {
	label string
	score float64
}

// ClosedDetailsMsg is a Bubble Tea message dispatched when report has closed.
type ClosedDetailsMsg struct{}

// AuditSelectedMsg is a Bubble Tea message dispatched when report has been selected.
type AuditSelectedMsg struct {
	Audit *report.Audit
}

// ReportAuditsView represents the view model for displaying report results.
type ReportAuditsView struct {
	categories    []report.Category
	groupedAudits map[report.CategoryID][]report.Audit

	err            error
	report         *report.Report
	audits         []*report.Audit // audits showed in table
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

// NewReportAuditsView creates result view.
func NewReportAuditsView(reportStore *store.ReportStore) *ReportAuditsView {
	s := table.DefaultStyles()
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("240")).
		Background(lipgloss.Black).
		Bold(false)

	return &ReportAuditsView{
		tabs:        components.NewTabs(),
		table:       table.New(table.WithFocused(true), table.WithStyles(s)),
		report:      nil,
		header:      NewReportHeader(),
		showHeader:  true,
		reportStore: reportStore,
	}
}

// Update updates result view state.
func (v *ReportAuditsView) Update(msg tea.Msg) (*ReportAuditsView, tea.Cmd) {
	var cmd tea.Cmd

	//nolint:gocritic
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "c":
			v.showHeader = !v.showHeader
			v.updateTableHeight()
			return v, nil
		case enterKey:
			a, ok := v.SelectedAudit()
			if !ok || a == nil {
				return v, nil
			}

			return v, func() tea.Msg { return AuditSelectedMsg{Audit: a} }
		case escKey:
			return v, func() tea.Msg { return ClosedDetailsMsg{} }
		case "[":
			v.tabs.Previous()

			v.updateVisibleAudits()

			return v, nil
		case "]":
			v.tabs.Next()

			v.updateVisibleAudits()

			return v, nil
		}
	}

	v.table, cmd = v.table.Update(msg)

	return v, cmd
}

// SetReport sets report.
func (v *ReportAuditsView) SetReport(r report.Report) {
	categories := slices.Collect(maps.Values(r.Categories))

	v.setCategories(categories)
	v.groupedAudits = groupAuditsByCategory(categories, r.Audits)

	v.report = &r
	v.header.Init(r, categories)
	v.showHeader = true

	v.updateVisibleAudits()
}

func (v *ReportAuditsView) setCategories(categories []report.Category) {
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
func (v ReportAuditsView) View() string {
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

	audits := lipgloss.JoinVertical(lipgloss.Top, parts...)

	return audits
}

func (v *ReportAuditsView) updateTableHeight() {
	headerHeight := 0
	metricsHeight := lipgloss.Height(renderProgressMetrics(v.metrics, min(v.width, 30)))

	if v.showHeader {
		headerHeight = lipgloss.Height(v.header.View())
	}

	v.table.SetHeight(max(v.height-lipgloss.Height(v.tabs.View())-headerHeight-metricsHeight, 1))
}

func groupAuditsByCategory(categories []report.Category, audits map[string]report.Audit) map[report.CategoryID][]report.Audit {
	groupedAudits := map[report.CategoryID][]report.Audit{}

	for _, c := range categories {
		for _, ref := range c.AuditRefs {
			if ref.Group == "hidden" || ref.Group == "" {
				continue
			}

			audit, ok := audits[ref.ID]

			if !ok {
				continue
			}

			groupedAudits[c.ID] = append(groupedAudits[c.ID], audit)
		}

		slices.SortFunc(groupedAudits[c.ID], func(a, b report.Audit) int {
			if a.Score == nil || b.Score == nil {
				return 0
			}

			return cmp.Compare(*a.Score, *b.Score)
		})
	}

	return groupedAudits
}

func (v *ReportAuditsView) updateVisibleAudits() {
	category := v.categories[v.tabs.Index()]
	audits := v.groupedAudits[category.ID]
	rows := make([]table.Row, 0, len(audits))
	tableAudits := make([]*report.Audit, 0, len(audits))
	cols := buildColumns(category.ID, v.width)
	metrics := []progressMetric{}

	v.table.SetRows(nil)

	for _, a := range audits {
		idx := slices.IndexFunc(category.AuditRefs, func(ref report.AuditRefs) bool {
			return a.ID == ref.ID
		})
		group := category.AuditRefs[idx].Group

		if group == "metrics" {
			metrics = append(metrics, progressMetric{label: a.Title, score: *a.Score})
		} else {
			tableAudits = append(tableAudits, &a)
			rows = append(rows, v.buildRow(group, a))
		}
	}

	v.metrics = metrics
	v.audits = tableAudits
	v.table.SetColumns(cols)
	v.table.SetRows(rows)
	v.table.SetCursor(0)
}

func (v ReportAuditsView) buildRow(group string, a report.Audit) table.Row {
	indicator := scoreIndicator(a.Score)

	if v.IsActiveTab(report.PerformanceCategoryID) || v.IsActiveTab(report.AgenticBrowsingCategoryID) {
		return table.Row{indicator, a.DisplayValue, group, a.Title}
	}

	return table.Row{indicator, group, a.Title}
}

// SelectedAudit return selected audit.
func (v ReportAuditsView) SelectedAudit() (*report.Audit, bool) {
	i := v.table.Cursor()

	if i < 0 || i >= len(v.audits) || v.audits[i] == nil {
		return nil, false
	}

	return v.audits[i], true
}

// IsActiveTab checks if provided category is active.
func (v ReportAuditsView) IsActiveTab(c report.CategoryID) bool {
	return v.tabs.Active() == report.CategoryOrder[c]
}

func buildColumns(activeTab report.CategoryID, width int) []table.Column {
	if activeTab == report.PerformanceCategoryID || activeTab == report.AgenticBrowsingCategoryID {
		return []table.Column{
			{Title: "", Width: 1},
			{Title: "Savings", Width: 26},
			{Title: "Category", Width: 30},
			{Title: "Name", Width: width - 67},
		}
	}

	return []table.Column{
		{Title: "", Width: 1},
		{Title: "Category", Width: 30},
		{Title: "Name", Width: width - 39},
	}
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
	if width < 7 || height < 3 {
		return ""
	}

	borderColor := inactiveBorderColor
	titleColor := inactiveTitleColor
	if focus {
		borderColor = activeBorderColor
		titleColor = lipgloss.Color("170")
	}

	const leftDashCount = 3
	const corners = 2
	const titlePadding = 2

	border := lipgloss.RoundedBorder()
	borderStyle := lipgloss.NewStyle().Foreground(borderColor)

	maxTitle := width - leftDashCount - corners - titlePadding
	title := lipgloss.NewStyle().
		Padding(0, 1).
		Foreground(titleColor).
		Render(ansi.Truncate(header, maxTitle, "…"))

	rightDashCount := max(width-lipgloss.Width(title)-leftDashCount-corners, 0)

	topBorder := borderStyle.Render(border.TopLeft+strings.Repeat(border.Top, leftDashCount)) +
		title +
		borderStyle.Render(strings.Repeat(border.Top, rightDashCount)+border.TopRight)

	innerWidth := width - 2
	innerHeight := height - 2

	clipped := ""
	if innerHeight > 0 {
		clipped = lipgloss.NewStyle().
			MaxWidth(innerWidth).
			MaxHeight(innerHeight).
			Render(content)
	}

	body := lipgloss.NewStyle().
		Border(border).
		BorderTop(false).
		BorderForeground(borderColor).
		Width(width).
		Height(height - 1). // the top line is drawn separately
		Render(clipped)

	return lipgloss.JoinVertical(lipgloss.Left, topBorder, body)
}

// SetSize sets width and height.
func (v *ReportAuditsView) SetSize(w, h int) {
	v.width = w
	v.height = h

	v.table.SetWidth(w)
	v.updateTableHeight()
}
