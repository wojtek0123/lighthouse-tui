package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/wojtek0123/lighthouse-tui/internal/store"
	"github.com/wojtek0123/lighthouse-tui/internal/ui/styles"
)

const oneColumnThreshold = 120

const (
	detailsView int = iota
	listView
)

// ReportView represents report details and report audits.
type ReportView struct {
	details *AuditView
	list    *AuditsView

	focused    bool
	activeView int

	leftColW, rightColW int
	width               int
	height              int
}

// NewReportView creates new instance of ReportView.
func NewReportView(reportStore *store.ReportStore) *ReportView {
	return &ReportView{
		details:    NewAuditView(),
		list:       NewAuditsView(reportStore),
		focused:    false,
		activeView: listView,
	}
}

// Update keeps report view up-to-date.
func (v *ReportView) Update(msg tea.Msg) (*ReportView, tea.Cmd) {
	switch msg := msg.(type) {
	case AuditDetailsClosedMsg:
		v.activeView = listView
		return v, nil
	case AuditSelectedMsg:
		v.activeView = detailsView
		v.details.SetFullscreen(v.width <= oneColumnThreshold)
		v.details.SetAudit(msg.Audit)
		return v, nil
	case OpenReportMsg:
		v.list.SetReport(msg.Report)
		a, ok := v.list.SelectedAudit()
		if ok {
			v.details.SetAudit(a)
		}
		return v, nil
	case ChangedAuditMsg:
		v.details.SetAudit(msg.Audit)
	case FullscreenMsg:
		if msg.State || v.width <= oneColumnThreshold {
			v.details.SetWidth(v.width)
		} else {
			v.details.SetWidth(v.rightColW)
		}
	}

	var cmd tea.Cmd

	switch v.activeView {
	case detailsView:
		v.details, cmd = v.details.Update(msg)
	case listView:
		v.list, cmd = v.list.Update(msg)
	}

	return v, cmd
}

// View returns layout of report view.
func (v ReportView) View() string {
	if v.details.Fullscreen() && v.details.HasAudit() {
		return RenderPane("Audit details", v.details.View(), v.width, v.height, v.activeView == detailsView)
	}

	if v.width > oneColumnThreshold {
		return lipgloss.JoinHorizontal(lipgloss.Left, RenderPane("Audits", v.list.View(), v.leftColW, v.height, v.activeView == listView), RenderPane("Audit details", v.details.View(), v.rightColW, v.height, v.activeView == detailsView))
	}

	return RenderPane("Audits", v.list.View(), v.width, v.height, v.activeView == listView)
}

// SetFocus sets focus.
func (v *ReportView) SetFocus(f bool) {
	v.focused = f
}

// Help returns active view help.
func (v ReportView) Help() string {
	if v.activeView == listView {
		return v.list.Help()
	}

	return v.details.Help()
}

// SetSize sets width and height.
func (v *ReportView) SetSize(w, h int) {
	v.width = w
	v.height = h
	innerHeight := h - 2

	if w > oneColumnThreshold {
		leftColumn := w * 3 / 5
		rightColumn := w - leftColumn
		v.leftColW = leftColumn
		v.rightColW = rightColumn

		v.list.SetSize(leftColumn, innerHeight)
		v.details.SetSize(rightColumn, innerHeight)
	} else {
		v.list.SetSize(w, innerHeight)
		v.details.SetSize(w, innerHeight)
	}
}

// RenderPane renders pane with borders. Border color change based on focus state.
func RenderPane(header, content string, width, height int, focus bool) string {
	if width < 7 || height < 3 {
		return ""
	}

	borderColor := styles.TextMuted
	titleColor := styles.TextMuted
	if focus {
		borderColor = styles.TextAccent
		titleColor = styles.TextAccent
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
