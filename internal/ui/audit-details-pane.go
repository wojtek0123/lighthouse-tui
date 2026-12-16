package ui

import (
	"fmt"
	"log"
	"strconv"

	"charm.land/bubbles/v2/table"
	"github.com/wojtek0123/lighthouse-tui/internal/report/details"
	"github.com/wojtek0123/lighthouse-tui/internal/ui/components"
)

type AuditDetailsPane struct {
	table           table.Model
	expandableTable *components.ExpandableTable
}

// type Details string

func NewAuditDetailsPane() *AuditDetailsPane {
	return &AuditDetailsPane{
		expandableTable: components.NewExpandableTable(),
		table:           table.New(table.WithHeight(10), table.WithFocused(true), table.WithWidth(100)),
	}
}

func (p *AuditDetailsPane) renderDetails(dd details.Details, width int) {
	switch d := dd.(type) {
	case nil:
		log.Print(d)
	case *details.Table:
		p.renderTable(d)
		// log.Printf("table type %v", dd)
		// return renderTable(d)
	}
}

func (p *AuditDetailsPane) renderTable(t *details.Table) {
	if t == nil {
		return
	}

	// rows := []table.Row{}
	headers := make([]table.Column, 0, len(t.Headings))

	p.table.SetRows(nil)
	rows := []table.Row{}

	// cells := [][]string{}

	cells := make([][]string, len(t.Items))
	for i := range cells {
		cells[i] = make([]string, len(t.Headings))
	}

	for i, h := range t.Headings {
		headers = append(headers, table.Column{Title: h.Label, Width: 10})
		// col := make([]string, len(t.Items))
		// cells = append(cells, []string{})

		for j, item := range t.Items {
			if h.Key == nil {
				continue
			}

			cells[j][i] = formatCell(item.Values[*h.Key], h.ValueType)
		}

		// rows = append(rows, row)
	}

	for i := 0; i < len(cells); i++ {
		rows = append(rows, cells[i])
	}

	// for i, col := range cols {
	//
	// }

	// log.Printf("headers %v", headers)
	log.Printf("rows %v", rows)

	p.table.SetColumns(headers)
	p.table.SetRows(rows)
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

// Item value is based on heading key.
// func renderTable(headings []report.AuditDetailsTableHeading, items []report.AuditDetailsTableItem, width int) string {
// 	// rows, cols
// 	cells := [][]string{}
// 	// rows := make([]components.TableRow, 0, len(items))
//
// 	for i, h := range headings {
// 		// columns = append(columns, components.TableHeader{Title: h.Label, Width: 30})
// 		cells[0][i] = h.Label
//
// 		cells = append(cells)
//
// 		for j, r := range items {
// 			if h.ValueType == report.UrlItemValueType {
// 				// r.(report.AuditDetailsItemV)
//
// 				item, ok := r[h.Key]
//
// 				if !ok {
//
// 				}
//
// 				v, ok := item.(report.UrlValue)
//
// 				if !ok {
//
// 				}
//
// 				cells[j][i] = v.Value
// 			}
//
// 		}
//
// 		// rows = append(rows, components.TableRow{
// 		// 	ID: ,
// 		// })
// 	}
//
// 	log.Printf("cells %v", cells)
//
// 	return ""
// }
