// Package details is a Go port of Lighthouse's `Details` TypeScript types.
//
// English only: the TS `IcuMessage | string` union is simplified to a plain string.
//
// TypeScript unions are modelled as Go interfaces with a "type" discriminator.
// Use UnmarshalDetails to decode a top-level Details value from JSON.
package details

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// ---------------------------------------------------------------------------
// External types (imported in the TS source from treemap.js)
// ---------------------------------------------------------------------------

// TreemapNode mirrors Treemap.Node from treemap.js.
type TreemapNode struct {
	Name                           string        `json:"name"`
	ResourceBytes                  float64       `json:"resourceBytes"`
	UnusedBytes                    *float64      `json:"unusedBytes,omitempty"`
	DuplicatedNormalizedModuleName string        `json:"duplicatedNormalizedModuleName,omitempty"`
	Children                       []TreemapNode `json:"children,omitempty"`
}

// ---------------------------------------------------------------------------
// Details union
// ---------------------------------------------------------------------------

// Details is the union of all top-level details types:
// CriticalRequestChain | NetworkTree | DebugData | TreemapData | Filmstrip |
// List | Opportunity | Screenshot | Checklist | Table.
type Details interface{ IsDetails() }

// ListableDetail is the union
// Table | Checklist | NetworkTree | NodeValue | TextValue | DebugData.
type ListableDetail interface {
	Details
	isListable()
}

// ListItem is the union ListSectionItem | ListableDetail.
type ListItem interface{ isListItem() }

// BaseDetails holds common properties for all details types.
type BaseDetails struct {
	// Additional debug or meta information in the LHR.
	DebugData *DebugData `json:"debugData,omitempty"`
}

// UnmarshalDetails decodes a Details value, dispatching on its "type" field.
func UnmarshalDetails(data []byte) (Details, error) {
	var probe struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return nil, err
	}
	switch probe.Type {
	case "network-tree":
		var v NetworkTree
		return decodeInto(data, &v, &v)
	case "criticalrequestchain":
		var v CriticalRequestChain
		return decodeInto(data, &v, &v)
	case "filmstrip":
		var v Filmstrip
		return decodeInto(data, &v, &v)
	case "list":
		var v List
		return decodeInto(data, &v, &v)
	case "opportunity":
		var v Opportunity
		return decodeInto(data, &v, &v)
	case "screenshot":
		var v Screenshot
		return decodeInto(data, &v, &v)
	case "checklist":
		var v Checklist
		return decodeInto(data, &v, &v)
	case "table":
		var v Table
		return decodeInto(data, &v, &v)
	case "treemap-data":
		var v TreemapData
		return decodeInto(data, &v, &v)
	case "debugdata":
		var v DebugData
		return decodeInto(data, &v, &v)
	default:
		return nil, fmt.Errorf("details: unknown type %q", probe.Type)
	}
}

func decodeInto(data []byte, target any, out Details) (Details, error) {
	if err := json.Unmarshal(data, target); err != nil {
		return nil, err
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// Network trees
// ---------------------------------------------------------------------------

// NetworkNode maps an id to a network request node.
type NetworkNode map[string]NetworkNodeEntry

type NetworkNodeEntry struct {
	URL string `json:"url"`
	// In ms.
	NavStartToEndTime float64     `json:"navStartToEndTime"`
	TransferSize      float64     `json:"transferSize"`
	IsLongest         bool        `json:"isLongest,omitempty"`
	Children          NetworkNode `json:"children,omitempty"`
}

// NetworkTree shows the entire chain duration and timing/size for all requests
// (as opposed to CriticalRequestChain).
type NetworkTree struct {
	BaseDetails
	Type         string `json:"type"` // "network-tree"
	LongestChain struct {
		// In ms.
		Duration float64 `json:"duration"`
	} `json:"longestChain"`
	Chains NetworkNode `json:"chains"`
}

func (NetworkTree) IsDetails()  {}
func (NetworkTree) isListable() {}
func (NetworkTree) isListItem() {}

type CriticalRequestChain struct {
	BaseDetails
	Type         string `json:"type"` // "criticalrequestchain"
	LongestChain struct {
		// In ms.
		Duration     float64 `json:"duration"`
		Length       int     `json:"length"`
		TransferSize float64 `json:"transferSize"`
	} `json:"longestChain"`
	Chains SimpleCriticalRequestNode `json:"chains"`
}

func (CriticalRequestChain) IsDetails() {}

type SimpleCriticalRequestNode map[string]SimpleCriticalRequestNodeEntry

type SimpleCriticalRequestNodeEntry struct {
	Request  CriticalRequest           `json:"request"`
	Children SimpleCriticalRequestNode `json:"children,omitempty"`
}

type CriticalRequest struct {
	URL string `json:"url"`
	// All times in seconds.
	StartTime            float64 `json:"startTime"`
	EndTime              float64 `json:"endTime"`
	ResponseReceivedTime float64 `json:"responseReceivedTime"`
	TransferSize         float64 `json:"transferSize"`
}

// ---------------------------------------------------------------------------
// Filmstrip / Screenshot
// ---------------------------------------------------------------------------

type Filmstrip struct {
	BaseDetails
	Type  string          `json:"type"` // "filmstrip"
	Scale float64         `json:"scale"`
	Items []FilmstripItem `json:"items"`
}

func (Filmstrip) IsDetails() {}

type FilmstripItem struct {
	// Relative time from navigationStart to this frame, in milliseconds.
	Timing float64 `json:"timing"`
	// Raw timestamp of this frame, in microseconds.
	Timestamp float64 `json:"timestamp"`
	// Data URL encoding of this frame.
	Data string `json:"data"`
}

type Screenshot struct {
	BaseDetails
	Type      string  `json:"type"` // "screenshot"
	Timing    float64 `json:"timing"`
	Timestamp float64 `json:"timestamp"`
	Data      string  `json:"data"`
}

func (Screenshot) IsDetails() {}

// ---------------------------------------------------------------------------
// List
// ---------------------------------------------------------------------------

type ListSectionItem struct {
	Type        string         `json:"type"` // "list-section"
	Title       *string        `json:"title,omitempty"`
	Description *string        `json:"description,omitempty"`
	Value       ListableDetail `json:"-"`
}

func (ListSectionItem) isListItem() {}

func (l ListSectionItem) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Type        string         `json:"type"`
		Title       *string        `json:"title,omitempty"`
		Description *string        `json:"description,omitempty"`
		Value       ListableDetail `json:"value"`
	}{"list-section", l.Title, l.Description, l.Value})
}

func (l *ListSectionItem) UnmarshalJSON(b []byte) error {
	var aux struct {
		Type        string          `json:"type"`
		Title       *string         `json:"title"`
		Description *string         `json:"description"`
		Value       json.RawMessage `json:"value"`
	}
	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}
	v, err := unmarshalListable(aux.Value)
	if err != nil {
		return err
	}
	*l = ListSectionItem{Type: aux.Type, Title: aux.Title, Description: aux.Description, Value: v}
	return nil
}

type List struct {
	BaseDetails
	Type  string     `json:"type"` // "list"
	Items []ListItem `json:"items"`
}

func (List) IsDetails() {}

func (l *List) UnmarshalJSON(b []byte) error {
	var aux struct {
		BaseDetails
		Type  string            `json:"type"`
		Items []json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}
	l.BaseDetails, l.Type, l.Items = aux.BaseDetails, aux.Type, nil
	for _, raw := range aux.Items {
		var probe struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(raw, &probe); err != nil {
			return err
		}
		if probe.Type == "list-section" {
			var s ListSectionItem
			if err := json.Unmarshal(raw, &s); err != nil {
				return err
			}
			l.Items = append(l.Items, s)
			continue
		}
		d, err := unmarshalListable(raw)
		if err != nil {
			return err
		}
		item, ok := d.(ListItem)
		if !ok {
			return fmt.Errorf("details: %T cannot be a list item", d)
		}
		l.Items = append(l.Items, item)
	}
	return nil
}

func unmarshalListable(raw []byte) (ListableDetail, error) {
	var probe struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return nil, err
	}
	switch probe.Type {
	case "table":
		var v Table
		return &v, json.Unmarshal(raw, &v)
	case "checklist":
		var v Checklist
		return &v, json.Unmarshal(raw, &v)
	case "network-tree":
		var v NetworkTree
		return &v, json.Unmarshal(raw, &v)
	case "node":
		var v NodeValue
		return &v, json.Unmarshal(raw, &v)
	case "text":
		var v TextValue
		return &v, json.Unmarshal(raw, &v)
	case "debugdata":
		var v DebugData
		return &v, json.Unmarshal(raw, &v)
	default:
		return nil, fmt.Errorf("details: %q is not a listable detail", probe.Type)
	}
}

// ---------------------------------------------------------------------------
// Opportunity / Table
// ---------------------------------------------------------------------------

type Opportunity struct {
	BaseDetails
	Type     string               `json:"type"` // "opportunity"
	Headings []TableColumnHeading `json:"headings"`
	Items    []OpportunityItem    `json:"items"`
	// Columns to sort the items by, during grouping.
	SortedBy []string `json:"sortedBy,omitempty"`
	// True if the table is already grouped by entities.
	IsEntityGrouped bool `json:"isEntityGrouped,omitempty"`
	// Column keys to skip summing.
	SkipSumming []string `json:"skipSumming,omitempty"`
	// Deprecated: alias for metricSavings.LCP; prefer metricSavings.
	OverallSavingsMs *float64 `json:"overallSavingsMs,omitempty"`
	// Total byte savings covered by this audit.
	OverallSavingsBytes *float64 `json:"overallSavingsBytes,omitempty"`
}

func (Opportunity) IsDetails() {}

type Checklist struct {
	BaseDetails
	Type  string                   `json:"type"` // "checklist"
	Items map[string]ChecklistItem `json:"items"`
}

func (Checklist) IsDetails()  {}
func (Checklist) isListable() {}
func (Checklist) isListItem() {}

type ChecklistItem struct {
	Value bool   `json:"value"`
	Label string `json:"label"`
}

type TableSummary struct {
	WastedMs    *float64 `json:"wastedMs,omitempty"`
	WastedBytes *float64 `json:"wastedBytes,omitempty"`
}

type Table struct {
	BaseDetails
	Type     string               `json:"type"` // "table"
	Headings []TableColumnHeading `json:"headings"`
	Items    []TableItem          `json:"items"`
	Summary  *TableSummary        `json:"summary,omitempty"`
	// Columns to sort the items by, during grouping.
	SortedBy []string `json:"sortedBy,omitempty"`
	// True if the table is already grouped by entities.
	IsEntityGrouped bool `json:"isEntityGrouped,omitempty"`
	// Column keys to skip summing.
	SkipSumming []string `json:"skipSumming,omitempty"`
}

func (Table) IsDetails()  {}
func (Table) isListable() {}
func (Table) isListItem() {}

// ItemValueType is the string enum of possible types of values within table items.
type ItemValueType string

const (
	ItemValueBytes          ItemValueType = "bytes"
	ItemValueCode           ItemValueType = "code"
	ItemValueLink           ItemValueType = "link"
	ItemValueMs             ItemValueType = "ms"
	ItemValueMulti          ItemValueType = "multi"
	ItemValueNode           ItemValueType = "node"
	ItemValueSourceLocation ItemValueType = "source-location"
	ItemValueNumeric        ItemValueType = "numeric"
	ItemValueText           ItemValueType = "text"
	ItemValueThumbnail      ItemValueType = "thumbnail"
	ItemValueTimespanMs     ItemValueType = "timespanMs"
	ItemValueURL            ItemValueType = "url"
	ItemValueBaselineStatus ItemValueType = "baseline-status"
)

type SubItemsHeading struct {
	Key         string        `json:"key"`
	ValueType   ItemValueType `json:"valueType,omitempty"`
	DisplayUnit string        `json:"displayUnit,omitempty"`
	Granularity *float64      `json:"granularity,omitempty"`
}

type TableColumnHeading struct {
	// Name of the property within items being described. Nil if SubItemsHeading
	// is defined and the first row in this column should be empty.
	Key *string `json:"key"`
	// Readable text label of the field.
	Label string `json:"label"`
	// Data format of the column of values being described.
	ValueType ItemValueType `json:"valueType"`
	// Optional inner table of values that correspond to this column.
	SubItemsHeading *SubItemsHeading `json:"subItemsHeading,omitempty"`
	DisplayUnit     string           `json:"displayUnit,omitempty"`
	Granularity     *float64         `json:"granularity,omitempty"`
}

// ItemValue is the TS union:
//
//	string | number | boolean | DebugData | NodeValue | SourceLocationValue |
//	LinkValue | UrlValue | CodeValue | NumericValue | TextValue |
//	TableSubItems | BaselineStatusValue
//
// After decoding, the dynamic type is one of: string, float64, bool,
// DebugData, NodeValue, SourceLocationValue, LinkValue, UrlValue, CodeValue,
// NumericValue, TextValue, TableSubItems, BaselineStatusValue.
type ItemValue = any

// TableItem is a table row. Arbitrary column values live in Values.
type TableItem struct {
	DebugData *DebugData
	SubItems  *TableSubItems
	Values    map[string]ItemValue
}

// OpportunityItem is a more specific table row used for opportunity tables.
type OpportunityItem struct {
	TableItem
	URL         string
	WastedBytes *float64
	TotalBytes  *float64
	WastedMs    *float64
}

func (t TableItem) MarshalJSON() ([]byte, error) {
	m := make(map[string]any, len(t.Values)+2)
	for k, v := range t.Values {
		m[k] = v
	}
	if t.DebugData != nil {
		m["debugData"] = t.DebugData
	}
	if t.SubItems != nil {
		m["subItems"] = t.SubItems
	}
	return json.Marshal(m)
}

func (t *TableItem) UnmarshalJSON(b []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	*t = TableItem{Values: make(map[string]ItemValue, len(raw))}
	for k, r := range raw {
		switch k {
		case "debugData":
			var d DebugData
			if err := json.Unmarshal(r, &d); err != nil {
				return err
			}
			t.DebugData = &d
		case "subItems":
			var s TableSubItems
			if err := json.Unmarshal(r, &s); err != nil {
				return err
			}
			t.SubItems = &s
		default:
			v, err := UnmarshalItemValue(r)
			if err != nil {
				return fmt.Errorf("details: item key %q: %w", k, err)
			}
			t.Values[k] = v
		}
	}
	return nil
}

func (o OpportunityItem) MarshalJSON() ([]byte, error) {
	base, err := o.TableItem.MarshalJSON()
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := json.Unmarshal(base, &m); err != nil {
		return nil, err
	}
	m["url"] = o.URL
	if o.WastedBytes != nil {
		m["wastedBytes"] = *o.WastedBytes
	}
	if o.TotalBytes != nil {
		m["totalBytes"] = *o.TotalBytes
	}
	if o.WastedMs != nil {
		m["wastedMs"] = *o.WastedMs
	}
	return json.Marshal(m)
}

func (o *OpportunityItem) UnmarshalJSON(b []byte) error {
	var aux struct {
		URL         string   `json:"url"`
		WastedBytes *float64 `json:"wastedBytes"`
		TotalBytes  *float64 `json:"totalBytes"`
		WastedMs    *float64 `json:"wastedMs"`
	}
	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}
	if err := json.Unmarshal(b, &o.TableItem); err != nil {
		return err
	}
	for _, k := range []string{"url", "wastedBytes", "totalBytes", "wastedMs"} {
		delete(o.Values, k)
	}
	o.URL, o.WastedBytes, o.TotalBytes, o.WastedMs = aux.URL, aux.WastedBytes, aux.TotalBytes, aux.WastedMs
	return nil
}

// UnmarshalItemValue decodes a single ItemValue from JSON.
func UnmarshalItemValue(raw []byte) (ItemValue, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return nil, nil
	}
	switch raw[0] {
	case '"':
		var s string
		return s, json.Unmarshal(raw, &s)
	case 't', 'f':
		var b bool
		return b, json.Unmarshal(raw, &b)
	case 'n':
		return nil, nil // null
	case '{':
		var probe struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(raw, &probe); err != nil {
			return nil, err
		}
		switch probe.Type {
		case "debugdata":
			var v DebugData
			return v, json.Unmarshal(raw, &v)
		case "node":
			var v NodeValue
			return v, json.Unmarshal(raw, &v)
		case "source-location":
			var v SourceLocationValue
			return v, json.Unmarshal(raw, &v)
		case "link":
			var v LinkValue
			return v, json.Unmarshal(raw, &v)
		case "url":
			var v UrlValue
			return v, json.Unmarshal(raw, &v)
		case "code":
			var v CodeValue
			return v, json.Unmarshal(raw, &v)
		case "numeric":
			var v NumericValue
			return v, json.Unmarshal(raw, &v)
		case "text":
			var v TextValue
			return v, json.Unmarshal(raw, &v)
		case "subitems":
			var v TableSubItems
			return v, json.Unmarshal(raw, &v)
		case "baseline-status":
			var v BaselineStatusValue
			return v, json.Unmarshal(raw, &v)
		}
		return nil, fmt.Errorf("details: unknown item value type %q", probe.Type)
	default:
		var f float64
		return f, json.Unmarshal(raw, &f)
	}
}

// TableSubItems is a table item for rows nested within a top-level TableItem.
type TableSubItems struct {
	Type  string      `json:"type"` // "subitems"
	Items []TableItem `json:"items"`
}

// ---------------------------------------------------------------------------
// DebugData / Treemap
// ---------------------------------------------------------------------------

// DebugData is not rendered in the final report; it can contain anything.
// Arbitrary properties live in Fields; "type" is always "debugdata".
type DebugData struct {
	Fields map[string]any
}

func (DebugData) IsDetails()  {}
func (DebugData) isListable() {}
func (DebugData) isListItem() {}

func (d DebugData) MarshalJSON() ([]byte, error) {
	m := make(map[string]any, len(d.Fields)+1)
	for k, v := range d.Fields {
		m[k] = v
	}
	m["type"] = "debugdata"
	data, err := json.Marshal(m)

	if err != nil {
		return nil, fmt.Errorf("marshal debug data: %w", err)
	}
	return data, nil
}

func (d *DebugData) UnmarshalJSON(b []byte) error {
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return fmt.Errorf("unmarshal debug data: %w", err)
	}
	delete(m, "type")
	d.Fields = m
	return nil
}

type TreemapData struct {
	BaseDetails
	Type  string        `json:"type"` // "treemap-data"
	Nodes []TreemapNode `json:"nodes"`
}

func (TreemapData) IsDetails() {}

// ---------------------------------------------------------------------------
// Value types used within details
// ---------------------------------------------------------------------------

type Rect struct {
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	Top    float64 `json:"top"`
	Right  float64 `json:"right"`
	Bottom float64 `json:"bottom"`
	Left   float64 `json:"left"`
}

// CodeValue is displayed as code regardless of the heading's valueType.
type CodeValue struct {
	Type  string `json:"type"` // "code"
	Value string `json:"value"`
}

// LinkValue is displayed as a link with text. If URL is empty, it falls back
// to a basic TextValue.
type LinkValue struct {
	Type string `json:"type"` // "link"
	Text string `json:"text"`
	URL  string `json:"url"`
}

// NodeValue is displayed as an HTML node.
type NodeValue struct {
	Type string `json:"type"` // "node"
	// Unique identifier.
	LhID         string `json:"lhId,omitempty"`
	Path         string `json:"path,omitempty"`
	Selector     string `json:"selector,omitempty"`
	BoundingRect *Rect  `json:"boundingRect,omitempty"`
	// HTML snippet used to identify the node.
	Snippet string `json:"snippet,omitempty"`
	// Human-friendly text descriptor for the node.
	NodeLabel string `json:"nodeLabel,omitempty"`
	// Human-friendly explainer on how to approach the possible fix.
	Explanation string `json:"explanation,omitempty"`
}

func (NodeValue) IsDetails()  {}
func (NodeValue) isListable() {}
func (NodeValue) isListItem() {}

// SourceLocationValue is displayed as url:line:column.
type SourceLocationValue struct {
	Type string `json:"type"` // "source-location"
	// A "url" representing the source file. May not be a valid URL.
	URL string `json:"url"`
	// "network" when the url is the observed resource url (always a valid URL);
	// "comment" when it comes from a sourceURL comment.
	URLProvider string `json:"urlProvider"`
	// Zero-indexed.
	Line int `json:"line"`
	// Zero-indexed.
	Column int `json:"column"`
	// Original file location from the source map.
	Original     *SourceLocationOriginal `json:"original,omitempty"`
	FunctionName string                  `json:"functionName,omitempty"`
}

type SourceLocationOriginal struct {
	// Relevant file from the map's `sources` array.
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
}

// UrlValue is displayed as a linkified URL.
type UrlValue struct {
	Type  string `json:"type"` // "url"
	Value string `json:"value"`
}

// SnippetValue is a snippet of text with line numbers and annotations.
type SnippetValue struct {
	Type  string `json:"type"` // "snippet"
	Title string `json:"title"`
	// Node where the content of this snippet came from.
	Node *NodeValue `json:"node,omitempty"`
	// Lines that should be rendered (only important lines for long snippets).
	Lines []SnippetLine `json:"lines"`
	// Total number of lines in the snippet.
	LineCount int `json:"lineCount"`
	// Messages about specific lines.
	LineMessages []SnippetLineMessage `json:"lineMessages"`
	// Messages about the snippet in general.
	GeneralMessages []SnippetMessage `json:"generalMessages"`
}

type SnippetLine struct {
	Content string `json:"content"`
	// Starting from 1.
	LineNumber int  `json:"lineNumber"`
	Truncated  bool `json:"truncated,omitempty"`
}

type SnippetLineMessage struct {
	// Starting from 1.
	LineNumber int    `json:"lineNumber"`
	Message    string `json:"message"`
}

type SnippetMessage struct {
	Message string `json:"message"`
}

// NumericValue is displayed as a ms timing or numeric value based on metric name.
type NumericValue struct {
	Type        string   `json:"type"` // "numeric"
	Value       float64  `json:"value"`
	Granularity *float64 `json:"granularity,omitempty"`
}

type TextValue struct {
	Type  string `json:"type"` // "text"
	Value string `json:"value"`
}

func (TextValue) IsDetails()  {}
func (TextValue) isListable() {}
func (TextValue) isListItem() {}

type BaselineStatusValue struct {
	Type string `json:"type"` // "baseline-status"
	// "high", "low", "limited", or any other string.
	Status        string `json:"status"`
	DisplayString string `json:"displayString"`
}
