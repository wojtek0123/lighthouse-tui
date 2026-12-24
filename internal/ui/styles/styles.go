// Package styles provides colors and lipgloss styles.
package styles

import "charm.land/lipgloss/v2"

// kanagawa theme.
var (
	Surface       = lipgloss.Color("#1f1f28") // background color.
	SurfaceMuted  = lipgloss.Color("#a8a8a8")
	SurfaceAccent = lipgloss.Color("#223249")

	Text       = lipgloss.Color("#dcd7ba")
	TextMuted  = lipgloss.Color("#727169")
	TextAccent = lipgloss.Color("#7e9cd8")

	White   = lipgloss.Color("#c8c093")
	Black   = lipgloss.Color("#000000")
	Warning = lipgloss.Color("#c0a36e")
	Success = lipgloss.Color("#76946a")
	Error   = lipgloss.Color("#c34043")
)

// MutedMessageStyles styles for muted message.
var MutedMessageStyles = lipgloss.NewStyle().Foreground(TextMuted)

// LabelStyles styles for label in key value pair.
var LabelStyles = lipgloss.NewStyle().Foreground(TextMuted).MarginRight(2)

// ValueStyles styles for value in key value pair.
var ValueStyles = lipgloss.NewStyle()

// BottomBorder renders bottom border in text muted color.
var BottomBorder = lipgloss.NewStyle().Border(lipgloss.NormalBorder(), false, false, true, false).BorderForeground(TextMuted)
