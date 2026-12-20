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
	// Name is the display name of the node (for example a file or module path).
	Name string `json:"name"`
	// ResourceBytes is the total size of the resource represented by the node.
	ResourceBytes float64 `json:"resourceBytes"`
	// UnusedBytes is the number of bytes in the node that are unused, if known.
	UnusedBytes *float64 `json:"unusedBytes,omitempty"`
	// DuplicatedNormalizedModuleName is the normalized module name shared by
	// duplicated copies of the same module, if this node is a duplicate.
	DuplicatedNormalizedModuleName string `json:"duplicatedNormalizedModuleName,omitempty"`
	// Children holds the nested nodes of this node.
	Children []TreemapNode `json:"children,omitempty"`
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
	// DebugData holds additional debug or meta information in the LHR.
	DebugData *DebugData `json:"debugData,omitempty"`
}

const debugDataType = "debugdata"

// UnmarshalDetails decodes a Details value, dispatching on its "type" field.
func UnmarshalDetails(data []byte) (Details, error) {
	var probe struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return nil, fmt.Errorf("unmarshal details: %w", err)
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
	case debugDataType:
		var v DebugData
		return decodeInto(data, &v, &v)
	default:
		return nil, fmt.Errorf("details: unknown type %q", probe.Type)
	}
}

func decodeInto(data []byte, target any, out Details) (Details, error) {
	if err := json.Unmarshal(data, target); err != nil {
		return nil, fmt.Errorf("unmarshal details: %w", err)
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// Network trees
// ---------------------------------------------------------------------------

// NetworkNode maps an id to a network request node.
type NetworkNode map[string]NetworkNodeEntry

// NetworkNodeEntry is request node.
type NetworkNodeEntry struct {
	// URL is the URL of the network request.
	URL string `json:"url"`
	// NavStartToEndTime is the time from navigation start to the end of the
	// request, in ms.
	NavStartToEndTime float64 `json:"navStartToEndTime"`
	// TransferSize is the number of bytes transferred for the request.
	TransferSize float64 `json:"transferSize"`
	// IsLongest reports whether this request is part of the longest chain.
	IsLongest bool `json:"isLongest,omitempty"`
	// Children holds the requests initiated by this request.
	Children NetworkNode `json:"children,omitempty"`
}

// NetworkTree shows the entire chain duration and timing/size for all requests
// (as opposed to CriticalRequestChain).
type NetworkTree struct {
	BaseDetails
	// Type is the discriminator; always "network-tree".
	Type string `json:"type"`
	// LongestChain summarizes the longest request chain in the tree.
	LongestChain struct {
		// Duration is the duration of the longest chain, in ms.
		Duration float64 `json:"duration"`
	} `json:"longestChain"`
	// Chains maps request ids to the root requests of the tree.
	Chains NetworkNode `json:"chains"`
}

// IsDetails marks NetworkTree as a Details value.
func (NetworkTree) IsDetails() {}

func (NetworkTree) isListable() {}
func (NetworkTree) isListItem() {}

// CriticalRequestChain shows the critical request chains of a page, along with
// a summary of the longest chain.
type CriticalRequestChain struct {
	BaseDetails
	// Type is the discriminator; always "criticalrequestchain".
	Type string `json:"type"`
	// LongestChain summarizes the longest chain of critical requests.
	LongestChain struct {
		// Duration is the duration of the longest chain, in ms.
		Duration float64 `json:"duration"`
		// Length is the number of requests in the longest chain.
		Length int `json:"length"`
		// TransferSize is the total bytes transferred along the longest chain.
		TransferSize float64 `json:"transferSize"`
	} `json:"longestChain"`
	// Chains maps request ids to the root nodes of the chains.
	Chains SimpleCriticalRequestNode `json:"chains"`
}

// IsDetails marks CriticalRequestChain as a Details value.
func (CriticalRequestChain) IsDetails() {}

// SimpleCriticalRequestNode maps an id to a critical request node.
type SimpleCriticalRequestNode map[string]SimpleCriticalRequestNodeEntry

// SimpleCriticalRequestNodeEntry is a request in a critical request chain and
// the requests it triggers.
type SimpleCriticalRequestNodeEntry struct {
	// Request is the critical request itself.
	Request CriticalRequest `json:"request"`
	// Children holds the critical requests initiated by this request.
	Children SimpleCriticalRequestNode `json:"children,omitempty"`
}

// CriticalRequest describes the timing and size of a single critical request.
type CriticalRequest struct {
	// URL is the URL of the request.
	URL string `json:"url"`
	// StartTime is when the request started, in seconds.
	StartTime float64 `json:"startTime"`
	// EndTime is when the request finished, in seconds.
	EndTime float64 `json:"endTime"`
	// ResponseReceivedTime is when the response was received, in seconds.
	ResponseReceivedTime float64 `json:"responseReceivedTime"`
	// TransferSize is the number of bytes transferred for the request.
	TransferSize float64 `json:"transferSize"`
}

// ---------------------------------------------------------------------------
// Filmstrip / Screenshot
// ---------------------------------------------------------------------------

// Filmstrip is a series of screenshots captured while the page loaded.
type Filmstrip struct {
	BaseDetails
	// Type is the discriminator; always "filmstrip".
	Type string `json:"type"`
	// Scale is the scale factor applied to the frames.
	Scale float64 `json:"scale"`
	// Items holds the frames of the filmstrip.
	Items []FilmstripItem `json:"items"`
}

// IsDetails marks Filmstrip as a Details value.
func (Filmstrip) IsDetails() {}

// FilmstripItem is a single frame in a Filmstrip.
type FilmstripItem struct {
	// Timing is the relative time from navigationStart to this frame, in
	// milliseconds.
	Timing float64 `json:"timing"`
	// Timestamp is the raw timestamp of this frame, in microseconds.
	Timestamp float64 `json:"timestamp"`
	// Data is the data URL encoding of this frame.
	Data string `json:"data"`
}

// Screenshot is a single captured screenshot of the page.
type Screenshot struct {
	BaseDetails
	// Type is the discriminator; always "screenshot".
	Type string `json:"type"`
	// Timing is the relative time from navigationStart to the screenshot, in
	// milliseconds.
	Timing float64 `json:"timing"`
	// Timestamp is the raw timestamp of the screenshot, in microseconds.
	Timestamp float64 `json:"timestamp"`
	// Data is the data URL encoding of the screenshot.
	Data string `json:"data"`
}

// IsDetails marks Screenshot as a Details value.
func (Screenshot) IsDetails() {}

// ---------------------------------------------------------------------------
// List
// ---------------------------------------------------------------------------

// ListSectionItem is a titled section within a List that wraps a single
// listable detail.
type ListSectionItem struct {
	// Type is the discriminator; always "list-section".
	Type string `json:"type"`
	// Title is the optional heading of the section.
	Title *string `json:"title,omitempty"`
	// Description is the optional explanatory text of the section.
	Description *string `json:"description,omitempty"`
	// Value is the detail displayed in the section. It is encoded and decoded
	// by the custom JSON methods rather than the struct tag.
	Value ListableDetail `json:"-"`
}

func (ListSectionItem) isListItem() {}

// MarshalJSON encodes the section with its Value under the "value" key.
func (l ListSectionItem) MarshalJSON() ([]byte, error) {
	data, err := json.Marshal(struct {
		Type        string         `json:"type"`
		Title       *string        `json:"title,omitempty"`
		Description *string        `json:"description,omitempty"`
		Value       ListableDetail `json:"value"`
	}{"list-section", l.Title, l.Description, l.Value})
	if err != nil {
		return nil, fmt.Errorf("marshal list section item: %w", err)
	}
	return data, nil
}

// UnmarshalJSON decodes the section, resolving its "value" into the matching
// ListableDetail implementation.
func (l *ListSectionItem) UnmarshalJSON(b []byte) error {
	var aux struct {
		Type        string          `json:"type"`
		Title       *string         `json:"title"`
		Description *string         `json:"description"`
		Value       json.RawMessage `json:"value"`
	}
	if err := json.Unmarshal(b, &aux); err != nil {
		return fmt.Errorf("unmarshal list section item: %w", err)
	}
	v, err := unmarshalListable(aux.Value)
	if err != nil {
		return fmt.Errorf("unmarshal list table: %w", err)
	}
	*l = ListSectionItem{Type: aux.Type, Title: aux.Title, Description: aux.Description, Value: v}
	return nil
}

// List is an ordered collection of list sections and listable details.
type List struct {
	BaseDetails
	// Type is the discriminator; always "list".
	Type string `json:"type"`
	// Items holds the list entries, each a ListSectionItem or ListableDetail.
	Items []ListItem `json:"items"`
}

// IsDetails marks List as a Details value.
func (List) IsDetails() {}

// UnmarshalJSON decodes the list, resolving each item into its concrete type
// based on the item's "type" field.
func (l *List) UnmarshalJSON(b []byte) error {
	var aux struct {
		BaseDetails
		Type  string            `json:"type"`
		Items []json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(b, &aux); err != nil {
		return fmt.Errorf("unmarshal list: %w", err)
	}
	l.BaseDetails, l.Type, l.Items = aux.BaseDetails, aux.Type, nil
	for _, raw := range aux.Items {
		var probe struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(raw, &probe); err != nil {
			return fmt.Errorf("unmarshal list item: %w", err)
		}
		if probe.Type == "list-section" {
			var s ListSectionItem
			if err := json.Unmarshal(raw, &s); err != nil {
				return fmt.Errorf("unmarshal list section item: %w", err)
			}
			l.Items = append(l.Items, s)
			continue
		}
		d, err := unmarshalListable(raw)
		if err != nil {
			return fmt.Errorf("unmarshal list table item: %w", err)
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
		return nil, fmt.Errorf("unmarshal list table: %w", err)
	}
	switch probe.Type {
	case "table":
		var v Table
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, fmt.Errorf("unmarshal table type: %w", err)
		}
		return &v, nil
	case "checklist":
		var v Checklist
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, fmt.Errorf("unmarshal checklist type: %w", err)
		}
		return &v, nil
	case "network-tree":
		var v NetworkTree
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, fmt.Errorf("unmarshal network-tree type: %w", err)
		}
		return &v, nil
	case "node":
		var v NodeValue
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, fmt.Errorf("unmarshal node value type: %w", err)
		}
		return &v, nil
	case "text":
		var v TextValue
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, fmt.Errorf("unmarshal text value type: %w", err)
		}
		return &v, nil
	case debugDataType:
		var v DebugData
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, fmt.Errorf("unmarshal debugdata type: %w", err)
		}
		return &v, nil
	default:
		return nil, fmt.Errorf("details: %q is not a listable detail", probe.Type)
	}
}

// ---------------------------------------------------------------------------
// Opportunity / Table
// ---------------------------------------------------------------------------

// Opportunity is a table of items describing potential savings for an audit.
type Opportunity struct {
	BaseDetails
	// Type is the discriminator; always "opportunity".
	Type string `json:"type"`
	// Headings describes the columns of the table.
	Headings []TableColumnHeading `json:"headings"`
	// Items holds the rows of the table.
	Items []OpportunityItem `json:"items"`
	// SortedBy lists the columns to sort the items by, during grouping.
	SortedBy []string `json:"sortedBy,omitempty"`
	// IsEntityGrouped is true if the table is already grouped by entities.
	IsEntityGrouped bool `json:"isEntityGrouped,omitempty"`
	// SkipSumming lists the column keys to skip summing.
	SkipSumming []string `json:"skipSumming,omitempty"`
	// OverallSavingsMs is the overall time savings, in ms.
	//
	// Deprecated: alias for metricSavings.LCP; prefer metricSavings.
	OverallSavingsMs *float64 `json:"overallSavingsMs,omitempty"`
	// OverallSavingsBytes is the total byte savings covered by this audit.
	OverallSavingsBytes *float64 `json:"overallSavingsBytes,omitempty"`
}

// IsDetails marks Opportunity as a Details value.
func (Opportunity) IsDetails() {}

// Checklist is a set of labelled pass/fail items.
type Checklist struct {
	BaseDetails
	// Type is the discriminator; always "checklist".
	Type string `json:"type"`
	// Items maps an item id to its checklist entry.
	Items map[string]ChecklistItem `json:"items"`
}

// IsDetails marks Checklist as a Details value.
func (Checklist) IsDetails() {}

func (Checklist) isListable() {}
func (Checklist) isListItem() {}

// ChecklistItem is a single entry in a Checklist.
type ChecklistItem struct {
	// Value reports whether the check passed.
	Value bool `json:"value"`
	// Label is the human-readable description of the check.
	Label string `json:"label"`
}

// TableSummary holds aggregate savings for a Table.
type TableSummary struct {
	// WastedMs is the total wasted time, in ms.
	WastedMs *float64 `json:"wastedMs,omitempty"`
	// WastedBytes is the total wasted size, in bytes.
	WastedBytes *float64 `json:"wastedBytes,omitempty"`
}

// Table is a generic table of details with column headings and row items.
type Table struct {
	BaseDetails
	// Type is the discriminator; always "table".
	Type string `json:"type"`
	// Headings describes the columns of the table.
	Headings []TableColumnHeading `json:"headings"`
	// Items holds the rows of the table.
	Items []TableItem `json:"items"`
	// Summary holds optional aggregate savings for the table.
	Summary *TableSummary `json:"summary,omitempty"`
	// SortedBy lists the columns to sort the items by, during grouping.
	SortedBy []string `json:"sortedBy,omitempty"`
	// IsEntityGrouped is true if the table is already grouped by entities.
	IsEntityGrouped bool `json:"isEntityGrouped,omitempty"`
	// SkipSumming lists the column keys to skip summing.
	SkipSumming []string `json:"skipSumming,omitempty"`
}

// IsDetails marks Table as a Details value.
func (Table) IsDetails() {}

func (Table) isListable() {}
func (Table) isListItem() {}

// ItemValueType is the string enum of possible types of values within table items.
type ItemValueType string

// Possible values of ItemValueType.
const (
	// ItemValueBytes is a size in bytes.
	ItemValueBytes ItemValueType = "bytes"
	// ItemValueCode is text displayed as code.
	ItemValueCode ItemValueType = "code"
	// ItemValueLink is a link with text.
	ItemValueLink ItemValueType = "link"
	// ItemValueMs is a duration in milliseconds.
	ItemValueMs ItemValueType = "ms"
	// ItemValueMulti is a cell that can hold values of several types.
	ItemValueMulti ItemValueType = "multi"
	// ItemValueNode is an HTML node.
	ItemValueNode ItemValueType = "node"
	// ItemValueSourceLocation is a source location shown as url:line:column.
	ItemValueSourceLocation ItemValueType = "source-location"
	// ItemValueNumeric is a numeric value.
	ItemValueNumeric ItemValueType = "numeric"
	// ItemValueText is plain text.
	ItemValueText ItemValueType = "text"
	// ItemValueThumbnail is a thumbnail image.
	ItemValueThumbnail ItemValueType = "thumbnail"
	// ItemValueTimespanMs is a timespan in milliseconds.
	ItemValueTimespanMs ItemValueType = "timespanMs"
	// ItemValueURL is a linkified URL.
	ItemValueURL ItemValueType = "url"
	// ItemValueBaselineStatus is a web platform baseline status.
	ItemValueBaselineStatus ItemValueType = "baseline-status"
)

// SubItemsHeading describes how the sub-items of a column are rendered.
type SubItemsHeading struct {
	// Key is the name of the property within the sub-items being described.
	Key string `json:"key"`
	// ValueType is the data format of the sub-item values.
	ValueType ItemValueType `json:"valueType,omitempty"`
	// DisplayUnit is the unit used when displaying the values.
	DisplayUnit string `json:"displayUnit,omitempty"`
	// Granularity is the rounding granularity used when displaying the values.
	Granularity *float64 `json:"granularity,omitempty"`
}

// TableColumnHeading describes a single column of a Table or Opportunity.
type TableColumnHeading struct {
	// Key is the name of the property within items being described. Nil if
	// SubItemsHeading is defined and the first row in this column should be
	// empty.
	Key *string `json:"key"`
	// Label is the readable text label of the field.
	Label string `json:"label"`
	// ValueType is the data format of the column of values being described.
	ValueType ItemValueType `json:"valueType"`
	// SubItemsHeading is an optional inner table of values that correspond to
	// this column.
	SubItemsHeading *SubItemsHeading `json:"subItemsHeading,omitempty"`
	// DisplayUnit is the unit used when displaying the values.
	DisplayUnit string `json:"displayUnit,omitempty"`
	// Granularity is the rounding granularity used when displaying the values.
	Granularity *float64 `json:"granularity,omitempty"`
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
	// DebugData holds optional debug information for the row.
	DebugData *DebugData
	// SubItems holds optional rows nested within this row.
	SubItems *TableSubItems
	// Values maps column keys to the value of that column in this row.
	Values map[string]ItemValue
}

// OpportunityItem is a more specific table row used for opportunity tables.
type OpportunityItem struct {
	TableItem
	// URL is the URL of the resource the row refers to.
	URL string
	// WastedBytes is the number of bytes that could be saved.
	WastedBytes *float64
	// TotalBytes is the total size of the resource, in bytes.
	TotalBytes *float64
	// WastedMs is the time that could be saved, in ms.
	WastedMs *float64
}

// MarshalJSON encodes the row as a flat JSON object, merging Values with the
// debugData and subItems properties.
func (t TableItem) MarshalJSON() ([]byte, error) {
	m := make(map[string]any, len(t.Values)+2)
	for k, v := range t.Values {
		m[k] = v
	}
	if t.DebugData != nil {
		m[debugDataType] = t.DebugData
	}
	if t.SubItems != nil {
		m["subItems"] = t.SubItems
	}
	data, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("marshal table item: %w", err)
	}

	return data, nil
}

// UnmarshalJSON decodes a flat JSON object into the row, extracting debugData
// and subItems and decoding every other property into Values.
func (t *TableItem) UnmarshalJSON(b []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return fmt.Errorf("unmarshal table item: %w", err)
	}
	*t = TableItem{Values: make(map[string]ItemValue, len(raw))}
	for k, r := range raw {
		switch k {
		case "debugData":
			var d DebugData
			if err := json.Unmarshal(r, &d); err != nil {
				return fmt.Errorf("unmarshal table item debugdata: %w", err)
			}
			t.DebugData = &d
		case "subItems":
			var s TableSubItems
			if err := json.Unmarshal(r, &s); err != nil {
				return fmt.Errorf("unmarshal table item subitems: %w", err)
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

// MarshalJSON encodes the row as a flat JSON object, adding the url,
// wastedBytes, totalBytes and wastedMs properties to the base table item.
func (o OpportunityItem) MarshalJSON() ([]byte, error) {
	base, err := o.TableItem.MarshalJSON()
	if err != nil {
		return nil, fmt.Errorf("marshal table item: %w", err)
	}
	var m map[string]any
	if err := json.Unmarshal(base, &m); err != nil {
		return nil, fmt.Errorf("unmarshal opportunity details: %w", err)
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
	data, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("marshal opportunity item: %w", err)
	}

	return data, nil
}

// UnmarshalJSON decodes a flat JSON object into the row, extracting the url,
// wastedBytes, totalBytes and wastedMs properties and leaving the rest in the
// embedded TableItem.
func (o *OpportunityItem) UnmarshalJSON(b []byte) error {
	var aux struct {
		URL         string   `json:"url"`
		WastedBytes *float64 `json:"wastedBytes"`
		TotalBytes  *float64 `json:"totalBytes"`
		WastedMs    *float64 `json:"wastedMs"`
	}
	if err := json.Unmarshal(b, &aux); err != nil {
		return fmt.Errorf("unmarshal opportunity aux: %w", err)
	}
	if err := json.Unmarshal(b, &o.TableItem); err != nil {
		return fmt.Errorf("unmarshal opportunity item: %w", err)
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
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, fmt.Errorf("unmarshal debugdata details: %w", err)
		}
		return s, nil
	case 't', 'f':
		var b bool
		if err := json.Unmarshal(raw, &b); err != nil {
			return nil, fmt.Errorf("unmarshal debugdata details: %w", err)
		}
		return b, nil
	case 'n':
		return nil, nil // null
	case '{':
		var probe struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(raw, &probe); err != nil {
			return nil, fmt.Errorf("unmarshal type: %w", err)
		}
		switch probe.Type {
		case debugDataType:
			var v DebugData
			if err := json.Unmarshal(raw, &v); err != nil {
				return nil, fmt.Errorf("unmarshal debugdata details: %w", err)
			}
			return v, nil
		case "node":
			var v NodeValue
			if err := json.Unmarshal(raw, &v); err != nil {
				return nil, fmt.Errorf("unmarshal node details: %w", err)
			}
			return v, nil
		case "source-location":
			var v SourceLocationValue
			if err := json.Unmarshal(raw, &v); err != nil {
				return nil, fmt.Errorf("unmarshal source-location details: %w", err)
			}
			return v, nil
		case "link":
			var v LinkValue
			if err := json.Unmarshal(raw, &v); err != nil {
				return nil, fmt.Errorf("unmarshal link details: %w", err)
			}
			return v, nil
		case "url":
			var v URLValue
			if err := json.Unmarshal(raw, &v); err != nil {
				return nil, fmt.Errorf("unmarshal url details: %w", err)
			}
			return v, nil
		case "code":
			var v CodeValue
			if err := json.Unmarshal(raw, &v); err != nil {
				return nil, fmt.Errorf("unmarshal code details: %w", err)
			}
			return v, nil
		case "numeric":
			var v NumericValue
			if err := json.Unmarshal(raw, &v); err != nil {
				return nil, fmt.Errorf("unmarshal numeric details: %w", err)
			}
			return v, nil
		case "text":
			var v TextValue
			if err := json.Unmarshal(raw, &v); err != nil {
				return nil, fmt.Errorf("unmarshal text details: %w", err)
			}
			return v, nil
		case "subitems":
			var v TableSubItems
			if err := json.Unmarshal(raw, &v); err != nil {
				return nil, fmt.Errorf("unmarshal subitems: %w", err)
			}
			return v, nil
		case "baseline-status":
			var v BaselineStatusValue
			if err := json.Unmarshal(raw, &v); err != nil {
				return nil, fmt.Errorf("unmarshal baseline-status: %w", err)
			}
			return v, nil
		}
		return nil, fmt.Errorf("details: unknown item value type %q", probe.Type)
	default:
		var f float64
		if err := json.Unmarshal(raw, &f); err != nil {
			return nil, fmt.Errorf("unmarshal details: %w", err)
		}
		return f, nil
	}
}

// TableSubItems is a table item for rows nested within a top-level TableItem.
type TableSubItems struct {
	// Type is the discriminator; always "subitems".
	Type string `json:"type"`
	// Items holds the nested rows.
	Items []TableItem `json:"items"`
}

// ---------------------------------------------------------------------------
// DebugData / Treemap
// ---------------------------------------------------------------------------

// DebugData is not rendered in the final report; it can contain anything.
// Arbitrary properties live in Fields; "type" is always "debugdata".
type DebugData struct {
	// Fields holds the arbitrary properties of the debug data, excluding "type".
	Fields map[string]any
}

// IsDetails marks DebugData as a Details value.
func (DebugData) IsDetails() {}

func (DebugData) isListable() {}
func (DebugData) isListItem() {}

// MarshalJSON encodes Fields as a flat JSON object with "type" set to
// "debugdata".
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

// UnmarshalJSON decodes a flat JSON object into Fields, dropping the "type"
// property.
func (d *DebugData) UnmarshalJSON(b []byte) error {
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return fmt.Errorf("unmarshal debug data: %w", err)
	}
	delete(m, "type")
	d.Fields = m
	return nil
}

// TreemapData holds the nodes used to render a treemap of resource sizes.
type TreemapData struct {
	BaseDetails
	// Type is the discriminator; always "treemap-data".
	Type string `json:"type"`
	// Nodes holds the root nodes of the treemap.
	Nodes []TreemapNode `json:"nodes"`
}

// IsDetails marks TreemapData as a Details value.
func (TreemapData) IsDetails() {}

// ---------------------------------------------------------------------------
// Value types used within details
// ---------------------------------------------------------------------------

// Rect is a bounding rectangle, in CSS pixels.
type Rect struct {
	// Width is the width of the rectangle.
	Width float64 `json:"width"`
	// Height is the height of the rectangle.
	Height float64 `json:"height"`
	// Top is the y coordinate of the top edge.
	Top float64 `json:"top"`
	// Right is the x coordinate of the right edge.
	Right float64 `json:"right"`
	// Bottom is the y coordinate of the bottom edge.
	Bottom float64 `json:"bottom"`
	// Left is the x coordinate of the left edge.
	Left float64 `json:"left"`
}

// CodeValue is displayed as code regardless of the heading's valueType.
type CodeValue struct {
	// Type is the discriminator; always "code".
	Type string `json:"type"`
	// Value is the code text.
	Value string `json:"value"`
}

// LinkValue is displayed as a link with text. If URL is empty, it falls back
// to a basic TextValue.
type LinkValue struct {
	// Type is the discriminator; always "link".
	Type string `json:"type"`
	// Text is the visible text of the link.
	Text string `json:"text"`
	// URL is the link target.
	URL string `json:"url"`
}

// NodeValue is displayed as an HTML node.
type NodeValue struct {
	// Type is the discriminator; always "node".
	Type string `json:"type"`
	// LhID is the unique identifier of the node.
	LhID string `json:"lhId,omitempty"`
	// Path is the DOM path of the node.
	Path string `json:"path,omitempty"`
	// Selector is a CSS selector that matches the node.
	Selector string `json:"selector,omitempty"`
	// BoundingRect is the bounding rectangle of the node.
	BoundingRect *Rect `json:"boundingRect,omitempty"`
	// Snippet is the HTML snippet used to identify the node.
	Snippet string `json:"snippet,omitempty"`
	// NodeLabel is a human-friendly text descriptor for the node.
	NodeLabel string `json:"nodeLabel,omitempty"`
	// Explanation is a human-friendly explainer on how to approach the
	// possible fix.
	Explanation string `json:"explanation,omitempty"`
}

// IsDetails marks NodeValue as a Details value.
func (NodeValue) IsDetails() {}

func (NodeValue) isListable() {}
func (NodeValue) isListItem() {}

// SourceLocationValue is displayed as url:line:column.
type SourceLocationValue struct {
	// Type is the discriminator; always "source-location".
	Type string `json:"type"`
	// URL is a "url" representing the source file. May not be a valid URL.
	URL string `json:"url"`
	// URLProvider is "network" when the url is the observed resource url
	// (always a valid URL), or "comment" when it comes from a sourceURL
	// comment.
	URLProvider string `json:"urlProvider"`
	// Line is the zero-indexed line number.
	Line int `json:"line"`
	// Column is the zero-indexed column number.
	Column int `json:"column"`
	// Original is the original file location from the source map, if any.
	Original *SourceLocationOriginal `json:"original,omitempty"`
	// FunctionName is the name of the function at this location, if known.
	FunctionName string `json:"functionName,omitempty"`
}

// SourceLocationOriginal is the original location of code as resolved
// through a source map.
type SourceLocationOriginal struct {
	// File is the relevant file from the map's `sources` array.
	File string `json:"file"`
	// Line is the line number in the original file.
	Line int `json:"line"`
	// Column is the column number in the original file.
	Column int `json:"column"`
}

// URLValue is displayed as a linkified URL.
type URLValue struct {
	// Type is the discriminator; always "url".
	Type string `json:"type"`
	// Value is the URL.
	Value string `json:"value"`
}

// SnippetValue is a snippet of text with line numbers and annotations.
type SnippetValue struct {
	// Type is the discriminator; always "snippet".
	Type string `json:"type"`
	// Title is the heading of the snippet.
	Title string `json:"title"`
	// Node is the node where the content of this snippet came from.
	Node *NodeValue `json:"node,omitempty"`
	// Lines holds the lines that should be rendered (only important lines
	// for long snippets).
	Lines []SnippetLine `json:"lines"`
	// LineCount is the total number of lines in the snippet.
	LineCount int `json:"lineCount"`
	// LineMessages holds messages about specific lines.
	LineMessages []SnippetLineMessage `json:"lineMessages"`
	// GeneralMessages holds messages about the snippet in general.
	GeneralMessages []SnippetMessage `json:"generalMessages"`
}

// SnippetLine is a single rendered line of a SnippetValue.
type SnippetLine struct {
	// Content is the text of the line.
	Content string `json:"content"`
	// LineNumber is the line number, starting from 1.
	LineNumber int `json:"lineNumber"`
	// Truncated reports whether the content was truncated.
	Truncated bool `json:"truncated,omitempty"`
}

// SnippetLineMessage is a message attached to a specific line of a snippet.
type SnippetLineMessage struct {
	// LineNumber is the line the message refers to, starting from 1.
	LineNumber int `json:"lineNumber"`
	// Message is the message text.
	Message string `json:"message"`
}

// SnippetMessage is a message about a snippet as a whole.
type SnippetMessage struct {
	// Message is the message text.
	Message string `json:"message"`
}

// NumericValue is displayed as a ms timing or numeric value based on metric name.
type NumericValue struct {
	// Type is the discriminator; always "numeric".
	Type string `json:"type"`
	// Value is the numeric value.
	Value float64 `json:"value"`
	// Granularity is the rounding granularity used when displaying the value.
	Granularity *float64 `json:"granularity,omitempty"`
}

// TextValue is a plain text value.
type TextValue struct {
	// Type is the discriminator; always "text".
	Type string `json:"type"`
	// Value is the text.
	Value string `json:"value"`
}

// IsDetails marks TextValue as a Details value.
func (TextValue) IsDetails() {}

func (TextValue) isListable() {}
func (TextValue) isListItem() {}

// BaselineStatusValue describes the web platform baseline status of a feature.
type BaselineStatusValue struct {
	// Type is the discriminator; always "baseline-status".
	Type string `json:"type"`
	// Status is "high", "low", "limited", or any other string.
	Status string `json:"status"`
	// DisplayString is the human-readable text shown for the status.
	DisplayString string `json:"displayString"`
}
