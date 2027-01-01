package ui

import (
	"context"
	"fmt"
	"time"
	"uuid"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/wojtek0123/lighthouse-tui/internal/report"
	"github.com/wojtek0123/lighthouse-tui/internal/store"
	"github.com/wojtek0123/lighthouse-tui/internal/ui/styles"
)

const (
	minTerminalWidth  int = 50
	minTerminalHeight int = 20
)

const (
	escKey   = "esc"
	enterKey = "enter"
)

type runningCmd struct {
	ctx    context.Context
	cancel context.CancelFunc
}

// SummaryInsertedMsg is a Bubble Tea message dispatched when new summary is created.
type SummaryInsertedMsg struct {
	summary store.Summary
}

// SummariesLoadedMsg is a Bubble Tea message dispatched when summary is loaded.
type SummariesLoadedMsg struct {
	summaries store.Summaries
}

// OpenReportMsg is a Bubble Tea message dispatched when report is opened.
type OpenReportMsg struct {
	Report report.Report
}

// FetchedReportMsg is a Bubble Tea message dispatched when report has been generated.
type FetchedReportMsg struct {
	output []byte
}

type focusView int

const (
	reportListView focusView = iota
	reportDetailsView
	modalView
)

// Model represents app main type.
type Model struct {
	reportView     *ReportView
	modal          *URLModal
	reportListView *ReportsView
	statusBar      *StatusBar

	reportsStore   *store.ReportStore
	summariesStore *store.SummaryStore

	cmd *runningCmd

	active focusView
	ready  bool
	width  int
	height int

	err error
}

// InitialModel creates initial state of the app.
func InitialModel(version string, sStore *store.SummaryStore, rStore *store.ReportStore) (Model, error) {
	return Model{
		reportListView: NewReportsView(sStore, rStore),
		reportView:     NewReportView(rStore),
		modal:          NewURLModal(),
		statusBar:      NewStatusBar(version),
		ready:          false,
		reportsStore:   rStore,
		summariesStore: sStore,
		active:         reportListView,
	}, nil
}

// Init returns tea.Cmd to keep up to date others views.
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.loadSummaries(),
		GetLighthouseVersion(),
		GetChromeVersion(),
	)
}

func (m Model) loadSummaries() tea.Cmd {
	summaries, err := m.summariesStore.List()

	if err != nil {
		return ThrowError(err)
	}

	return func() tea.Msg {
		return SummariesLoadedMsg{
			summaries: summaries,
		}
	}
}

// Update is running in loop to keep state up to date.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "n":
			if m.reportListView.ChromeVersion() == "" || m.reportListView.LhVersion() == "" || m.statusBar.Loading() {
				return m, nil
			}

			m.active = modalView
			return m, nil
		case "ctrl+c", "q":
			if m.cmd != nil {
				m.cmd.cancel()
			}
			return m, tea.Quit
		case escKey:
			if m.active == modalView {
				return m.closeModal()
			} else if m.err != nil {
				m.err = nil
				m.statusBar.SetError(false)
			}
			// else if m.cmd != nil {
			// 	return m.stopRunning()
			// }
		}
	case CloseModalMsg:
		return m.closeModal()
	case EnteredURLMsg:
		m.statusBar.SetLoading(true)
		return m.generateReport(msg.URL)
	// case RestartMsg:
	// 	ctx, cancel := context.WithCancel(context.Background())
	// 	cmd := &runningCmd{ctx: ctx, cancel: cancel}
	//
	// 	m.hostnamesView.setLoading(cmd, msg.Index, true)
	//
	// 	return m, tea.Batch(getLighthouseReport(cmd, msg.URL), m.hostnamesView.spinner.Tick)
	case FetchedReportMsg:
		m.statusBar.SetLoading(false)
		return m.fetchReport(msg.output)
	case tea.WindowSizeMsg:
		m.setWindowSize(msg.Width, msg.Height)
		return m, nil
	case ErrMsg:
		m.statusBar.SetError(true)
		m.err = msg.err
		return m, nil
	case ReportSelectedMsg:
		return m.openReport(msg.ID)
	case ClosedDetailsMsg:
		m.active = reportListView
		return m, nil
	}

	switch m.active {
	case reportListView:
		m.reportListView, cmd = m.reportListView.Update(msg)
	case reportDetailsView:
		m.reportView, cmd = m.reportView.Update(msg)

	case modalView:
		if m.modal != nil {
			*m.modal, cmd = m.modal.Update(msg)
		}
	}

	return m, cmd
}

// View returns main app ui.
func (m Model) View() tea.View {
	var v tea.View

	if m.width < minTerminalWidth || m.height < minTerminalHeight {
		v.SetContent(fmt.Sprintf("Terminal is too small %dx%d", m.width, m.height))
		return v
	}

	if !m.ready {
		v.SetContent("Initializing lighthouse tui...")
		return v
	}

	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion

	if m.err != nil {
		// TODO: user cannot leave this screen. It should be a modal or in status bar.
		v.SetContent(lipgloss.NewStyle().Width(m.width).Render(m.err.Error()))
		return v
	}

	switch m.active {
	case reportListView:
		help := m.reportListView.Help()
		v.SetContent(lipgloss.JoinVertical(lipgloss.Top, RenderPane("Reports", m.reportListView.View(), m.width, m.height, true), m.statusBar.View(help)))
	case reportDetailsView:
		help := m.reportView.Help()
		v.SetContent(lipgloss.JoinVertical(lipgloss.Top, m.reportView.View(), m.statusBar.View(help)))
	case modalView:
		v.SetContent(m.modal.View(m.width, m.height))
	}

	v.BackgroundColor = styles.Surface
	v.ForegroundColor = styles.Text

	return v
}

func (m *Model) setWindowSize(w, h int) {
	statusH := m.statusBar.Height()
	m.ready = true
	m.width = w
	m.height = h - statusH

	borderSize := 2
	innerW := w - borderSize
	innerH := h - borderSize - statusH

	m.reportListView.SetSize(innerW, innerH)
	m.reportView.SetSize(w, h-statusH)
	m.statusBar.SetWidth(w)
}

func (m *Model) openReport(id uuid.UUID) (tea.Model, tea.Cmd) {
	return m, func() tea.Msg {
		r, err := m.reportsStore.Load(id)

		if err != nil {
			return ErrMsg{err: err}
		}

		m.active = reportDetailsView

		return OpenReportMsg{
			Report: *r,
		}
	}
}

// func (m *Model) stopRunning() (tea.Model, tea.Cmd) {
// 	if m.cmd != nil {
// 		m.cmd.cancel()
// 		m.cmd = nil
// 	}
//
// 	return m, nil
// }

// TODO: parse report in  goroutine using tea.Cmd.
func (m *Model) fetchReport(output []byte) (tea.Model, tea.Cmd) {
	m.cmd = nil
	r, err := report.Parse(output)

	if err != nil {
		return m, ThrowError(err)
	}

	createdAt, err := time.Parse(time.RFC3339, r.FetchTime)

	if err != nil {
		return m, ThrowError(err)
	}

	id := uuid.NewV7()
	summary := store.Summary{
		ID:        id,
		URL:       r.FinalURL,
		CreatedAt: createdAt,
		Scores: store.Score{
			Performance:     r.Metric(report.PerformanceCategoryID),
			Accessibility:   r.Metric(report.AccessibilityCategoryID),
			BestPractices:   r.Metric(report.BestPractisesCategoryID),
			SEO:             r.Metric(report.SeoCategoryID),
			AgenticBrowsing: r.Metric(report.AgenticBrowsingCategoryID),
		},
	}

	err = m.reportsStore.Save(id, output)

	if err != nil {
		return m, ThrowError(err)
	}

	// TODO: handle savings fail. Delete report.
	err = m.summariesStore.Save(summary)

	if err != nil {
		return m, ThrowError(err)
	}

	// TODO: config option: open_after_run = auto | ask | never
	return m, insertSummary(summary)
}

func (m *Model) closeModal() (tea.Model, tea.Cmd) {
	m.active = reportListView

	return m, nil
}

func insertSummary(summary store.Summary) tea.Cmd {
	return func() tea.Msg {
		return SummaryInsertedMsg{
			summary: summary,
		}
	}
}

func (m *Model) generateReport(url string) (tea.Model, tea.Cmd) {
	ctx, cancel := context.WithCancel(context.Background())
	cmd := &runningCmd{ctx: ctx, cancel: cancel}

	return m, func() tea.Msg {
		data, err := report.RunLighthouse(cmd.ctx, url)

		defer cmd.cancel()

		if err != nil {
			return ErrMsg{err: err}
		}

		return FetchedReportMsg{
			output: data,
		}
	}
}
