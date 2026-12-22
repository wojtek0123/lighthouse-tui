package ui

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"uuid"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/wojtek0123/lighthouse-tui/internal/store"
	"github.com/wojtek0123/lighthouse-tui/internal/ui/components"
)

var emptyStateStyle = lipgloss.NewStyle().Foreground(lipgloss.BrightBlack)

// ReportSelectedMsg is a Bubble tea message dispatched when report is selected.
type ReportSelectedMsg struct {
	ID uuid.UUID
}

// ReportDeletedMsg is a Bubble tea message dispatched when summary report is deleted.
type ReportDeletedMsg struct {
	Hostname string
	ID       uuid.UUID
}

// HostnameDeletedMsg is a Bubble tea message dispatched when summary report is deleted.
type HostnameDeletedMsg struct {
	Hostname     string
	IDs          []uuid.UUID
	Err          error
	IsAllDeleted bool
}

// DeletedHostnameMsg is a Bubble tea message dispatched when all reports are deleted which belongs to a deleted hostname.
type DeletedHostnameMsg struct{}

// ReportListView represents state of the view.
type ReportListView struct {
	grouped         store.GroupedSummaries
	expandableTable *components.ExpandableTable

	summaryStore *store.SummaryStore
	reportStore  *store.ReportStore

	focused       bool
	width, height int
}

// NewReportListView creates new instance of ReportListView.
func NewReportListView(summaryStore *store.SummaryStore, reportStore *store.ReportStore) *ReportListView {
	return &ReportListView{
		expandableTable: components.NewExpandableTable(),
		grouped:         store.NewGroupedSummaries(),
		focused:         false,
		summaryStore:    summaryStore,
		reportStore:     reportStore,
	}
}

// Update states of the ReportListView.
func (v *ReportListView) Update(msg tea.Msg) (*ReportListView, tea.Cmd) {
	if !v.focused {
		return v, nil
	}

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "d":
			return v.deleteRow()
		case enterKey:
			return v.selectReport()
		}
	case HostnameDeletedMsg:
		if msg.IsAllDeleted {
			delete(v.grouped, msg.Hostname)
		} else {
			for _, id := range msg.IDs {
				v.omitSummary(msg.Hostname, id)
			}
		}

		v.updateTableRows()

		return v, nil
	case ReportDeletedMsg:
		v.omitSummary(msg.Hostname, msg.ID)
		v.updateTableRows()

		return v, nil

	case SummariesLoadedMsg:
		v.grouped = msg.summaries.GroupByHostname()
		v.updateTableRows()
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
	v.grouped[h] = append(v.grouped[h], s)
	v.updateTableRows()
}

// deleteReport reports whether the report was removed. It can return true
// with a non-nil error if only the tmp file cleanup failed.
func (v ReportListView) deleteReport(id uuid.UUID) (bool, error) {
	if err := v.summaryStore.SoftDelete(id); err != nil {
		return false, fmt.Errorf("delete summary %s: %w", id, err)
	}

	if err := v.reportStore.SoftDelete(id); err != nil {
		return false, errors.Join(
			fmt.Errorf("delete report %s: %w", id, err),
			v.summaryStore.Restore(id),
		)
	}

	return true, errors.Join(
		v.summaryStore.HardDelete(id),
		v.reportStore.HardDelete(id),
	)
}

func (v ReportListView) deleteHostname(hostname string, ids []uuid.UUID) tea.Cmd {
	ids = slices.Clone(ids)

	return func() tea.Msg {
		errs := make([]error, 0, len(ids))
		deleted := make([]uuid.UUID, 0, len(ids))

		for _, id := range ids {
			ok, err := v.deleteReport(id)
			if ok {
				deleted = append(deleted, id)
			}
			errs = append(errs, err)
		}

		return HostnameDeletedMsg{
			Hostname:     hostname,
			IDs:          deleted,
			Err:          errors.Join(errs...),
			IsAllDeleted: len(deleted) == len(ids),
		}
	}
}

func (v *ReportListView) omitSummary(hostname string, id uuid.UUID) {
	summaries := v.grouped[hostname]

	i := slices.IndexFunc(summaries, func(s store.Summary) bool {
		return s.ID == id
	})
	if i == -1 {
		return
	}

	v.grouped[hostname] = slices.Delete(v.grouped[hostname], i, i+1)

	if len(v.grouped[hostname]) == 0 {
		delete(v.grouped, hostname)
	}
}

func (v *ReportListView) updateTableRows() {
	hostnames := slices.Sorted(maps.Keys(v.grouped))
	rows := make([]components.TableRow, 0, len(hostnames))

	for _, h := range hostnames {
		v.grouped[h].Sort()

		rows = append(rows, components.TableRow{
			ID:       h,
			Values:   []string{h},
			Children: buildRowChildren(v.grouped[h]),
		})
	}

	v.expandableTable.SetRows(rows)
}

func (v *ReportListView) deleteReportCmd(hostname string, id uuid.UUID) tea.Cmd {
	return func() tea.Msg {
		if err := v.summaryStore.SoftDelete(id); err != nil {
			return ThrowError(err)
		}

		if err := v.reportStore.SoftDelete(id); err != nil {
			if rerr := v.summaryStore.Restore(id); rerr != nil {
				err = errors.Join(err, rerr)
			}

			return ThrowError(err)
		}

		if err := v.summaryStore.HardDelete(id); err != nil {
			return ThrowError(err)
		}

		return ReportDeletedMsg{
			Hostname: hostname,
			ID:       id,
		}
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

	if len(v.expandableTable.Rows()) == 0 {
		return lipgloss.Place(v.width, v.height, lipgloss.Center, lipgloss.Center, emptyStateStyle.Render(lipgloss.JoinVertical(lipgloss.Center, "No reports to show", "Press 'n' to generate a new report")))
	}

	return v.expandableTable.View()
}

// SetSize sets size of report list view instance.
func (v *ReportListView) SetSize(w, h int) {
	v.expandableTable.SetWidth(w)
	v.expandableTable.SetHeight(h)
	v.updateTableHeaders(w)
	v.width = w
	v.height = h
}

// SetFocus sets if report list view is focus or not.
func (v *ReportListView) SetFocus(f bool) {
	v.focused = f
}

func (v *ReportListView) selectReport() (*ReportListView, tea.Cmd) {
	row := v.expandableTable.Selected()

	if row == nil {
		return v, nil
	}

	if !row.IsChild {
		return v, nil
	}

	id, err := uuid.Parse(row.Child.ID)

	if err != nil {
		return v, ThrowError(err)
	}

	return v, func() tea.Msg {
		return ReportSelectedMsg{ID: id}
	}
}

func (v *ReportListView) deleteRow() (*ReportListView, tea.Cmd) {
	row := v.expandableTable.Selected()

	if row == nil {
		return v, nil
	}

	if row.IsChild {
		id, err := uuid.Parse(row.Child.ID)

		if err != nil {
			return v, ThrowError(fmt.Errorf("row child id parsing: %w", err))
		}

		return v, v.deleteReportCmd(row.Parent.ID, id)
	}

	hostname := row.Parent.ID
	summaries := v.grouped[hostname]
	ids := []uuid.UUID{}

	for _, s := range summaries {
		ids = append(ids, s.ID)
	}

	return v, v.deleteHostname(hostname, ids)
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
