package components

import (
	"math"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

var (
	highlightRowStyle = lipgloss.NewStyle().Background(lipgloss.Black)
	cellStyle         = lipgloss.NewStyle().Padding(0, 1)
)

const (
	arrowRight = "→"
	arrowDown  = "↓"
)

// TableChildRow reprensents table child row with value per column.
type TableChildRow struct {
	ID     string
	Values []string
}

// TableRow reprensents table parent row with expandable children.
type TableRow struct {
	ID       string
	Values   []string
	Children []TableChildRow
}

// TableHeader reprensents table column header.
type TableHeader struct {
	Title string
	Width int
}

type flatRow struct {
	parentIdx int
	isChild   bool
	parent    *TableRow
	child     TableChildRow
}

// ExpandableTable reprensents table model.
type ExpandableTable struct {
	headers []TableHeader

	rows     []*TableRow
	flatten  []flatRow
	visible  []*flatRow
	expanded map[string]bool

	cursor        int
	width, height int

	start, end, mid int
}

// NewExpandableTable creates new table instance.
func NewExpandableTable() *ExpandableTable {
	return &ExpandableTable{
		headers:  []TableHeader{},
		rows:     []*TableRow{},
		expanded: map[string]bool{},
		cursor:   0,
		width:    20,
		height:   20,
		start:    0,
		end:      20,
		mid:      10,
	}
}

// Update keeps up-to-date table state.
func (t *ExpandableTable) Update(msg tea.Msg) (*ExpandableTable, tea.Cmd) {
	//nolint:gocritic //gocritic:singleCaseSwitch
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "space":
			t.Toggle(t.cursor)
		case "j", "down":
			t.MoveUp()
		case "k", "up":
			t.MoveDown()
		case "G":
			t.MoveBottom()
		case "g":
			t.MoveTop()
		}
	}

	var cmd tea.Cmd

	return t, cmd
}

// View renders table layout.
func (t ExpandableTable) View() string {
	rows := make([]string, 0, min(t.height, len(t.visible)))

	for i := t.start; i < t.end; i++ {
		rows = append(rows, t.renderRowAt(i))
	}

	body := lipgloss.JoinVertical(lipgloss.Top, rows...)

	return lipgloss.JoinVertical(lipgloss.Top, t.renderHeaders(), body)
}

func (t ExpandableTable) renderHeaders() string {
	headers := make([]string, 1, len(t.headers))

	headers[0] = cellStyle.Render(" ")

	for _, h := range t.headers {
		headers = append(headers, cellStyle.Width(h.Width).Height(1).Padding(0, 1).Render(h.Title))
	}

	return lipgloss.JoinHorizontal(lipgloss.Left, headers...)
}

func (t ExpandableTable) renderRowAt(i int) string {
	r := *t.visible[i]

	var row string
	if r.isChild {
		row = t.renderChildRow(r)
	} else {
		row = t.renderRow(r)
	}

	if i == t.cursor {
		row = highlightRowStyle.Render(row)
	}
	return row
}

func (t ExpandableTable) renderRow(row flatRow) string {
	widths := t.headerWidths()
	cells := make([]string, 1, len(t.headers)+1)

	icon := arrowRight

	if t.expanded[row.parent.ID] {
		icon = arrowDown
	}

	cells[0] = cellStyle.Render(icon)

	values := padSlice(row.parent.Values, len(t.headers))

	for i, cell := range values {
		w := widths[i]
		cells = append(cells, cellStyle.Width(w).Render(ansi.Truncate(cell, w, "…")))
	}

	return lipgloss.JoinHorizontal(lipgloss.Left, cells...)
}

func (t ExpandableTable) renderChildRow(row flatRow) string {
	widths := t.headerWidths()
	cells := make([]string, 1, len(t.headers)+1)

	cells[0] = lipgloss.NewStyle().Padding(0, 1).Render(" ")

	for i, cell := range row.child.Values {
		w := widths[i]
		cells = append(cells, cellStyle.Width(w).Render(ansi.Truncate(cell, w, "…")))
	}

	return lipgloss.JoinHorizontal(lipgloss.Left, cells...)
}

func (t ExpandableTable) headerWidths() []int {
	widths := make([]int, 0, len(t.headers))

	for _, h := range t.headers {
		widths = append(widths, h.Width)
	}

	return widths
}

// SetHeaders sets column headers in the table.
func (t *ExpandableTable) SetHeaders(h []TableHeader) {
	t.headers = h
}

// SetRows sets available rows in the table.
func (t *ExpandableTable) SetRows(r []TableRow) {
	t.rows = make([]*TableRow, 0, len(r))

	for _, row := range r {
		_, ok := t.expanded[row.ID]

		if !ok {
			t.expanded[row.ID] = false
		}

		t.rows = append(t.rows, &row)
	}

	t.flattenRows()
}

// Toggle expands/collapses parent row.
func (t *ExpandableTable) Toggle(i int) {
	r := t.visible[i]

	if r.isChild {
		return
	}

	t.expanded[r.parent.ID] = !t.expanded[r.parent.ID]
	t.UpdateVisible()
}

// SelectedRowId returns the id of selected row and if it is a parent row or not.
func (t *ExpandableTable) SelectedRowID() (string, bool) {
	if t.cursor < 0 || t.cursor >= len(t.visible) {
		return "", false
	}

	r := t.visible[t.cursor]

	if r.isChild {
		return r.child.ID, false
	}

	return r.parent.ID, true
}

// SetWidth sets width of the table.
func (t *ExpandableTable) SetWidth(w int) {
	t.width = w
}

// SetHeight sets height of the table.
func (t *ExpandableTable) SetHeight(h int) {
	header := 1

	t.height = h - header
	t.mid = int(math.Round(float64(h-header) / 2))
	t.UpdateVisible()
}

// MoveUp increase position of cursor by 1.
func (t *ExpandableTable) MoveUp() {
	if t.cursor == len(t.visible)-1 {
		return
	}

	t.cursor++
	t.UpdateViewport()
}

// MoveDown decrease position of cursor by 1.
func (t *ExpandableTable) MoveDown() {
	if t.cursor == 0 {
		return
	}

	t.cursor--
	t.UpdateVisible()
}

// MoveTop sets cursor position to 0.
func (t *ExpandableTable) MoveTop() {
	t.cursor = 0
	t.UpdateVisible()
}

// MoveBottom sets cursor position to last visible row.
func (t *ExpandableTable) MoveBottom() {
	t.cursor = len(t.visible) - 1
	t.UpdateVisible()
}

func (t *ExpandableTable) flattenRows() {
	n := len(t.rows)
	for _, r := range t.rows {
		n += len(r.Children)
	}

	flatten := make([]flatRow, 0, n)
	for i, r := range t.rows {
		flatten = append(flatten, flatRow{parentIdx: i, parent: r, isChild: false})
		for _, c := range r.Children {
			flatten = append(flatten, flatRow{parentIdx: i, parent: r, child: c, isChild: true})
		}
	}

	t.flatten = flatten
	t.UpdateVisible()
}

// UpdateVisible updates visible rows.
func (t *ExpandableTable) UpdateVisible() {
	t.visible = make([]*flatRow, 0, len(t.flatten))
	for _, f := range t.flatten {
		if !f.isChild || t.expanded[f.parent.ID] {
			t.visible = append(t.visible, &f)
		}
	}

	t.UpdateViewport()
}

// UpdateViewport updates range of visible rows.
func (t *ExpandableTable) UpdateViewport() {
	count := len(t.visible)
	t.cursor = clamp(t.cursor, 0, count)

	switch {
	case t.cursor >= t.mid && t.cursor <= count-t.mid:
		diff := t.cursor - t.mid
		t.start = clamp(diff, 0, t.cursor)
		t.end = min(count, t.height+diff)
	case t.cursor > count-t.mid && t.height < count:
		t.start = count - t.height
		t.end = count
	default:
		t.start = clamp(t.cursor-t.mid, 0, t.cursor)
		t.end = clamp(t.cursor+t.mid, min(t.height, count), count)
	}

	if t.end > count {
		t.end = count
	}
}

// // InsertRow inserts row to table.
// func (t *ExpandableTable) InsertRow(row TableRow) {
// 	t.rows = append(t.rows, &row)
// 	t.flattenRows()
// }
//
// // InsertChildRow inserts child to row in table.
// func (t *ExpandableTable) InsertChildRow(rowID string, childRow TableChildRow) {
// 	i := slices.IndexFunc(t.rows, func(row *TableRow) bool {
// 		return rowID == row.ID
// 	})
//
// 	t.rows[i].Children = append(t.rows[i].Children, childRow)
// 	t.flattenRows()
// }

func (t ExpandableTable) Cursor() int {
	return t.cursor
}

// func (t *ExpandableTable) DeleteRow() {
// 	r := t.visible[t.cursor]
//
// 	if r.isChild {
// 		r.parent.Children = slices.DeleteFunc(r.parent.Children, func(child TableChildRow) bool {
// 			return child.ID == r.child.ID
// 		})
//
// 		t.flatten = slices.DeleteFunc(t.flatten, func(row flatRow) bool {
// 			return row.child.ID == r.child.ID
// 		})
// 	}
//
// 	t.UpdateVisible()
// 	t.SetCursor(t.cursor - 1)
// }

func (t *ExpandableTable) SetCursor(i int) {
	t.cursor = clamp(i, 0, len(t.visible)-1)
	t.UpdateViewport()
}

func clamp(v, low, high int) int {
	return min(max(v, low), high)
}

func padSlice(s []string, targetLen int) []string {
	for len(s) < targetLen {
		s = append(s, "")
	}
	return s
}
