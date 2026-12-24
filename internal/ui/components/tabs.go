// Package components provides custom components.
package components

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/wojtek0123/lighthouse-tui/internal/ui/styles"
)

const (
	leftArrowIcon  = "←"
	rightArrowIcon = "→"
)

// Tab represents tabs state, manages tabs, and active and focus state.
type Tab struct {
	items  []string
	active int
	width  int

	start, end int
}

var (
	inactiveStyle  = lipgloss.NewStyle().Foreground(styles.SurfaceMuted).Padding(0, 1).Background(styles.Black)
	activeTabStyle = lipgloss.NewStyle().Foreground(styles.Black).Padding(0, 1).Background(styles.TextAccent)
)

// NewTabs creates tab component.
func NewTabs() *Tab {
	return &Tab{
		items:  []string{},
		active: 0,
		start:  0,
		end:    0,
		width:  0,
	}
}

// View returns tabs view.
func (t *Tab) View() string {
	if len(t.items) == 0 {
		return ""
	}

	tabs := make([]string, 0, len(t.items))

	for i := t.start; i <= t.end; i++ {
		if i == t.active {
			tabs = append(tabs, activeTabStyle.Render(t.items[i]))
		} else {
			tabs = append(tabs, inactiveStyle.Render(t.items[i]))
		}
	}

	prefix := ""
	suffix := ""

	if t.start != 0 {
		prefix = lipgloss.NewStyle().Foreground(styles.SurfaceMuted).Render(leftArrowIcon) + " "
	}

	if t.end < len(t.items)-1 {
		suffix = " " + lipgloss.NewStyle().Foreground(styles.SurfaceMuted).Render(rightArrowIcon)
	}

	return lipgloss.NewStyle().PaddingBottom(1).Render(lipgloss.JoinHorizontal(lipgloss.Left, prefix, strings.Join(tabs, " "), suffix))
}

func (t *Tab) updateRange() {
	const gap = 1
	const arrowWidth = 2
	totalWidth := arrowWidth
	t.end = 0
	t.start = 0

	for i, item := range t.items {
		if i > 0 {
			totalWidth += gap
		}
		totalWidth += lipgloss.Width(activeTabStyle.Render(item))

		if totalWidth > t.width {
			break
		}
		t.end = i
	}

	if t.active > t.end {
		spread := t.end - t.start
		t.end = t.active
		t.start = t.active - spread
	}
}

// SetTabs sets available tabs.
func (t *Tab) SetTabs(tabs []string) {
	t.items = tabs
	t.updateRange()
}

// SetActive sets active tab by index.
func (t *Tab) SetActive(i int) {
	t.active = i
	t.updateRange()
}

// Active return active tab index.
func (t Tab) Active() int {
	return t.active
}

// Next changes tab index to next.
func (t *Tab) Next() {
	if t.active == t.end {
		if t.active == len(t.items)-1 {
			return
		}

		if len(t.items) > t.end {
			t.start += 1
			t.end += 1
			t.active++
		}
	} else {
		t.active++
	}
}

// Previous changes tab index to previous.
func (t *Tab) Previous() {
	if t.active == t.start {
		if t.start > 0 {
			t.start--
			t.end--
			t.active--
		}
	} else {
		t.active--
	}
}

// SetWidth sets width.
func (t *Tab) SetWidth(w int) {
	t.width = w
	t.updateRange()
}
