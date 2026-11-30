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
)

const (
	minTerminalWidth  int = 50
	minTerminalHeight int = 20
)

var (
	activeBorderColor   = lipgloss.Color("62")  // Indigo/Purple.
	inactiveBorderColor = lipgloss.Color("240") // Dark Gray.
	// activeTitleColor    = lipgloss.Color("212") // Pink.
	inactiveTitleColor = lipgloss.Color("240") // Dark Gray.
)

type runningCmd struct {
	ctx    context.Context
	cancel context.CancelFunc
}

// SummaryInsertedMsg is a Bubble Tea message dispatched when new summary is created.
type SummaryInsertedMsg struct {
	summary store.Summary
}

// ReportViewSizeMsg is a Bubble Tea message dispatched when result view size is changed.
type ReportViewSizeMsg struct {
	width, height int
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
	err    error
}

type focusView int

const (
	reportList focusView = iota
	reportDetails
)

// Model represents app main type.
type Model struct {
	reportView     *ReportView
	modal          *URLModal
	reportListView *ReportListView

	reportsStore   *store.ReportStore
	summariesStore *store.SummaryStore

	showModal bool
	cmd       *runningCmd

	active focusView
	ready  bool
	width  int
	height int

	error error
}

// InitialModel creates initial state of the app.
func InitialModel(dir string) Model {
	reportStore := store.NewReportStore(dir)

	return Model{
		reportListView: NewReportListView(),
		reportView:     NewReportView(reportStore),
		modal:          NewURLModal(),
		ready:          false,
		reportsStore:   reportStore,
		summariesStore: store.NewSummaryStore(dir),
		active:         reportList,
	}
}

// Init returns tea.Cmd to keep up to date others views.
func (m Model) Init() tea.Cmd {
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
	var cmds []tea.Cmd

	m.focusActiveView()

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "n":
			m.showModal = true
			return m, nil
		case "ctrl+c", "q":
			return m, tea.Quit
		case "esc":
			// TODO: when cmd is running user cannot leave details.
			if m.showModal {
				return m.closeModal()
			} else if m.cmd != nil {
				return m.stopRunning()
			}
		}
	case CloseModalMsg:
		return m.closeModal()
	case EnteredURLMsg:
		ctx, cancel := context.WithCancel(context.Background())
		cmd := &runningCmd{ctx: ctx, cancel: cancel}

		// TODO: app is freezing while cmd is running
		return m, getLighthouseReport(cmd, msg.URL)
	// case RestartMsg:
	// 	ctx, cancel := context.WithCancel(context.Background())
	// 	cmd := &runningCmd{ctx: ctx, cancel: cancel}
	//
	// 	m.hostnamesView.setLoading(cmd, msg.Index, true)
	//
	// 	return m, tea.Batch(getLighthouseReport(cmd, msg.URL), m.hostnamesView.spinner.Tick)
	case FetchedReportMsg:
		m.cmd = nil
		if msg.err != nil {
			return m, ThrowError(msg.err)
		}

		return m.fetchReport(msg.output)
	case tea.WindowSizeMsg:
		m.setWindowSize(msg.Width, msg.Height)
	case errMsg:
		m.error = msg.err
		return m, nil
	case SelectReportMsg:
		return m.openReport(msg.ID)
	case ClosedDetailsMsg:
		m.active = reportList
		return m, nil
	}

	if m.showModal {
		*m.modal, cmd = m.modal.Update(msg)
		cmds = append(cmds, cmd)
	} else {
		*m.reportListView, cmd = m.reportListView.Update(msg)
		cmds = append(cmds, cmd)

		*m.reportView, cmd = m.reportView.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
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

	if m.error != nil {
		// TODO: user cannot leave this screen. It should be a modal.
		v.SetContent(m.error.Error())
		return v
	}

	if m.showModal {
		v.SetContent(m.modal.View(m.width, m.height))
	} else {
		switch m.active {
		case reportList:
			v.SetContent(m.reportListView.View())
		case reportDetails:
			v.SetContent(m.reportView.View())
		}
	}

	return v
}

func (m *Model) setWindowSize(w, h int) {
	m.ready = true
	m.width = w
	m.height = h
	m.reportListView.SetSize(w, h)
}

func (m *Model) openReport(id uuid.UUID) (tea.Model, tea.Cmd) {
	r, err := m.reportsStore.Load(id)

	if err != nil {
		return m, ThrowError(err)
	}

	m.active = reportDetails

	return m, func() tea.Msg {
		return OpenReportMsg{
			Report: *r,
		}
	}
}

func (m *Model) stopRunning() (tea.Model, tea.Cmd) {
	if m.cmd != nil {
		m.cmd.cancel()
		m.cmd = nil
	}

	return m, nil
}

func (m *Model) fetchReport(output []byte) (tea.Model, tea.Cmd) {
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
			Performance:     r.Metrics()[report.PerformanceCategoryID],
			Accessibility:   r.Metrics()[report.AccessibilityCategoryID],
			BestPractices:   r.Metrics()[report.BestPractisesCategoryID],
			SEO:             r.Metrics()[report.SeoCategoryID],
			AgenticBrowsing: r.Metrics()[report.AgenticBrowsingCategoryID],
		},
	}

	err = m.reportsStore.Save(id, output)

	if err != nil {
		return m, ThrowError(err)
	}

	// TODO: handle savings fail. Delete report.
	err = m.summariesStore.Save(&summary)

	if err != nil {
		return m, ThrowError(err)
	}

	m.reportView.SetReport(r)

	// TODO: config option: open_after_run = auto | ask | never
	return m, insertSummary(summary)
}

func (m *Model) focusActiveView() {
	m.reportListView.SetFocus(m.active == reportList)
	m.reportView.SetFocus(m.active == reportDetails)
}

func (m *Model) closeModal() (tea.Model, tea.Cmd) {
	m.showModal = false

	return m, nil
}

func insertSummary(summary store.Summary) tea.Cmd {
	return func() tea.Msg {
		return SummaryInsertedMsg{
			summary: summary,
		}
	}
}

func getLighthouseReport(cmd *runningCmd, url string) tea.Cmd {
	return func() tea.Msg {
		data, err := report.RunLighthouse(cmd.ctx, url)

		defer cmd.cancel()

		if err != nil {
			return FetchedReportMsg{
				output: nil,
				err:    err,
			}
		}

		return FetchedReportMsg{
			output: data,
			err:    nil,
		}
	}
}
