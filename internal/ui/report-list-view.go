package ui

import (
	"strconv"
	"uuid"

	tea "charm.land/bubbletea/v2"
	"github.com/wojtek0123/lighthouse-tui/internal/store"
	"github.com/wojtek0123/lighthouse-tui/internal/ui/components"
)

// SelectReportMsg is a Bubble tea message dispatched when report is selected.
type SelectReportMsg struct {
	ID uuid.UUID
}

// ReportListView represents state of the view.
type ReportListView struct {
	summariesByHostname store.GroupedSummaries
	expandableTable     *components.ExpandableTable

	focused bool
}

// NewReportListView creates new instance of ReportListView.
func NewReportListView() *ReportListView {
	return &ReportListView{
		expandableTable:     components.NewExpandableTable(),
		summariesByHostname: store.NewGroupedSummaries(),
		focused:             false,
	}
}

// Update states of the ReportListView.
func (v ReportListView) Update(msg tea.Msg) (ReportListView, tea.Cmd) {
	if !v.focused {
		return v, nil
	}

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		//nolint:gocritic
		switch msg.String() {
		case "enter":
			childRow, ok := v.expandableTable.SelectedChildRow()

			if !ok {
				return v, nil
			}

			id, err := uuid.Parse(childRow.ID)

			if err != nil {
				return v, ThrowError(err)
			}

			return v, selectReportCmd(id)
		}
	case SummariesLoadedMsg:
		v.summariesByHostname = msg.summaries.GroupByHostname()
		v.initTableRows()
		return v, nil
	case SummaryInsertedMsg:
		v.insertSummary(msg.summary)
		return v, nil
	}

	var cmd tea.Cmd
	v.expandableTable, cmd = v.expandableTable.Update(msg)

	return v, cmd
}

func (v *ReportListView) insertSummary(s store.Summary) {
	h := s.Hostname()

	if _, exists := v.summariesByHostname[h]; !exists {
		v.expandableTable.InsertRow(buildRow(s))
	} else {
		v.expandableTable.InsertChildRow(h, buildChildRow(s))
	}

	v.summariesByHostname[h] = append(v.summariesByHostname[h], s)
}

func (v *ReportListView) initTableRows() {
	rows := make([]components.TableRow, 0, len(v.summariesByHostname))

	for hostname, summaries := range v.summariesByHostname {
		rows = append(rows, components.TableRow{
			ID:       hostname,
			Values:   []string{hostname},
			Expanded: false,
			Children: buildRowChildren(summaries),
		})
	}

	v.expandableTable.SetRows(rows)
}

func buildRow(s store.Summary) components.TableRow {
	return components.TableRow{
		ID:       s.Hostname(),
		Values:   []string{s.Hostname()},
		Expanded: false,
		Children: buildRowChildren(store.Summaries{s}),
	}
}

func buildChildRow(s store.Summary) components.TableChildRow {
	return components.TableChildRow{
		ID: s.ID.String(),
		Values: []string{
			s.Path(),
			strconv.Itoa(s.Scores.Performance),
			strconv.Itoa(s.Scores.Accessibility),
			strconv.Itoa(s.Scores.BestPractices),
			strconv.Itoa(s.Scores.SEO),
			s.CreatedAt.Format("2006-01-02 15:04"),
			// timeAgo(summary.CreatedAt),
		},
	}
}

func buildRowChildren(ss store.Summaries) []components.TableChildRow {
	rows := make([]components.TableChildRow, 0, len(ss))

	for _, s := range ss {
		rows = append(rows, buildChildRow(s))
	}

	return rows
}

func (v *ReportListView) updateTableHeaders(width int) {
	var headers = []components.TableHeader{
		{Title: "Host / Page", Width: width - 70},
		{Title: "Perf", Width: 10},
		{Title: "A11Y", Width: 10},
		{Title: "BP", Width: 10},
		{Title: "SEO", Width: 10},
		{Title: "Date", Width: 30},
	}

	v.expandableTable.SetHeaders(headers)
}

// View renders ReportListView layout.
func (v ReportListView) View() string {
	return v.expandableTable.View()
}

// SetSize sets size of report list view instance.
func (v *ReportListView) SetSize(w, h int) {
	v.expandableTable.SetWidth(w)
	v.expandableTable.SetHeight(h)
	v.updateTableHeaders(w)
}

// SetFocus sets if report list view is focus or not.
func (v *ReportListView) SetFocus(f bool) {
	v.focused = f
}

func selectReportCmd(id uuid.UUID) tea.Cmd {
	return func() tea.Msg { return SelectReportMsg{ID: id} }
}

// func timeAgo(t time.Time) string {
// 	d := time.Since(t)
// 	switch {
// 	case d < time.Minute:
// 		return "just now"
// 	case d < time.Hour:
// 		return fmt.Sprintf("%d min ago", int(d.Minutes()))
// 	case d < 24*time.Hour:
// 		return fmt.Sprintf("%d hr ago", int(d.Hours()))
// 	case d < 7*24*time.Hour:
// 		return fmt.Sprintf("%d days ago", int(d.Hours()/24))
// 	default:
// 		return t.Format("Jan 2, 2006")
// 	}
// }
