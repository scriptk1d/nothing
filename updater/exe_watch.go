// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package updater

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type startupExeSnapshot struct {
	cleanPath string
	size      int64
	modNano   int64
	valid     bool
}

var initialExeSnap startupExeSnapshot

func init() {
	rawExe, err := os.Executable()
	if err != nil || strings.TrimSpace(rawExe) == "" {
		return
	}
	clean := CleanExecutablePath(rawExe)
	if resolved, rErr := filepath.EvalSymlinks(clean); rErr == nil && strings.TrimSpace(resolved) != "" {
		clean = CleanExecutablePath(resolved)
	}
	st, sErr := os.Stat(clean)
	if sErr != nil || st.IsDir() {
		return
	}
	initialExeSnap = startupExeSnapshot{
		cleanPath: clean,
		size:      st.Size(),
		modNano:   st.ModTime().UnixNano(),
		valid:     true,
	}
}

// CleanExecutablePath strips Linux kernel's trailing " (deleted)" marker from /proc/self/exe paths.
func CleanExecutablePath(p string) string {
	s := strings.TrimSpace(p)
	s = strings.TrimSuffix(s, " (deleted)")
	return strings.TrimSpace(s)
}

// HasInstalledBinaryChangedSinceStartup reports whether the on-disk executable has been replaced or
// upgraded since the current process started, returning the relaunch binary path when changed is true.
func HasInstalledBinaryChangedSinceStartup() (changed bool, relaunchBin string) {
	if !initialExeSnap.valid || initialExeSnap.cleanPath == "" {
		return false, ""
	}
	if runtime.GOOS == "linux" {
		if linkTarget, lErr := os.Readlink("/proc/self/exe"); lErr == nil && strings.HasSuffix(linkTarget, " (deleted)") {
			return true, initialExeSnap.cleanPath
		}
	}
	st, err := os.Stat(initialExeSnap.cleanPath)
	if err != nil || st.IsDir() {
		return false, ""
	}
	if st.Size() != initialExeSnap.size || st.ModTime().UnixNano() != initialExeSnap.modNano {
		return true, initialExeSnap.cleanPath
	}
	return false, ""
}
