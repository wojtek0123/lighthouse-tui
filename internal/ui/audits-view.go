package ui

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/wojtek0123/lighthouse-tui/internal/report"
	"github.com/wojtek0123/lighthouse-tui/internal/store"
	"github.com/wojtek0123/lighthouse-tui/internal/ui/components"
)

const baseMetricsCount = 5

type metric struct {
	label string
	value string
	score float64
}

// ChangedAuditMsg is a Bubble Tea message dispatched when audit has been changed.
type ChangedAuditMsg struct {
	Audit report.Audit
}

// ClosedDetailsMsg is a Bubble Tea message dispatched when report has closed.
type ClosedDetailsMsg struct{}

// AuditSelectedMsg is a Bubble Tea message dispatched when report has been selected.
type AuditSelectedMsg struct {
	Audit report.Audit
}

// AuditsView represents the view model for displaying report results.
type AuditsView struct {
	categories    []report.Category
	groupedAudits map[report.CategoryID][]report.Audit

	err            error
	report         *report.Report
	audits         []report.Audit // audits showed in table
	metrics        []metric
	overviewScores []metric

	reportStore *store.ReportStore

	showHeader bool
	header     *ReportHeader
	tabs       *components.Tab
	table      table.Model

	width  int
	height int
}

// NewAuditsView creates result view.
func NewAuditsView(reportStore *store.ReportStore) *AuditsView {
	s := table.DefaultStyles()
	s.Selected = s.Selected.
		Foreground(lipgloss.BrightWhite).
		Background(lipgloss.Black).
		Bold(false)

	return &AuditsView{
		tabs:        components.NewTabs(),
		table:       table.New(table.WithFocused(true), table.WithHeight(10), table.WithWidth(20), table.WithStyles(s)),
		report:      nil,
		header:      NewReportHeader(),
		showHeader:  true,
		reportStore: reportStore,
	}
}

// Update updates result view state.
func (v *AuditsView) Update(msg tea.Msg) (*AuditsView, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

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
			if !ok {
				return v, nil
			}

			return v, func() tea.Msg { return AuditSelectedMsg{Audit: a} }
		case escKey:
			return v, func() tea.Msg { return ClosedDetailsMsg{} }
		case "[":
			v.tabs.Previous()
			v.updateVisibleAudits()
			v.updateTableHeight()

			return v, v.changeAudit()
		case "]":
			v.tabs.Next()
			v.updateVisibleAudits()
			v.updateTableHeight()

			return v, v.changeAudit()
		}
	}

	cursor := v.table.Cursor()
	v.table, cmd = v.table.Update(msg)
	cmds = append(cmds, cmd)

	if cursor != v.table.Cursor() && len(v.audits) > 0 {
		cmds = append(cmds, v.changeAudit())
	}

	return v, tea.Batch(cmds...)
}

// SetReport sets report.
func (v *AuditsView) SetReport(r report.Report) {
	categories := slices.Collect(maps.Values(r.Categories))

	v.setCategories(categories)
	v.groupedAudits = groupAuditsByCategory(categories, r.Audits)

	v.report = &r
	v.header.Init(r, categories)
	v.showHeader = true

	v.updateVisibleAudits()
	v.updateTableHeight()
}

func (v *AuditsView) setCategories(categories []report.Category) {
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
func (v AuditsView) View() string {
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
	if metrics := v.renderProgressMetrics(v.metrics, min(v.width, 30)); metrics != "" {
		parts = append(parts, metrics)
	}
	if overviewScore := v.renderProgressMetrics(v.overviewScores, min(v.width, 31)); overviewScore != "" {
		parts = append(parts, overviewScore)
	}
	parts = append(parts, v.table.View())

	audits := lipgloss.JoinVertical(lipgloss.Top, parts...)

	return audits
}

func (v *AuditsView) updateTableHeight() {
	headerH := 0
	metricsH := 0
	tabsH := lipgloss.Height(v.tabs.View())

	if len(v.metrics) > 0 {
		metricsH = lipgloss.Height(v.renderProgressMetrics(v.metrics, min(v.width, 30)))
	}

	if v.showHeader {
		headerH = lipgloss.Height(v.header.View())
	}

	v.table.SetHeight(max(v.height-tabsH-headerH-metricsH, 1))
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

func (v *AuditsView) updateVisibleAudits() {
	category := v.categories[v.tabs.Index()]
	audits := v.groupedAudits[category.ID]
	rows := make([]table.Row, 0, len(audits))

	defaultMetricsCount := 0
	if category.ID == report.PerformanceCategoryID {
		defaultMetricsCount = baseMetricsCount
	}
	metrics := make([]metric, 0, defaultMetricsCount)

	v.metrics = metrics
	v.table.SetRows(nil)

	for _, a := range audits {
		idx := slices.IndexFunc(category.AuditRefs, func(ref report.AuditRefs) bool {
			return a.ID == ref.ID
		})
		group := category.AuditRefs[idx].Group

		if group == "metrics" && a.DisplayValue != nil && a.Score != nil {
			metrics = append(metrics, metric{label: a.Title, score: *a.Score, value: *a.DisplayValue})
		}

		rows = append(rows, v.buildRow(group, a))
	}

	v.audits = audits
	v.metrics = metrics
	v.table.SetColumns(buildColumns(category.ID, v.width))
	v.table.SetRows(rows)
	v.table.SetCursor(0)
}

func (v AuditsView) buildRow(group string, a report.Audit) table.Row {
	indicator := scoreIndicator(a.Score)

	if v.IsActiveTab(report.PerformanceCategoryID) || v.IsActiveTab(report.AgenticBrowsingCategoryID) {
		if a.DisplayValue == nil {
			return table.Row{indicator, "", group, a.Title}
		}

		return table.Row{indicator, *a.DisplayValue, group, a.Title}
	}

	return table.Row{indicator, group, a.Title}
}

// SelectedAudit return selected audit.
func (v AuditsView) SelectedAudit() (report.Audit, bool) {
	i := v.table.Cursor()

	if i < 0 || i >= len(v.audits) {
		return report.Audit{}, false
	}

	a := v.audits[i]

	return a, true
}

// IsActiveTab checks if provided category is active.
func (v AuditsView) IsActiveTab(c report.CategoryID) bool {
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

func (v AuditsView) renderProgressMetrics(metrics []metric, w int) string {
	if len(metrics) == 0 {
		return ""
	}
	views := make([]string, 0, len(metrics))
	maxLabelW := 0

	for _, m := range metrics {
		if len(m.label) > maxLabelW {
			maxLabelW = len(m.label)
		}
	}

	for _, metric := range metrics {
		color := lipgloss.Red

		if metric.score >= report.NeedImprovementThreshold {
			color = lipgloss.Green
		} else if metric.score >= report.PoorThreshold {
			color = lipgloss.Yellow
		}

		views = append(views, lipgloss.JoinHorizontal(lipgloss.Left, labelStyle.Width(maxLabelW).Render(metric.label), "  ", metricValueStyle.Foreground(color).Render(metric.value)))
	}

	return lipgloss.NewStyle().Width(v.width).Border(lipgloss.NormalBorder(), false, false, true, false).Render(lipgloss.JoinVertical(lipgloss.Left, views...))
}

func (v AuditsView) changeAudit() tea.Cmd {
	if len(v.audits) == 0 {
		return nil
	}

	a, ok := v.SelectedAudit()

	if !ok {
		return ThrowError(fmt.Errorf("change audit: %T cannot be a audit", a))
	}

	return func() tea.Msg {
		return ChangedAuditMsg{
			Audit: a,
		}
	}
}

// SetSize sets width and height.
func (v *AuditsView) SetSize(w, h int) {
	v.width = w
	v.height = h

	v.table.SetWidth(w)
	v.updateTableHeight()
}
