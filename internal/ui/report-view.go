package ui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/wojtek0123/lighthouse-tui/internal/store"
)

const (
	detailsView int = iota
	listView
)

// ReportView represents report details and report audits.
type ReportView struct {
	details *AuditDetailsView
	list    *ReportAuditsView

	focused    bool
	activeView int

	leftColumnWidth, rightColumnWidth int
	width                             int
	height                            int
}

// NewReportView creates new instance of ReportView.
func NewReportView(reportStore *store.ReportStore) *ReportView {
	return &ReportView{
		details:    NewAuditDetailsView(),
		list:       NewReportAuditsView(reportStore),
		focused:    false,
		activeView: listView,
	}
}

// Update keeps report view up-to-date.
func (v *ReportView) Update(msg tea.Msg) (*ReportView, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case AuditDetailsClosedMsg:
		v.activeView = listView
		return v, nil
	case AuditSelectedMsg:
		v.activeView = detailsView
		v.details.SetFullscreen(v.width <= 120)
		v.details.SelectAudit(msg.Audit)
		return v, nil
	case OpenReportMsg:
		v.list.SetReport(msg.Report)
		a, ok := v.list.SelectedAudit()
		if ok {
			v.details.SelectAudit(a)
		}
		return v, nil
	}

	if v.activeView == listView {
		cursor := v.list.table.Cursor()

		v.list, cmd = v.list.Update(msg)
		cmds = append(cmds, cmd)

		if cursor != v.list.table.Cursor() {
			a, ok := v.list.SelectedAudit()
			if ok {
				v.details.SelectAudit(a)
			}
		}
	}

	if v.activeView == detailsView {
		v.details, cmd = v.details.Update(msg)
		cmds = append(cmds, cmd)
	}

	return v, tea.Batch(cmds...)
}

// View returns layout of report view.
func (v ReportView) View() string {
	if v.details.Fullscreen() && v.details.HasAudit() {
		return v.details.View()
	}

	if v.width > 120 {
		return lipgloss.JoinHorizontal(lipgloss.Left, RenderPane("Audits", v.list.View(), v.leftColumnWidth, v.height, v.activeView == listView), RenderPane("Audit details", v.details.View(), v.rightColumnWidth, v.height, v.activeView == detailsView))
	}

	return v.list.View()
}

// SetFocus sets focus.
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

		v.list.SetSize(leftColumn, h)
		v.details.SetSize(rightColumn, h)
	} else {
		v.list.SetSize(w, h-2)
		v.details.SetSize(w, h-2)
	}
}
