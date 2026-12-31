package ui

import (
	"cmp"
	"fmt"
	"image/color"
	"maps"
	"slices"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/wojtek0123/lighthouse-tui/internal/report"
	"github.com/wojtek0123/lighthouse-tui/internal/store"
	"github.com/wojtek0123/lighthouse-tui/internal/ui/components"
	"github.com/wojtek0123/lighthouse-tui/internal/ui/styles"
)

const baseMetricsCount = 5

type auditsViewKeyMap struct {
	Up          key.Binding
	Down        key.Binding
	Choose      key.Binding
	Toggle      key.Binding
	PreviousTab key.Binding
	NextTab     key.Binding
	Back        key.Binding
}

func (k auditsViewKeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Up, k.Down, k.Choose, k.Toggle, k.PreviousTab, k.NextTab, k.Back}
}

func (k auditsViewKeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Up, k.Down, k.Choose, k.Toggle, k.PreviousTab, k.NextTab, k.Back},
	}
}

var auditsViewKeys = auditsViewKeyMap{
	Up: key.NewBinding(
		key.WithKeys("up", "k"),
		key.WithHelp("↑/k", "move up"),
	),
	Down: key.NewBinding(
		key.WithKeys("down", "j"),
		key.WithHelp("↓/j", "move down"),
	),
	Choose: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "choose"),
	),
	Toggle: key.NewBinding(
		key.WithKeys("h"),
		key.WithHelp("h", "toggle header"),
	),
	PreviousTab: key.NewBinding(
		key.WithKeys("["),
		key.WithHelp("[", "previous tab"),
	),
	NextTab: key.NewBinding(
		key.WithKeys("]"),
		key.WithHelp("]", "next tab"),
	),
	Back: key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("esc", "back"),
	),
}

type metric struct {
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

	err     error
	report  *report.Report
	audits  []report.Audit // audits showed in table
	metrics map[string]metric

	reportStore *store.ReportStore

	showHeader bool
	header     *ReportHeader
	tabs       *components.Tab
	table      table.Model
	help       help.Model

	width  int
	height int
}

// NewAuditsView creates result view.
func NewAuditsView(reportStore *store.ReportStore) *AuditsView {
	s := table.DefaultStyles()
	s.Header = s.Header.Foreground(styles.Text)
	s.Selected = s.Selected.
		Background(styles.SurfaceAccent).
		Bold(false)

	return &AuditsView{
		tabs:        components.NewTabs(),
		table:       table.New(table.WithFocused(true), table.WithHeight(10), table.WithWidth(20), table.WithStyles(s)),
		report:      nil,
		header:      NewReportHeader(),
		showHeader:  true,
		reportStore: reportStore,
		help:        help.New(),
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
		case "h":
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
	v.header.Init(r)
	v.showHeader = true

	v.updateVisibleAudits()
	v.updateTableHeight()
}

func (v *AuditsView) setCategories(categories []report.Category) {
	tabs := make([]string, 0, len(categories))
	report.SortCategories(categories)

	for _, c := range categories {
		tabs = append(tabs, fmt.Sprintf("%s %0.f", c.Title, c.Score*100))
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
			styles.MutedMessageStyles.Render(lipgloss.JoinVertical(lipgloss.Center, "No results", "", "Press 'n' to enter url and measure metrics")),
		)
	}

	parts := []string{v.tabs.View()}

	if v.showHeader {
		metadata := v.header.View()
		parts = append([]string{metadata}, parts...)
	}
	if metrics := v.renderMetrics(); metrics != "" {
		parts = append(parts, metrics)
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
		metricsH = lipgloss.Height(v.renderMetrics())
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
	category := v.categories[v.tabs.Active()]
	audits := v.groupedAudits[category.ID]
	rows := make([]table.Row, 0, len(audits))

	defaultMetricsCount := 0
	if category.ID == report.PerformanceCategoryID {
		defaultMetricsCount = baseMetricsCount
	}
	metrics := make(map[string]metric, defaultMetricsCount)

	v.metrics = metrics
	v.table.SetRows(nil)

	for _, a := range audits {
		idx := slices.IndexFunc(category.AuditRefs, func(ref report.AuditRefs) bool {
			return a.ID == ref.ID
		})
		group := category.AuditRefs[idx].Group

		if group == "metrics" && a.DisplayValue != nil && a.Score != nil {
			metrics[a.Title] = metric{
				score: *a.Score,
				value: *a.DisplayValue,
			}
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
			{Title: "Title", Width: width - 67},
		}
	}

	return []table.Column{
		{Title: "", Width: 1},
		{Title: "Category", Width: 30},
		{Title: "Title", Width: width - 39},
	}
}

func fg(c color.Color, s string) string {
	return ansi.Style{}.ForegroundColor(c).String() + s + "\x1b[39m"
}

func scoreIndicator(s *float64) string {
	if s == nil {
		return fg(styles.TextMuted, "○")
	}

	switch {
	case *s >= report.NeedImprovementThreshold:
		return fg(styles.Success, "●")
	case *s >= report.PoorThreshold:
		return fg(styles.Warning, "■")
	default:
		return fg(styles.Error, "▲")
	}
}

func (v AuditsView) renderMetrics() string {
	if len(v.metrics) == 0 {
		return ""
	}
	views := make([]string, 0, len(v.metrics))
	labels := slices.Collect(maps.Keys(v.metrics))
	maxLabelW := maxLabelWidth(labels)
	slices.Sort(labels)

	for _, l := range labels {
		color := styles.Error
		m, ok := v.metrics[l]

		if !ok {
			continue
		}

		if m.score >= report.NeedImprovementThreshold {
			color = styles.Success
		} else if m.score >= report.PoorThreshold {
			color = styles.Warning
		}

		views = append(views, lipgloss.JoinHorizontal(lipgloss.Left, styles.LabelStyles.Width(maxLabelW).Render(l), "  ", metricValueStyle.Foreground(color).Render(m.value)))
	}

	return styles.BottomBorder.Width(v.width).Render(lipgloss.JoinVertical(lipgloss.Left, views...))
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

// Help returns audit view help view of audits view keybinds.
func (v AuditsView) Help() string {
	return v.help.View(auditsViewKeys)
}

// SetSize sets width and height.
func (v *AuditsView) SetSize(w, h int) {
	v.width = w
	v.height = h

	v.help.SetWidth(w)
	v.tabs.SetWidth(w)
	v.header.SetWidth(w)
	v.table.SetWidth(w)
	v.updateTableHeight()
}
