package ui

import (
	"encoding/json"
	"fmt"
	"strconv"

	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/wojtek0123/lighthouse-tui/internal/report"
	"github.com/wojtek0123/lighthouse-tui/internal/report/details"
	"github.com/wojtek0123/lighthouse-tui/internal/ui/components"
)

type AuditDetailsClosedMsg struct{}

const (
	TableView int = iota
	ViewportView
	StringView
)

type AuditDetailsView struct {
	audit    *report.Audit
	viewType int

	fullscreen bool

	table           table.Model
	viewport        viewport.Model
	expandableTable *components.ExpandableTable
	text            string

	width, height int
}

func NewAuditDetailsPane() *AuditDetailsView {
	s := table.DefaultStyles()
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("240")).
		Background(lipgloss.Black).
		Bold(false)

	vp := viewport.New()
	vp.LeftGutterFunc = func(info viewport.GutterContext) string {
		if info.Soft {
			return "     │ "
		}
		if info.Index >= info.TotalLines {
			return "   ~ │ "
		}
		return fmt.Sprintf("%4d │ ", info.Index+1)
	}

	return &AuditDetailsView{
		expandableTable: components.NewExpandableTable(),
		table:           table.New(table.WithHeight(10), table.WithWidth(100), table.WithFocused(true), table.WithStyles(s)),
		viewport:        vp,
		fullscreen:      false,
	}
}

func (p *AuditDetailsView) Update(msg tea.Msg) (*AuditDetailsView, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "f":
			p.fullscreen = !p.fullscreen
			return p, nil
		case "esc":
			p.fullscreen = false

			return p, func() tea.Msg {
				return AuditDetailsClosedMsg{}
			}
		}
	}

	p.table, cmd = p.table.Update(msg)
	cmds = append(cmds, cmd)
	p.viewport, cmd = p.viewport.Update(msg)
	cmds = append(cmds, cmd)

	return p, tea.Batch(cmds...)
}

func (p AuditDetailsView) View() string {
	if p.audit == nil {
		return "Not selected any details"
	}

	switch p.viewType {
	case TableView:
		if len(p.table.Rows()) == 0 {
			return lipgloss.PlaceHorizontal(p.width, lipgloss.Center, lipgloss.NewStyle().PaddingTop(2).Foreground(lipgloss.BrightBlack).Render("No items to show"))
		}

		return p.table.View()
	case ViewportView:
		return p.viewport.View()
	default:
		return p.text
	}
}

func (v AuditDetailsView) HasAudit() bool {
	return v.audit != nil
}

func (v AuditDetailsView) Fullscreen() bool {
	return v.fullscreen
}

func (v *AuditDetailsView) SetFullscreen(f bool) {
	v.fullscreen = f
}

func (p *AuditDetailsView) SelectAudit(a *report.Audit) {
	p.audit = a
	p.renderDetails(a.Details)
}

func (p *AuditDetailsView) SetFocus(f bool) {
	if p.viewType == TableView {
		p.table.Focus()
	} else {
		p.table.Blur()
	}
}

func (p *AuditDetailsView) SetSize(w, h int) {
	p.SetWidth(w)

	p.height = h
	p.viewport.SetHeight(h)
	p.table.SetHeight(h)

}

func (p *AuditDetailsView) SetWidth(w int) {
	p.width = w

	p.viewport.SetWidth(w)
	p.table.SetWidth(w)

	if p.audit != nil {
		p.renderDetails(p.audit.Details)
	}
}

func (p *AuditDetailsView) renderDetails(dd details.Details) {
	switch d := dd.(type) {
	case nil:
		p.text = lipgloss.NewStyle().Foreground(lipgloss.BrightBlack).Render("No details to display")
		p.viewType = StringView
	case *details.Table:
		p.renderTable(d)
		p.viewType = TableView
	default:
		p.renderUnknownType(d)
		p.viewType = ViewportView
	}
}

func (p *AuditDetailsView) renderTable(t *details.Table) {
	if t == nil {
		return
	}
	p.table.SetRows(nil)
	p.table.SetColumns(nil)

	if len(t.Items) == 0 {
		return
	}

	headers := make([]table.Column, 0, len(t.Headings))

	rows := []table.Row{}

	cells := make([][]string, len(t.Items))

	for i := range cells {
		cells[i] = make([]string, len(t.Headings))
	}

	colWidth := p.width / len(t.Headings)

	for i, h := range t.Headings {
		headers = append(headers, table.Column{Title: h.Label, Width: colWidth})

		for j, item := range t.Items {
			if h.Key == nil {
				continue
			}

			cells[j][i] = formatCell(item.Values[*h.Key], h.ValueType)
		}
	}

	for i := 0; i < len(cells); i++ {
		rows = append(rows, cells[i])
	}

	p.table.SetColumns(headers)
	p.table.SetRows(rows)
}

func (p *AuditDetailsView) renderUnknownType(d details.Details) {
	output, err := json.MarshalIndent(d, "", "    ")
	if err != nil {
		p.viewport.SetContent(fmt.Sprintf("Not supported details type %v", d))
		return
	}

	p.viewport.SetContent(string(output))
	// footer := fmt.Sprintf("%3.f%% • ↑/↓ scroll • q quit", p.viewport.ScrollPercent()*100)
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
		if vt == details.ItemValueMs {
			return fmt.Sprintf("%.0f ms", c)
		}
		return strconv.FormatFloat(c, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(c)
	case details.UrlValue:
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
