// Package main is heart of the app.
package main

import (
	"fmt"
	"log/slog"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/wojtek0123/lighthouse-tui/internal/store"
	"github.com/wojtek0123/lighthouse-tui/internal/ui"
)

func main() {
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

	err = store.CreateDir(dir)

	if err != nil {
		return fmt.Errorf("failed to create app default directory %w", err)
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

	model, err := ui.InitialModel(sStore, rStore)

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
