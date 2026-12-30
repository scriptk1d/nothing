// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

//go:build !(linux && !android && (amd64 || arm64 || loong64))

package desktop

// LinuxDesktopEntryOptions optionally configures user .desktop file creation on Linux.
type LinuxDesktopEntryOptions struct {
	Slug        string
	Name        string
	GenericName string
	Comment     string
	Categories  string
}

// PrepareLinuxRuntime is a no-op outside desktop Linux.
func PrepareLinuxRuntime(_ ...LinuxDesktopEntryOptions) {}

// UseFixedPanelCanvas reports false outside desktop Linux.
func UseFixedPanelCanvas() bool { return false }

// HasWaylandLayerShell reports false outside desktop Linux.
func HasWaylandLayerShell() bool { return false }

// NeedsWaylandCompositorMove reports false outside desktop Linux.
func NeedsWaylandCompositorMove() bool { return false }

// RegisterLinuxIconTheme is a no-op outside desktop Linux.
func RegisterLinuxIconTheme(_, _ string) {}

// SetWindowIconName is a no-op outside desktop Linux.
func SetWindowIconName(_ *Window, _ string) {}

// SyncWaylandPlacementRule is a no-op outside desktop Linux.
func SyncWaylandPlacementRule(_ string, _, _ int, _ bool) {}

// PrimeWaylandPlacementRule is a no-op outside desktop Linux.
func PrimeWaylandPlacementRule(_ string, _, _ int, _ bool) {}

// PlaceWaylandWindowAsync invokes onReady immediately outside desktop Linux.
func PlaceWaylandWindowAsync(_ string, _, _ int, _ bool, onReady func()) {
	if onReady != nil {
		onReady()
	}
}

// CleanupWaylandPlacement is a no-op outside desktop Linux.
func CleanupWaylandPlacement() {}

// SetWaylandWindowKeepAbove is a no-op outside desktop Linux.
func SetWaylandWindowKeepAbove(_ string, _ bool) {}

// MoveWaylandWindow is a no-op outside desktop Linux.
func MoveWaylandWindow(_ string, _, _ int) {}

// QueryWaylandWindowPos returns false outside desktop Linux.
func QueryWaylandWindowPos(_ string) (int, int, bool) { return 0, 0, false }

// QueryWaylandCursorPos returns false outside desktop Linux.
func QueryWaylandCursorPos() (int, int, bool) { return 0, 0, false }

// ResetLinuxPortalShortcut is a no-op outside desktop Linux.
func ResetLinuxPortalShortcut(_, _ string) {}
