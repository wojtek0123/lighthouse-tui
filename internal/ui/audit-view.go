package ui

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/wojtek0123/lighthouse-tui/internal/report"
	"github.com/wojtek0123/lighthouse-tui/internal/report/details"
	"github.com/wojtek0123/lighthouse-tui/internal/ui/styles"
)

type auditViewKeyMap struct {
	Up         key.Binding
	Down       key.Binding
	Fullscreen key.Binding
	Back       key.Binding
}

func (k auditViewKeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Up, k.Down, k.Fullscreen, k.Back}
}

func (k auditViewKeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Up, k.Down, k.Fullscreen, k.Back},
	}
}

var auditViewKeys = auditViewKeyMap{
	Up: key.NewBinding(
		key.WithKeys("up", "k"),
		key.WithHelp("↑/k", "move up"),
	),
	Down: key.NewBinding(
		key.WithKeys("down", "j"),
		key.WithHelp("↓/j", "move down"),
	),
	Fullscreen: key.NewBinding(
		key.WithKeys("f"),
		key.WithHelp("f", "toggle fullscreen"),
	),
	Back: key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("esc", "back"),
	),
}

// FullscreenMsg is a Bubble Tea message dispatched when fullscreen mode has changed.
type FullscreenMsg struct {
	State bool
}

// AuditDetailsClosedMsg is a Bubble Tea message dispatched when audit details has closed.
type AuditDetailsClosedMsg struct{}

const (
	tableView int = iota
	viewportView
	stringView
)

// AuditView represents audit details state.
type AuditView struct {
	audit    *report.Audit
	viewType int

	fullscreen bool

	table    table.Model
	viewport viewport.Model
	text     string

	help help.Model

	width, height, detailsHeight int
}

// NewAuditView creates new instance of audit details view.
func NewAuditView() *AuditView {
	s := table.DefaultStyles()
	s.Header = s.Header.Foreground(styles.Text)
	s.Selected = s.Selected.
		Foreground(styles.Text).
		Background(styles.SurfaceAccent).
		Bold(false)

	vp := viewport.New()
	vp.LeftGutterFunc = func(info viewport.GutterContext) string {
		if info.Soft {
			return "     │ "
		}
		if info.Index >= info.TotalLines {
			return "   ~ │ "
		}
		return fmt.Sprintf("%3d │ ", info.Index+1)
	}

	return &AuditView{
		table:      table.New(table.WithFocused(true), table.WithStyles(s)),
		viewport:   vp,
		fullscreen: false,
		help:       help.New(),
	}
}

// Update updates audit details view state.
func (v *AuditView) Update(msg tea.Msg) (*AuditView, tea.Cmd) {
	var cmd tea.Cmd
	cmds := make([]tea.Cmd, 0, 2)

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "f":
			v.fullscreen = !v.fullscreen
			v.updateDetailsSpace()
			return v, func() tea.Msg { return FullscreenMsg{State: v.Fullscreen()} }
		case escKey:
			v.fullscreen = false
			v.updateDetailsSpace()
			return v, func() tea.Msg {
				return AuditDetailsClosedMsg{}
			}
		}
	case ChangedAuditMsg:
		v.SetAudit(msg.Audit)
		return v, nil
	}

	v.table, cmd = v.table.Update(msg)
	cmds = append(cmds, cmd)
	v.viewport, cmd = v.viewport.Update(msg)
	cmds = append(cmds, cmd)

	return v, tea.Batch(cmds...)
}

// View renders audit details layout.
func (v AuditView) View() string {
	if v.audit == nil {
		return "Not selected any details"
	}

	summary := v.renderSummary()
	content := ""

	switch v.viewType {
	case tableView:
		if len(v.table.Rows()) == 0 {
			content = lipgloss.Place(v.width, v.detailsHeight, lipgloss.Center, lipgloss.Center, styles.MutedMessageStyles.Render("No items to show"))
		} else {
			content = v.table.View()
		}
	case viewportView:
		content = v.viewport.View()
	default:
		content = v.text
	}

	return lipgloss.JoinVertical(lipgloss.Left, summary, content)
}

// Help returns audit view help view of audit view keybinds.
func (v AuditView) Help() string {
	return v.help.View(auditViewKeys)
}

// HasAudit returns whether audit is assigned.
func (v AuditView) HasAudit() bool {
	return v.audit != nil
}

// Fullscreen returns fullscreen field value.
func (v AuditView) Fullscreen() bool {
	return v.fullscreen
}

// SetFullscreen sets fullscreen.
func (v *AuditView) SetFullscreen(f bool) {
	v.fullscreen = f
}

// SetAudit selects report audit and render audit details.
func (v *AuditView) SetAudit(a report.Audit) {
	v.audit = &a
	v.renderDetails(a.Details)
	v.table.SetCursor(0)
	v.viewport.SetXOffset(0)
	v.viewport.SetYOffset(0)

	v.updateDetailsSpace()
}

func (v *AuditView) updateDetailsSpace() {
	summaryH := lipgloss.Height(v.renderSummary())

	v.detailsHeight = v.height - summaryH
	v.viewport.SetHeight(v.detailsHeight)
	v.table.SetHeight(v.detailsHeight)
}

// SetSize sets audit details view width and height.
func (v *AuditView) SetSize(w, h int) {
	v.SetWidth(w)

	v.height = h
	v.updateDetailsSpace()
}

// SetHeight sets audit details view height.
func (v *AuditView) SetHeight(h int) {
	v.height = h
	v.updateDetailsSpace()
}

// SetWidth sets audit details view width.
func (v *AuditView) SetWidth(w int) {
	v.width = w

	v.help.SetWidth(w)
	v.viewport.SetWidth(w)
	v.table.SetWidth(w)

	if v.audit != nil {
		v.renderDetails(v.audit.Details)
	}
}

func (v *AuditView) renderDetails(dd details.Details) {
	switch d := dd.(type) {
	case nil:

		v.text = lipgloss.Place(v.width, v.detailsHeight, lipgloss.Center, lipgloss.Center, styles.MutedMessageStyles.Render("No details to display"))
		v.viewType = stringView
	case *details.Table:
		v.renderTable(d)
		v.viewType = tableView
	default:
		v.renderUnknownType(d)
		v.viewType = viewportView
	}
}

func (v *AuditView) renderTable(t *details.Table) {
	if t == nil {
		return
	}
	v.table.SetRows(nil)
	v.table.SetColumns(nil)

	if len(t.Items) == 0 {
		return
	}

	headers := make([]table.Column, 0, len(t.Headings))
	cells := make([][]string, len(t.Items))
	rows := []table.Row{}

	for i := range cells {
		cells[i] = make([]string, len(t.Headings))
	}

	colWidth := v.width / len(t.Headings)

	for i, h := range t.Headings {
		headers = append(headers, table.Column{Title: h.Label, Width: colWidth})

		for j, item := range t.Items {
			if h.Key == nil {
				continue
			}

			cells[j][i] = formatCell(item.Values[*h.Key], h.ValueType)
		}
	}

	for _, cell := range cells {
		rows = append(rows, cell)
	}

	v.table.SetColumns(headers)
	v.table.SetRows(rows)
}

func (v *AuditView) renderUnknownType(d details.Details) {
	output, err := json.MarshalIndent(d, "", "    ")
	if err != nil {
		v.viewport.SetContent(fmt.Sprintf("Not supported details type %v", d))
		return
	}

	v.viewport.SetContent(string(output))
	// footer := fmt.Sprintf("%3.f%% • ↑/↓ scroll • q quit", p.viewport.ScrollPercent()*100)
}

const titleText = "Title"

var auditDetailsFieldsOrder = map[string]int{
	titleText:         0,
	"ID":              1,
	"Description":     2,
	"Score":           3,
	"Numeric value":   4,
	"Unit":            5,
	"Metric savings":  6,
	"Scoring options": 7,
	"Guidance level":  9,
	"Explanation":     10,
}

func (v AuditView) renderSummary() string {
	if v.audit == nil {
		return ""
	}

	summary := map[string]string{
		titleText:     v.audit.Title,
		"ID":          v.audit.ID,
		"Description": v.audit.Description,
	}

	if v.audit.Score != nil {
		summary["Score"] = strconv.FormatFloat(*v.audit.Score, 'f', -1, 64)
	}

	if v.audit.NumericValue != nil {
		summary["Numeric value"] = strconv.FormatFloat(*v.audit.NumericValue, 'f', -1, 64)
	}

	if v.audit.Unit != nil {
		summary["Unit"] = *v.audit.Unit
	}

	if v.audit.MetricSavings != nil {
		b := strings.Builder{}
		metricSavings := *v.audit.MetricSavings

		for i, key := range slices.Sorted(maps.Keys(metricSavings)) {
			if i > 0 {
				b.WriteString("\n")
			}
			fmt.Fprintf(&b, "%s: %f", key, metricSavings[key])
		}

		summary["Metric savings"] = b.String()
	}

	if v.audit.ScoringOptions != nil {
		b := strings.Builder{}
		fmt.Fprintf(&b, "p10: %f\n", v.audit.ScoringOptions.P10)
		fmt.Fprintf(&b, "median: %f", v.audit.ScoringOptions.Median)
		summary["Scoring options"] = b.String()
	}

	if v.audit.Explanation != nil {
		summary["Explanation"] = *v.audit.Explanation
	}

	if v.audit.GuidanceLevel != nil {
		summary["Guidance level"] = strconv.Itoa(*v.audit.GuidanceLevel)
	}

	labels := slices.Collect(maps.Keys(summary))
	slices.SortFunc(labels, func(a, b string) int {
		return cmp.Compare(auditDetailsFieldsOrder[a], auditDetailsFieldsOrder[b])
	})

	maxWidth := maxLabelWidth(labels)

	rows := make([]string, 0, len(labels))

	for _, l := range labels {
		rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Left, styles.LabelStyles.Width(maxWidth).Render(l), metricValueStyle.Width(v.width-maxWidth).Render(summary[l])))
	}

	return lipgloss.NewStyle().Border(lipgloss.NormalBorder(), false, false, true).BorderForeground(styles.TextMuted).Render(lipgloss.JoinVertical(lipgloss.Top, rows...))
}

func formatCell(v details.ItemValue, vt details.ItemValueType) string {
	switch c := v.(type) {
	case nil:
		return ""
	case string:
		return c
	case float64:
		if vt == details.ItemValueBytes {
			return fmt.Sprintf("%.1f KiB", c/1024)
		}
		if vt == details.ItemValueMs || vt == details.ItemValueTimespanMs {
			return fmt.Sprintf("%.0f ms", c)
		}
		return strconv.FormatFloat(c, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(c)
	case details.URLValue:
		return c.Value
	case details.LinkValue:
		return c.Text
	case details.CodeValue:
		return c.Value
	case details.TextValue:
		return c.Value
	case details.NodeValue:
		return c.Selector
	case details.SourceLocationValue:
		return fmt.Sprintf("%s:%d:%d", c.URL, c.Line+1, c.Column+1) // zero-indexed in source
	case details.NumericValue:
		return strconv.FormatFloat(c.Value, 'f', -1, 64)
	default:
		return fmt.Sprintf("%v", c)
	}
}
