package ui

import (
	"runtime/debug"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/wojtek0123/lighthouse-tui/internal/ui/styles"
)

var (
	loadingStateStyles = lipgloss.NewStyle().Foreground(styles.TextAccent)
	errorStateStyles   = lipgloss.NewStyle().Foreground(styles.Error)
)

// StatusBar represents state of status bar of the bottom of app view.
type StatusBar struct {
	loading, err bool
	width        int
	version      string
}

// NewStatusBar creates new instance of status bar.
func NewStatusBar() *StatusBar {
	return &StatusBar{
		version: getVersion(),
		loading: false,
		err:     false,
	}
}

// SetLoading sets loading state.
func (s *StatusBar) SetLoading(l bool) {
	s.loading = l
	if l {
		s.err = false
	}
}

// SetError sets error state.
func (s *StatusBar) SetError(e bool) {
	s.err = e
	if e {
		s.loading = false
	}
}

// SetWidth sets width of status bar.
func (s *StatusBar) SetWidth(w int) {
	s.width = w
}

// Height returns status bar height.
func (s StatusBar) Height() int {
	return lipgloss.Height(s.View(""))
}

// View renders status bar layout.
func (s StatusBar) View(help string) string {
	status := ""

	switch {
	case s.loading:
		status = loadingStateStyles.Render("Loading...")
	case s.err:
		status = errorStateStyles.Render("Error")
	}

	left := help
	if status != "" {
		left = lipgloss.JoinHorizontal(lipgloss.Left, status, lipgloss.NewStyle().Foreground(styles.TextMuted).Render(" | "), help)
	}

	spare := s.width - lipgloss.Width(left) - lipgloss.Width(s.version)
	return lipgloss.JoinHorizontal(lipgloss.Left, left, strings.Repeat(" ", max(spare, 0)), s.version)
}

// Loading returns loading state.
func (s StatusBar) Loading() bool {
	return s.loading
}

func getVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "dev"
}
