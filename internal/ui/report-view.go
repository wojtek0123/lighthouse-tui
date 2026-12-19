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
	"github.com/wojtek0123/lighthouse-tui/internal/report"
	"github.com/wojtek0123/lighthouse-tui/internal/store"
	"github.com/wojtek0123/lighthouse-tui/internal/ui/components"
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

	categories    []report.Category
	groupedAudits map[report.CategoryID][]report.Audit

	err              error
	report           *report.Report
	audits           []*report.Audit // audits showed in table
	metrics          []progressMetric
	overviewScores   []progressMetric
	auditDetailsPane *AuditDetailsPane
	// selectedDetails  *details.Details

	reportStore *store.ReportStore

	fullscreen bool
	showHeader bool
	header     *ReportHeader
	tabs       *components.Tab
	table      table.Model

	leftColumnWidth, rightColumnWidth int
	width                             int
	height                            int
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
		tabs:             components.NewTabs(),
		table:            t,
		focused:          false,
		report:           nil,
		header:           NewReportHeader(),
		showHeader:       true,
		reportStore:      reportStore,
		auditDetailsPane: NewAuditDetailsPane(),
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
		case "f":
			v.fullscreen = !v.fullscreen

			v.auditDetailsPane.SetFocus(v.fullscreen)

			if v.fullscreen {
				v.auditDetailsPane.SetWidth(v.width)
				v.table.Blur()
			} else {
				v.auditDetailsPane.SetWidth(v.rightColumnWidth)
				v.table.Focus()
			}

			return v, nil
		case "esc":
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
	case OpenReportMsg:
		categories := slices.Collect(maps.Values(msg.Report.Categories))

		v.setCategories(categories)
		v.groupedAudits = groupAuditsByCategory(categories, msg.Report.Audits)

		v.report = &msg.Report
		v.header.Init(msg.Report, categories)
		v.showHeader = true

		v.updateVisibleAudits()

		return v, nil
	}

	var cmds []tea.Cmd

	c := v.table.Cursor()
	v.table, cmd = v.table.Update(msg)

	cmds = append(cmds, cmd)

	if c != v.table.Cursor() {
		a, ok := v.SelectedAudit()

		if !ok {
			v.auditDetailsPane.SelectDetails(nil)
		} else {
			v.auditDetailsPane.SelectDetails(a.Details)
		}
	}

	v.auditDetailsPane, cmd = v.auditDetailsPane.Update(msg)
	cmds = append(cmds, cmd)

	return v, tea.Batch(cmds...)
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

	if v.fullscreen {
		return v.auditDetailsPane.View(v.width)
	}

	parts := []string{v.tabs.View()}

	if v.showHeader {
		metadata := v.header.View()
		parts = append([]string{metadata}, parts...)
	}
	if metrics := renderProgressMetrics(v.metrics, min(v.leftColumnWidth, 30)); metrics != "" {
		parts = append(parts, metrics)
	}
	if overviewScore := renderProgressMetrics(v.overviewScores, min(v.leftColumnWidth, 31)); overviewScore != "" {
		parts = append(parts, overviewScore)
	}
	parts = append(parts, v.table.View())

	audits := lipgloss.JoinVertical(lipgloss.Top, parts...)

	if v.width > 120 {
		return lipgloss.JoinHorizontal(lipgloss.Left, audits, v.auditDetailsPane.View(v.rightColumnWidth))
	}
	return audits
}

func (v *ReportView) updateTableHeight() {
	headerHeight := 0
	metricsHeight := lipgloss.Height(renderProgressMetrics(v.metrics, min(v.leftColumnWidth, 30)))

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

func (v *ReportView) updateVisibleAudits() {
	category := v.categories[v.tabs.Index()]
	audits := v.groupedAudits[category.ID]
	rows := make([]table.Row, 0, len(audits))
	tableAudits := make([]*report.Audit, 0, len(audits))
	cols := buildColumns(category.ID, v.leftColumnWidth)
	metrics := []progressMetric{}

	v.table.SetRows([]table.Row{})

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

func (v ReportView) buildRow(group string, a report.Audit) table.Row {
	indicator := scoreIndicator(a.Score)

	if v.IsActiveTab(report.PerformanceCategoryID) || v.IsActiveTab(report.AgenticBrowsingCategoryID) {
		return table.Row{indicator, a.DisplayValue, group, a.Title}
	}

	return table.Row{indicator, group, a.Title}
}

func (v ReportView) SelectedAudit() (*report.Audit, bool) {
	i := v.table.Cursor()

	if i < 0 || i >= len(v.audits) || v.audits[i] == nil {
		return nil, false
	}

	return v.audits[i], true
}

// IsActiveTab checks if provided category is active.
func (v ReportView) IsActiveTab(c report.CategoryID) bool {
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

	if w > 120 {
		leftColumn := w - (w / 3)
		rightColumn := w - leftColumn
		v.leftColumnWidth = leftColumn
		v.rightColumnWidth = rightColumn

		v.table.SetWidth(leftColumn)
		v.auditDetailsPane.SetSize(rightColumn, h)
	} else {
		v.auditDetailsPane.SetSize(w, h)
	}

	v.updateTableHeight()
}
