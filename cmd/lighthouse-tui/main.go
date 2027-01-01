// Package main is the entry point of lighthouse-tui.
package main

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime/debug"

	tea "charm.land/bubbletea/v2"
	"github.com/wojtek0123/lighthouse-tui/internal/store"
	"github.com/wojtek0123/lighthouse-tui/internal/ui"
)

// Set by GoReleaser via ldflags.
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func getVersion() string {
	if version != "dev" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return version
}

func versionInfo() string {
	return fmt.Sprintf("%s (commit %.7s, date %s)", getVersion(), commit, date)
}

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Println("lighthouse-tui", versionInfo())
		return
	}

	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "fatal:", err)
		os.Exit(1)
	}
}

func run() (err error) {
	dir, err := store.DefaultDir()
	if err != nil {
		return fmt.Errorf("get default dir: %w", err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create data dir: %w", err)
	}

	f, err := tea.LogToFile(filepath.Join(dir, "debug.log"), "debug")
	if err != nil {
		return fmt.Errorf("open log file: %w", err)
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("close log file: %w", cerr)
		}
	}()

	summaries, err := store.NewSummaryStore(dir)
	if err != nil {
		return fmt.Errorf("create summary store: %w", err)
	}
	defer func() {
		if cerr := summaries.Close(); cerr != nil {
			slog.Error("closing summary store", "err", cerr)
		}
	}()

	reports, err := store.NewReportStore(dir)
	if err != nil {
		return fmt.Errorf("create report store: %w", err)
	}
	defer func() {
		if cerr := reports.Close(); cerr != nil {
			slog.Error("closing report store", "err", cerr)
		}
	}()

	model, err := ui.InitialModel(getVersion(), summaries, reports)
	if err != nil {
		return fmt.Errorf("initial model: %w", err)
	}

	if _, err := tea.NewProgram(model).Run(); err != nil {
		return fmt.Errorf("run program: %w", err)
	}
	return nil
}
