package ui

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"uuid"

	tea "charm.land/bubbletea/v2"
	"github.com/wojtek0123/lighthouse-tui/internal/store"
	"github.com/wojtek0123/lighthouse-tui/internal/ui/components"
)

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

	focused bool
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
func (v ReportListView) Update(msg tea.Msg) (ReportListView, tea.Cmd) {
	if !v.focused {
		return v, nil
	}

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "d":
			return v.DeleteRow()
		case "enter":
			return v.SelectReport()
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

func (v ReportListView) deleteHostname(hostname string, ids []uuid.UUID) tea.Cmd {
	return func() tea.Msg {
		errs := []error{}
		deleted := []uuid.UUID{}

		for _, id := range ids {
			if err := v.summaryStore.SoftDelete(id); err != nil {
				errs = append(errs, err)
				continue
			}

			if err := v.reportStore.SoftDelete(id); err != nil {
				if rerr := v.summaryStore.Restore(id); rerr != nil {
					err = errors.Join(err, rerr)
				}

				errs = append(errs, err)
				continue
			}

			if err := v.summaryStore.HardDelete(id); err != nil {
				errs = append(errs, err)
				continue
			}

			deleted = append(deleted, id)
		}

		return HostnameDeletedMsg{
			Hostname:     hostname,
			IDs:          deleted,
			Err:          errors.Join(errs...),
			IsAllDeleted: len(ids) == len(deleted),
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

func (v *ReportListView) UpdateSummaries(s store.Summary) {
	h := s.Hostname()

	summaries := v.grouped[h]
	i := slices.IndexFunc(summaries, func(x store.Summary) bool {
		return x.ID == s.ID
	})
	if i == -1 {
		return
	}

	summaries = slices.Delete(summaries, i, i+1)

	if len(summaries) == 0 {
		delete(v.grouped, h)
	} else {
		v.grouped[h] = summaries
	}

	v.updateTableRows()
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

func (v *ReportListView) deleteReport(hostname string, id uuid.UUID) tea.Cmd {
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

func (v ReportListView) SelectReport() (ReportListView, tea.Cmd) {
	row := v.expandableTable.Selected()

	if row != nil {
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

func (v ReportListView) DeleteRow() (ReportListView, tea.Cmd) {
	row := v.expandableTable.Selected()

	if row == nil {
		return v, nil
	}

	if row.IsChild {
		id, err := uuid.Parse(row.Child.ID)

		if err != nil {
			return v, ThrowError(fmt.Errorf("row child id parsing: %w", err))
		}

		return v, v.deleteReport(row.Parent.ID, id)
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
