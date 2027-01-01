package report

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
)

func setupCancel(cmd *exec.Cmd) {
	cmd.Cancel = func() error {
		err := exec.Command("taskkill", "/T", "/F", "/PID",
			strconv.Itoa(cmd.Process.Pid)).Run()
		if err == nil {
			return nil
		}
		// taskkill exits with 128 when the process is not found
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 128 {
			return os.ErrProcessDone
		}
		return fmt.Errorf("lighthouse cancel: %w", err)
	}
}

// No-op: Cancel already runs taskkill /T /F. Once the parent has
// exited, taskkill can't find its tree by PID, and the PID may be reused.
func killLeftovers(cmd *exec.Cmd) {}
