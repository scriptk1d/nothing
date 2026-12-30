// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package desktop

import "sync/atomic"

// TransparentCanvasGTKCSS clears desktop user GTK4 theme backgrounds, borders,
// shadows, and corner radii on transparent floating panel windows when running
// on unmanaged Wayland compositors that require a fixed-canvas surface.
const TransparentCanvasGTKCSS = `
window.mygo-transparent,
window.mygo-transparent.background,
window.mygo-transparent.csd,
window.mygo-transparent.solid-csd,
window.mygo-transparent > contents,
window.mygo-transparent > box,
window.mygo-transparent box,
window.mygo-transparent graphicsoffload,
window.mygo-transparent widget {
	background: none;
	background-color: transparent;
	background-image: none;
	box-shadow: none;
	border: none;
	outline: none;
	border-radius: 0;
}
`

// ApplyTransparentCanvasGTKCSS installs TransparentCanvasGTKCSS onto the global
// desktop theme stylesheet before App.Run starts.
func ApplyTransparentCanvasGTKCSS() error {
	return Theme.SetGTKCSS(TransparentCanvasGTKCSS)
}

// PanelWindowOptions configures a floating launcher or quick-action panel window
// with an explicit initial top-left coordinate anchor so window managers never
// fall back to screen-center initial placement.
type PanelWindowOptions struct {
	WindowOptions
	InitialX int
	InitialY int
}

// NewPanelWindow creates a floating panel window whose initial top-left corner
// is explicitly anchored at (InitialX, InitialY) rather than centered by default.
func NewPanelWindow(opts PanelWindowOptions) *Window {
	wo := opts.WindowOptions
	wo.Panel = true
	wo.SkipTaskbar = true
	wo.AlwaysOnTop = true
	pt := Point{X: opts.InitialX, Y: opts.InitialY}
	wo.Position = &pt
	return NewWindow(wo)
}

// PanelPresentOptions describes a single summon, reposition, or inactive preview
// request executed by PanelPresenter.Present.
type PanelPresentOptions struct {
	X         int
	Y         int
	Width     int
	Height    int
	Focus     bool
	KeepAbove bool
	OnReady   func()
}

// PanelPresenter coordinates deterministic, zero-drift summoning, live repositioning,
// dynamic height resizing, inactive previewing, and hiding for a floating panel window
// across X11, Wayland (gtk4-layer-shell, KWin/Hyprland/Sway, and fallback compositors),
// Windows, and macOS.
type PanelPresenter struct {
	win      *Window
	title    string
	setCloak func(cloaked bool)
	showSeq  atomic.Uint64
}

// NewPanelPresenter creates a deterministic panel presenter bound to win.
func NewPanelPresenter(win *Window, title string, setCloak func(cloaked bool)) *PanelPresenter {
	if title == "" && win != nil && !win.IsDestroyed() {
		title = win.Title()
	}
	return &PanelPresenter{
		win:      win,
		title:    title,
		setCloak: setCloak,
	}
}

// Present positions and displays the panel window directly at (opts.X, opts.Y).
// On Wayland compositors without gtk4-layer-shell (KDE Plasma KWin, Hyprland, Sway),
// the compositor placement rule is installed synchronously before mapping so Frame 0
// always renders directly at (opts.X, opts.Y) without center flashing or post-map drift.
func (p *PanelPresenter) Present(opts PanelPresentOptions) {
	if p == nil || p.win == nil || p.win.IsDestroyed() {
		return
	}
	win := p.win
	wasVisible := win.IsVisible()
	fixedCanvas := UseFixedPanelCanvas()
	compositorMove := NeedsWaylandCompositorMove()
	p.showSeq.Add(1)

	if p.setCloak != nil {
		p.setCloak(false)
	}
	if win.Opacity() < 1 {
		win.SetOpacity(1)
	}

	applyLocalBounds := func() {
		switch {
		case fixedCanvas:
			win.SetPosition(opts.X, opts.Y)
		case opts.Width > 0 && opts.Height > 0:
			win.SetBounds(Rectangle{X: opts.X, Y: opts.Y, Width: opts.Width, Height: opts.Height})
		default:
			win.SetPosition(opts.X, opts.Y)
		}
	}

	applyLocalBounds()

	if compositorMove {
		if !wasVisible {
			EnsureWaylandPanelRule(p.title, opts.X, opts.Y, opts.Width, opts.Height, opts.KeepAbove)
		} else {
			UpdateWaylandPanelPosition(p.title, opts.X, opts.Y, opts.Width, opts.Height, opts.KeepAbove)
		}
	}

	if opts.Focus {
		win.Show()
		win.Focus()
	} else if !wasVisible {
		win.ShowInactive()
	}
	win.Invalidate()

	if !compositorMove && !fixedCanvas {
		applyLocalBounds()
	}
	if opts.OnReady != nil {
		opts.OnReady()
	}
}

// MoveAndResize updates the panel's coordinates and/or dimensions without changing
// focus or visibility. When positionChanged is false on Wayland compositor-managed
// surfaces, only the client surface size is updated so typing never triggers D-Bus IPC.
func (p *PanelPresenter) MoveAndResize(x, y, width, height int, keepAbove, positionChanged bool) {
	if p == nil || p.win == nil || p.win.IsDestroyed() {
		return
	}
	win := p.win
	if UseFixedPanelCanvas() {
		if width > 0 && height > 0 {
			win.SetInputRegion([]Rectangle{{X: 0, Y: 0, Width: width, Height: height}})
		}
		if positionChanged {
			win.SetPosition(x, y)
		}
		return
	}
	if NeedsWaylandCompositorMove() {
		if width > 0 && height > 0 {
			win.SetSize(width, height)
		}
		if positionChanged {
			if win.IsVisible() {
				UpdateWaylandPanelPosition(p.title, x, y, width, height, keepAbove)
			} else {
				UpdateWaylandPanelPosition(p.title, x, y, width, height, keepAbove)
			}
		}
		return
	}
	if width > 0 && height > 0 {
		win.SetBounds(Rectangle{X: x, Y: y, Width: width, Height: height})
	} else if positionChanged {
		win.SetPosition(x, y)
	}
}

// Hide dismisses the panel window cleanly.
func (p *PanelPresenter) Hide() {
	if p == nil {
		return
	}
	p.showSeq.Add(1)
	if p.win != nil && !p.win.IsDestroyed() {
		p.win.Hide()
		if p.setCloak != nil {
			p.setCloak(false)
		}
		if p.win.Opacity() < 1 {
			p.win.SetOpacity(1)
		}
	}
}

// SyncRule pre-registers or updates the compositor placement rule for (x, y)
// while the panel is hidden so the next summon maps in 0ns without D-Bus latency.
func (p *PanelPresenter) SyncRule(x, y int, keepAbove bool) {
	if p == nil || p.title == "" {
		return
	}
	SyncWaylandPlacementRule(p.title, x, y, keepAbove)
}
