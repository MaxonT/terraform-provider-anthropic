// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package tfcompat

import (
	"os/exec"
	"syscall"
)

// reaped has the kernel kill the provider when the process hosting it dies
// without the chance to — a test binary hitting its -timeout, a kill -9.
func reaped(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL} }
