//go:build !windows

package hmaxema

import "os/exec"

func hideSidecarWindow(_ *exec.Cmd) {}
