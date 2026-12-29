// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

//go:build !windows

package autostart

import "os/exec"

func hideConsoleWindow(_ *exec.Cmd) {}
