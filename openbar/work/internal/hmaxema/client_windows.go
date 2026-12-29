//go:build windows

package hmaxema

import (
	"os/exec"
	"syscall"
)

func hideSidecarWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}
