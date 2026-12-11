package report

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"
)

const exampleURL = "https://example.com"

func killGroup(pid int) error {
	err := syscall.Kill(-pid, syscall.SIGKILL)
	if errors.Is(err, syscall.ESRCH) {
		return os.ErrProcessDone
	}
	return err
}

func runTestLighthouse(ctx context.Context, url string) ([]byte, error) {
	return run(ctx, killGroup, "npx", "lighthouse", url,
		"--quiet", "--output=json", "--chrome-flags=--headless=new")
}

func run(ctx context.Context, kill func(int) error, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...) // #nosec G204
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = time.Second

	var cancelErr error
	cmd.Cancel = func() error {
		cancelErr = kill(cmd.Process.Pid)
		return cancelErr
	}

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("run %s: %w", name, errors.Join(ctx.Err(), cancelErr, err))
	}
	return output, nil
}

func Test_runLighthouse(t *testing.T) {
	t.Run("generate report", func(t *testing.T) {
		ctx, _ := context.WithCancel(context.Background())
		output, err := RunLighthouse(ctx, exampleURL)

		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if output == nil {
			t.Fatalf("expected get data, but got nil")
		}
	})

	t.Run("cancels report", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel() // cleanup

		timer := time.AfterFunc(2*time.Second, cancel)
		defer timer.Stop()

		start := time.Now()
		output, err := RunLighthouse(ctx, exampleURL)

		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
		if output != nil {
			t.Fatalf("expected nil output, got %d bytes", len(output))
		}
		if elapsed := time.Since(start); elapsed > 5*time.Second {
			t.Fatalf("cancellation took too long: %s", elapsed)
		}
	})

	t.Run("invalid url", func(t *testing.T) {
		output, err := RunLighthouse(context.Background(), "invalid.url")

		if err == nil {
			t.Fatalf("expected get error, but got nil")
		}
		if output != nil {
			t.Fatalf("expected get nil, but got %v", output)
		}
	})

	t.Run("reports failed cancel", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		timer := time.AfterFunc(200*time.Millisecond, cancel)
		defer timer.Stop()

		killErr := errors.New("kill failed")
		fakeKill := func(int) error { return killErr }

		start := time.Now()
		_, err := run(ctx, fakeKill, "sleep", "30")

		if !errors.Is(err, killErr) {
			t.Fatalf("expected kill error, got %v", err)
		}
		if elapsed := time.Since(start); elapsed > 5*time.Second {
			t.Fatalf("WaitDelay did not stop the process: %s", elapsed)
		}
	})
}
