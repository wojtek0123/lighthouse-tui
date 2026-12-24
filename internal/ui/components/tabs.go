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
	width int

	start, end int
}

var (
	inactiveStyle  = lipgloss.NewStyle().Foreground(styles.SurfaceMuted).Padding(0, 1).Background(styles.Black)
	activeTabStyle = lipgloss.NewStyle().Foreground(styles.Black).Padding(0, 1).Background(styles.TextAccent)
)

// NewTabs creates tab component.
func NewTabs() *Tab {
	return &Tab{
		items: []string{},
		index: 0,
		start: 0,
		end:   0,
		width: 0,
	}
}

// View returns tabs view.
func (t *Tab) View() string {
	tabs := make([]string, 0, len(t.items))

	if len(t.items) == 0 {
		return ""
	}

	for i := t.start; i <= t.end; i++ {
		if i == t.index {
			tabs = append(tabs, activeTabStyle.Render(t.items[i]))
		} else {
			tabs = append(tabs, inactiveStyle.Render(t.items[i]))
		}
	}

	prefix := ""
	suffix := ""

	if t.start != 0 {
		prefix = lipgloss.NewStyle().Foreground(styles.SurfaceMuted).Render("←") + " "
	}

	if t.end < len(t.items)-1 {
		suffix = " " + lipgloss.NewStyle().Foreground(styles.SurfaceMuted).Render("→")
	}

	return lipgloss.NewStyle().PaddingBottom(1).Render(lipgloss.JoinHorizontal(lipgloss.Left, prefix, strings.Join(tabs, " "), suffix))
}

func (t *Tab) updateRange() {
	const offset = 1
	totalWidth := 0

	for i, item := range t.items {
		tab := activeTabStyle.Render(item)
		totalWidth += lipgloss.Width(tab) + offset

		if t.width < totalWidth && i >= 1 {
			t.end = i - 1
			break
		}

		if i == len(t.items)-1 {
			t.end = len(t.items) - 1
		}
	}

	if t.index > t.end {
		spread := t.end - t.start
		t.end = t.index
		t.start = t.index - spread
	}
}

// SetTabs sets available tabs.
func (t *Tab) SetTabs(tabs []string) {
	t.items = tabs
	t.updateRange()
}

// SetActive sets active tab by index.
func (t *Tab) SetActive(i int) {
	t.index = i
	t.updateRange()
}

// Active return active tab index.
func (t Tab) Active() int {
	return t.index
}

// Next changes tab index to next.
func (t *Tab) Next() {
	if t.index == t.end {
		if t.index == len(t.items)-1 {
			return
		}

		if len(t.items) > t.end {
			t.start += 1
			t.end += 1
			t.index++
		}
		// else {
		// 	t.index = 0
		// }
	} else {
		t.index++
	}

	// t.updateViewport()
	//
	// if t.index == len(t.items)-1 {
	// 	t.index = 0
	// } else {
	// 	t.index++
	// }
}

// Previous changes tab index to previous.
func (t *Tab) Previous() {
	if t.index == t.start {
		if t.start > 0 {
			t.start--
			t.end--
			t.index--
		}
		// else {
		// 	t.index =
		// }
	} else {
		t.index--
	}

	// if t.index == 0 {
	// 	t.index = len(t.items) - 1
	// } else {
	// 	t.index--
	// }
}

// Index returns index of active tab.
func (t Tab) Index() int {
	return t.index
}

// SetWidth sets width.
func (t *Tab) SetWidth(w int) {
	t.width = w
	t.updateRange()
}
