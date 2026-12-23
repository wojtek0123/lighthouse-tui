// Package components provides custom components.
package components

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/wojtek0123/lighthouse-tui/internal/ui/styles"
)

// Tab represents tabs state, manages tabs, and active and focus state.
type Tab struct {
	items []string
	index int
}

var (
	inactiveStyle  = lipgloss.NewStyle().Foreground(styles.SurfaceMuted).Padding(0, 1).Background(styles.Black)
	activeTabStyle = lipgloss.NewStyle().Foreground(styles.Black).Padding(0, 1).Background(styles.TextAccent)
)

// NewTabs creates tab component.
func NewTabs() *Tab {
	return &Tab{}
}

// View returns tabs view.
func (t *Tab) View() string {
	tabs := make([]string, 0, len(t.items))

	for i, tab := range t.items {
		if i == t.index {
			tabs = append(tabs, activeTabStyle.Render(tab))
		} else {
			tabs = append(tabs, inactiveStyle.Render(tab))
		}
	}

	return lipgloss.NewStyle().PaddingBottom(1).Render(lipgloss.JoinHorizontal(lipgloss.Left, "", strings.Join(tabs, " ")))
}

// SetTabs sets available tabs.
func (t *Tab) SetTabs(tabs []string) {
	t.items = tabs
}

// SetActive sets active tab by index.
func (t *Tab) SetActive(i int) {
	t.index = i
}

// Active return active tab index.
func (t Tab) Active() int {
	return t.index
}

// Next changes tab index to next.
func (t *Tab) Next() {
	if t.index == len(t.items)-1 {
		t.index = 0
	} else {
		t.index++
	}
}

// Previous changes tab index to previous.
func (t *Tab) Previous() {
	if t.index == 0 {
		t.index = len(t.items) - 1
	} else {
		t.index--
	}
}

// Index returns index of active tab.
func (t Tab) Index() int {
	return t.index
}
