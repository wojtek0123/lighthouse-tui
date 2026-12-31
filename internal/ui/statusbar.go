package ui

import (
	"runtime/debug"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/wojtek0123/lighthouse-tui/internal/ui/styles"
)

type reportStatus string

const (
	loadingState reportStatus = "Loading..."
	errorState   reportStatus = "Error"
	idleState    reportStatus = ""
)

// StatusBar represents state of status bar of the bottom of app view.
type StatusBar struct {
	status  reportStatus
	width   int
	version string
}

// NewStatusBar creates new instance of status bar.
func NewStatusBar() *StatusBar {
	return &StatusBar{
		version: getVersion(),
		status:  idleState,
	}
}

// SetStatus sets status.
func (s *StatusBar) SetStatus(state reportStatus) {
	s.status = state
}

// SetWidth sets width of status bar.
func (s *StatusBar) SetWidth(w int) {
	s.width = w
}

// Height returns status bar height.
func (s *StatusBar) Height() int {
	return 1
}

// View renders status bar layout.
func (s StatusBar) View(help string) string {
	status := ""
	switch s.status {
	case loadingState:
		status = lipgloss.NewStyle().Foreground(styles.TextAccent).Render(string(s.status))
	case errorState:
		status = lipgloss.NewStyle().Foreground(styles.Error).Render(string(s.status))
	}

	left := help
	if status != "" {
		left = lipgloss.JoinHorizontal(lipgloss.Left, status, lipgloss.NewStyle().Foreground(styles.TextMuted).Render(" | "), help)
	}
	spare := s.width - lipgloss.Width(left) - lipgloss.Width(s.version)
	return lipgloss.JoinHorizontal(lipgloss.Left, left, strings.Repeat(" ", max(spare, 0)), s.version)
}

func (s StatusBar) Status() reportStatus {
	return s.status
}

func getVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "dev"
}
