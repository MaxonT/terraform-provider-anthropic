// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

//go:build !linux

package tfcompat

import "os/exec"

func reaped(*exec.Cmd) {}
