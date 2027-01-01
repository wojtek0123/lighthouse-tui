// Package main is heart of the app.
package main

import (
	"fmt"
	"log/slog"
	"os"
	"runtime/debug"

	tea "charm.land/bubbletea/v2"
	"github.com/wojtek0123/lighthouse-tui/internal/store"
	"github.com/wojtek0123/lighthouse-tui/internal/ui"
)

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

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Println("lighthouse-tui", getVersion())
		return
	}

	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "fatal:", err)
		os.Exit(1)
	}
}

func run() (err error) {
	f, err := tea.LogToFile("debug.log", "debug")
	if err != nil {
		return fmt.Errorf("open log file: %w", err)
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("close log file: %w", cerr)
		}
	}()

	dir, err := store.DefaultDir()

	if err != nil {
		return fmt.Errorf("failed to get default dir %w", err)
	}

	sStore, err := store.NewSummaryStore(dir)

	if err != nil {
		return fmt.Errorf("create summary store: %w", err)
	}

	defer func() {
		if err := sStore.Close(); err != nil {
			slog.Error("closing summary store", "err", err)
		}
	}()

	rStore, err := store.NewReportStore(dir)

	if err != nil {
		return fmt.Errorf("create report store: %w", err)
	}

	defer func() {
		if err := rStore.Close(); err != nil {
			slog.Error("closing summary store", "err", err)
		}
	}()

	model, err := ui.InitialModel(version, sStore, rStore)

	if err != nil {
		return fmt.Errorf("initial model: %w", err)
	}

	p := tea.NewProgram(model)

	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running program: %v\n", err)
		return fmt.Errorf("error running program %w: ", err)
	}

	return nil
}
