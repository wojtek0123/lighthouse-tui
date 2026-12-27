package ui

import "runtime/debug"

const (
	yellow = "\033[38;5;221m"
	white  = "\033[97m"
	teal   = "\033[38;5;80m"
	dim    = "\033[38;5;110m"
	reset  = "\033[0m"
)

const logo = white + "             ▄█▄\n" +
	white + "           ▄█████▄\n" +
	yellow + "     ░░▒▒▓▓" + white + "█" + yellow + "█████" + white + "█" + yellow + "▓▓▒▒░░\n" +
	white + "           █" + yellow + "█████" + white + "█\n" +
	white + "         ███████████\n" +
	teal + "           ███████\n" +
	white + "           ███████\n" +
	teal + "          █████████\n" +
	white + "          █████████\n" +
	teal + "     ███████████████████\n" +
	white + "    l i g h t h o u s e" + yellow + " _\n" +
	dim + "unofficial TUI for Lighthouse" + reset + "\n"

const smallLogo = white + "       ▄█▄\n" +
	white + "     ▄█████▄\n" +
	yellow + "  ░▒▓" + white + "█" + yellow + "█████" + white + "█" + yellow + "▓▒░\n" +
	white + "    █████████\n" +
	teal + "      █████\n" +
	white + "     ███████\n" +
	teal + "   ███████████\n" +
	white + "   lighthouse" + yellow + "_\n" +
	dim + "an unofficial TUI" + reset + "\n"

var version = ""

func getVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "dev"
}
