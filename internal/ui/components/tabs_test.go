package components

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

func newTestTabs(t *testing.T) (*Tab, []string) {
	t.Helper()

	tab := NewTabs()
	tabs := []string{
		"Components",   // width: 13
		"Dashboards",   // width: 13
		"Store",        // width: 8
		"Improvements", // width: 14
	} // total width: 48
	tab.SetTabs(tabs)

	return tab, tabs
}

func assertRangeEqual(t *testing.T, startWant, startGot, endWant, endGot int) {
	t.Helper()

	if startWant != startGot {
		t.Fatalf("expected range start to be %d, but got %d", startWant, startGot)
	}

	if endWant != endGot {
		t.Fatalf("expected range end to be %d, but got %d", endWant, endGot)
	}
}

func TestTab_updateRange(t *testing.T) {
	t.Run("adjusts to small width", func(t *testing.T) {
		tab, _ := newTestTabs(t)

		tab.SetWidth(27)

		assertRangeEqual(t, 0, tab.start, 1, tab.end)
	})

	t.Run("shows all tabs", func(t *testing.T) {
		tab, tabs := newTestTabs(t)

		tab.SetWidth(100)

		assertRangeEqual(t, 0, tab.start, len(tabs)-1, tab.end)
	})

	t.Run("updates range", func(t *testing.T) {
		tab, _ := newTestTabs(t)

		tab.SetWidth(27)

		tab.Previous()
		// no tab change
		assertRangeEqual(t, 0, tab.start, 1, tab.end)

		tab.Next()

		// focused visible tab, no range change
		// focused Dashboards
		assertRangeEqual(t, 0, tab.start, 1, tab.end)

		tab.Next()
		// focused Store
		assertRangeEqual(t, 1, tab.start, 2, tab.end)

		tab.Next()
		tab.Next()
		tab.Next()
		// focused Improvements
		// no tab overlap
		assertRangeEqual(t, 2, tab.start, 3, tab.end)
	})

	t.Run("adjusts range when set active", func(t *testing.T) {
		tab, tabs := newTestTabs(t)
		last := len(tabs) - 1

		tab.SetWidth(27)

		tab.SetActive(last)
		assertRangeEqual(t, 2, tab.start, last, tab.end)

		tab.SetActive(1)
		assertRangeEqual(t, 0, tab.start, 1, tab.end)

		tab.SetActive(0)
		assertRangeEqual(t, 0, tab.start, 1, tab.end)
	})

	t.Run("adjusts to different widths", func(t *testing.T) {
		tab, tabs := newTestTabs(t)

		tab.SetWidth(100)
		assertRangeEqual(t, 0, tab.start, len(tabs)-1, tab.end)

		tab.SetWidth(11)
		assertRangeEqual(t, 0, tab.start, 0, tab.end)

		tab.SetWidth(4)
		assertRangeEqual(t, 0, tab.start, 0, tab.end)

		tab.SetWidth(27)
		assertRangeEqual(t, 0, tab.start, 1, tab.end)
	})
}

func TestTab_view(t *testing.T) {
	t.Run("enough space for all tabs", func(t *testing.T) {
		tab, _ := newTestTabs(t)

		tab.SetWidth(100)

		v := tab.View()
		if strings.Contains(v, leftArrowIcon) || strings.Contains(v, rightArrowIcon) {
			t.Fatalf("expected no wrapping icon but got at least one")
		}
		if w := lipgloss.Width(v); w != 48 {
			t.Fatalf("expected view length to be 48, but got %d", w)
		}
	})

	t.Run("not enough space for all tabs", func(t *testing.T) {
		tab, tabs := newTestTabs(t)

		last := len(tabs) - 1
		tab.SetWidth(27)

		v := tab.View()
		if !strings.Contains(v, rightArrowIcon) {
			t.Fatalf("expected right arrow, but do not got one")
		}
		if strings.Contains(v, leftArrowIcon) {
			t.Fatalf("not expected left arrow, but  got one")
		}
		if w := lipgloss.Width(v); w != 27 {
			t.Fatalf("expected view length to be 27, but got %d", w)
		}

		tab.SetActive(last)
		if tab.active != last {
			t.Fatalf("expected active at index %d, but got at %d", last, tab.active)
		}
		v = tab.View()

		if !strings.Contains(v, leftArrowIcon) {
			t.Fatalf("expected left arrow, but do not got one")
		}
		if strings.Contains(v, rightArrowIcon) {
			t.Fatalf("not expected right arrow, but  got one")
		}
		if w := lipgloss.Width(v); w != 24 {
			t.Fatalf("expected view length to be 24, but got %d", w)
		}
	})

	t.Run("highlights active tab", func(t *testing.T) {
		tab, tabs := newTestTabs(t)

		want := activeTabStyle.Render(tabs[tab.active])
		got := tab.View()

		if !strings.Contains(got, want) {
			t.Fatalf("expected %q in view, got %q", want, got)
		}

		tab.SetActive(2)
		if tab.active != 2 {
			t.Fatalf("expected active at index %d, but got at %d", 2, tab.active)
		}

		want = activeTabStyle.Render(tabs[tab.active])
		got = tab.View()

		if !strings.Contains(got, want) {
			t.Fatalf("expected %q in view, got %q", want, got)
		}
	})
}
