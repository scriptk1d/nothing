// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package desktop

import (
	"sync"
	"sync/atomic"
)

// TransparentCanvasGTKCSS clears desktop user GTK4 theme backgrounds, borders,
// shadows, and corner radii on transparent floating panel windows so fixed-canvas
// Wayland surfaces never paint theme chrome outside the active panel region.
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

// PanelPresenter coordinates zero-flash, zero-jump summoning, live repositioning,
// inactive previewing, and hiding for a floating panel window across X11, Wayland
// (both gtk4-layer-shell and xdg_toplevel compositors), Windows, and macOS.
type PanelPresenter struct {
	win      *Window
	title    string
	setCloak func(cloaked bool)
	showSeq  atomic.Uint64
}

// NewPanelPresenter creates a zero-flash presenter bound to win.
// setCloak is retained for backward compatibility and kept uncloaked so GPU
// graphics-offload surfaces always render on their initial map commit.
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

// Present positions and displays the panel window directly at (opts.X, opts.Y)
// without transient opacity-0 surface suppression that would break GTK4 Wayland
// GtkGraphicsOffload scanout.
func (p *PanelPresenter) Present(opts PanelPresentOptions) {
	if p == nil || p.win == nil || p.win.IsDestroyed() {
		return
	}
	win := p.win
	wasVisible := win.IsVisible()
	fixedCanvas := UseFixedPanelCanvas()
	compositorMove := fixedCanvas && NeedsWaylandCompositorMove()
	seq := p.showSeq.Add(1)

	if p.setCloak != nil {
		p.setCloak(false)
	}
	if win.Opacity() < 1 {
		win.SetOpacity(1)
	}

	if fixedCanvas {
		win.SetPosition(opts.X, opts.Y)
	} else if opts.Width > 0 && opts.Height > 0 {
		win.SetBounds(Rectangle{X: opts.X, Y: opts.Y, Width: opts.Width, Height: opts.Height})
	} else {
		win.SetPosition(opts.X, opts.Y)
	}

	// Pre-prime the compositor windowAdded placement rule before mapping so
	// Wayland compositors place the surface at (opts.X, opts.Y) and hide its
	// taskbar entry on frame 0 while preserving the active xdg_activation_v1 token.
	if !wasVisible && compositorMove {
		PrimeWaylandPlacementRule(p.title, opts.X, opts.Y, opts.KeepAbove)
	}

	if opts.Focus {
		win.Show()
		win.Focus()
	} else if !wasVisible {
		win.ShowInactive()
	}
	win.Invalidate()

	if compositorMove {
		if wasVisible {
			MoveWaylandWindow(p.title, opts.X, opts.Y)
			if opts.OnReady != nil {
				opts.OnReady()
			}
			return
		}

		var once sync.Once
		finish := func() {
			if win.IsDestroyed() {
				return
			}
			win.Update(func() {
				if p.showSeq.Load() != seq || win.IsDestroyed() || !win.IsVisible() {
					return
				}
				once.Do(func() {
					if opts.OnReady != nil {
						opts.OnReady()
					}
				})
			})
		}

		PlaceWaylandWindowAsync(p.title, opts.X, opts.Y, opts.KeepAbove, finish)
		return
	}

	if !fixedCanvas {
		if opts.Width > 0 && opts.Height > 0 {
			win.SetBounds(Rectangle{X: opts.X, Y: opts.Y, Width: opts.Width, Height: opts.Height})
		} else {
			win.SetPosition(opts.X, opts.Y)
		}
	}
	if opts.OnReady != nil {
		opts.OnReady()
	}
}

// Hide dismisses the panel window and cancels any in-flight async placement callback.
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
// so future remaps land at (x, y) on frame 0.
func (p *PanelPresenter) SyncRule(x, y int, keepAbove bool) {
	if p == nil || p.title == "" {
		return
	}
	SyncWaylandPlacementRule(p.title, x, y, keepAbove)
}
