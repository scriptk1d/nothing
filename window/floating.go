// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package window

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SubWindowSpec configures a newly opened floating sub-window.
type SubWindowSpec struct {
	ID        string
	Title     string
	Badge     string
	Icon      *ui.SVG
	X         float32
	Y         float32
	Width     float32
	Height    float32
	MinWidth  float32
	MinHeight float32
}

// SubWindow holds fine-grained reactive geometry and state for one floating sub-window.
// Separate signals for X/Y/Width/Height enable smooth pointer dragging and resizing
// without remounting the window body or losing pointer capture.
type SubWindow struct {
	ID        string
	Title     *ui.Signal[string]
	Badge     string
	Icon      *ui.SVG
	X         *ui.Signal[float32]
	Y         *ui.Signal[float32]
	Width     *ui.Signal[float32]
	Height    *ui.Signal[float32]
	MinWidth  float32
	MinHeight float32
	Shaded    *ui.Signal[bool]
	Maximized *ui.Signal[bool]
}

// Manager tracks z-ordered floating sub-windows inside a container or desktop workbench.
type Manager struct {
	Windows *ui.Signal[[]*SubWindow]
	ZOrder  *ui.Signal[[]string]
	Active  *ui.Signal[string]
}

// NewManager creates a reactive floating sub-window manager.
func NewManager() *Manager {
	return &Manager{
		Windows: ui.NewSignalFunc([]*SubWindow{}, nil),
		ZOrder:  ui.NewSignalFunc([]string{}, nil),
		Active:  ui.NewSignal(""),
	}
}

// Open creates or focuses a floating sub-window. If X/Y are 0, it cascades automatically.
func (m *Manager) Open(spec SubWindowSpec) *SubWindow {
	if m == nil || spec.ID == "" {
		return nil
	}
	if existing := m.Find(spec.ID); existing != nil {
		if spec.Title != "" {
			existing.Title.Set(spec.Title)
		}
		existing.Shaded.Set(false)
		m.BringToFront(spec.ID)
		return existing
	}

	cur := m.Windows.Peek()
	cascade := float32(len(cur)%5) * 28
	x := spec.X
	y := spec.Y
	if x <= 0 {
		x = 36 + cascade
	}
	if y <= 0 {
		y = 24 + cascade
	}
	w := spec.Width
	if w <= 0 {
		w = 380
	}
	h := spec.Height
	if h <= 0 {
		h = 260
	}
	minW := spec.MinWidth
	if minW <= 0 {
		minW = 240
	}
	minH := spec.MinHeight
	if minH <= 0 {
		minH = 140
	}

	sw := &SubWindow{
		ID:        spec.ID,
		Title:     ui.NewSignal(spec.Title),
		Badge:     spec.Badge,
		Icon:      spec.Icon,
		X:         ui.NewSignal(x),
		Y:         ui.NewSignal(y),
		Width:     ui.NewSignal(w),
		Height:    ui.NewSignal(h),
		MinWidth:  minW,
		MinHeight: minH,
		Shaded:    ui.NewSignal(false),
		Maximized: ui.NewSignal(false),
	}

	next := make([]*SubWindow, len(cur)+1)
	copy(next, cur)
	next[len(cur)] = sw
	m.Windows.Set(next)
	m.BringToFront(spec.ID)
	return sw
}

// Find returns the floating sub-window with id, or nil if not open.
func (m *Manager) Find(id string) *SubWindow {
	if m == nil {
		return nil
	}
	for _, sw := range m.Windows.Peek() {
		if sw.ID == id {
			return sw
		}
	}
	return nil
}

// BringToFront moves id to the top of the z-order stack and marks it active.
func (m *Manager) BringToFront(id string) {
	if m == nil || id == "" {
		return
	}
	cur := m.ZOrder.Peek()
	next := make([]string, 0, len(cur)+1)
	for _, k := range cur {
		if k != id {
			next = append(next, k)
		}
	}
	next = append(next, id)
	m.ZOrder.Set(next)
	m.Active.Set(id)
}

// Close removes a floating sub-window from the manager.
func (m *Manager) Close(id string) {
	if m == nil || id == "" {
		return
	}
	cur := m.Windows.Peek()
	next := make([]*SubWindow, 0, len(cur))
	for _, sw := range cur {
		if sw.ID != id {
			next = append(next, sw)
		}
	}
	m.Windows.Set(next)

	curZ := m.ZOrder.Peek()
	nextZ := make([]string, 0, len(curZ))
	for _, k := range curZ {
		if k != id {
			nextZ = append(nextZ, k)
		}
	}
	m.ZOrder.Set(nextZ)
	if m.Active.Peek() == id {
		if len(nextZ) > 0 {
			m.Active.Set(nextZ[len(nextZ)-1])
		} else {
			m.Active.Set("")
		}
	}
}

// CloseAll closes every floating sub-window managed by m.
func (m *Manager) CloseAll() {
	if m == nil {
		return
	}
	m.Windows.Set([]*SubWindow{})
	m.ZOrder.Set([]string{})
	m.Active.Set("")
}

// Cascade neatly arranges all open floating sub-windows along a stepped diagonal.
func (m *Manager) Cascade(startX, startY, step float32) {
	if m == nil {
		return
	}
	if startX <= 0 {
		startX = 32
	}
	if startY <= 0 {
		startY = 24
	}
	if step <= 0 {
		step = 28
	}
	for i, sw := range m.Windows.Peek() {
		sw.Maximized.Set(false)
		sw.Shaded.Set(false)
		sw.X.Set(startX + float32(i)*step)
		sw.Y.Set(startY + float32(i)*step)
	}
}

// ToggleShade rolls a floating sub-window up into its titlebar or restores it.
func (m *Manager) ToggleShade(id string) {
	if sw := m.Find(id); sw != nil {
		sw.Shaded.Update(func(v bool) bool { return !v })
	}
}

// ToggleMaximize maximizes or restores a floating sub-window within its host container.
func (m *Manager) ToggleMaximize(id string) {
	if sw := m.Find(id); sw != nil {
		sw.Shaded.Set(false)
		sw.Maximized.Update(func(v bool) bool { return !v })
	}
}

// RenderLayer mounts the z-ordered floating sub-windows overlay inside a Relative container.
// renderBody is invoked to render the inner content of each open sub-window.
func RenderLayer(mgr *Manager, renderBody func(sw *SubWindow)) {
	if mgr == nil {
		return
	}
	ui.Box().
		PassThrough(true).
		Style(
			s.Position(s.Absolute),
			s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
		).
		Children(func() {
			ui.Dynamic(func() {
				zorder := mgr.ZOrder.Get()
				for _, id := range zorder {
					sw := mgr.Find(id)
					if sw != nil {
						renderSingleSubWindow(mgr, sw, renderBody)
					}
				}
			})
		})
}

func renderSingleSubWindow(mgr *Manager, sw *SubWindow, renderBody func(sw *SubWindow)) {
	var dragActive bool
	var dragStartX, dragStartY float32
	var dragOrigX, dragOrigY float32

	var resizeActive bool
	var resStartX, resStartY float32
	var resOrigW, resOrigH float32

	ui.Column().
		PassThrough(false).
		OnPressInside(func() {
			mgr.BringToFront(sw.ID)
		}).
		Style(
			s.Position(s.Absolute),
			s.Radius(8),
			s.Background(s.Palette.Surface),
			s.Shadow(s.BoxShadow{Y: 12, Blur: 32, Color: s.RGBA(0, 0, 0, 0.42)}),
			s.Overflow(s.Clip),
			s.Dynamic(func() s.Attr {
				active := mgr.Active.Get() == sw.ID
				borderCol := s.Palette.BorderStrong
				if active {
					borderCol = s.Palette.Accent.Alpha(0.75)
				}
				if sw.Maximized.Get() {
					if sw.Shaded.Get() {
						return s.Of(
							s.Left(8), s.Top(8), s.Right(8), s.Width(s.Auto), s.Height(32),
							s.BorderWidth(1.5), s.BorderColor(borderCol),
						)
					}
					return s.Of(
						s.Left(8), s.Top(8), s.Right(8), s.Bottom(8), s.Width(s.Auto), s.Height(s.Auto),
						s.BorderWidth(1.5), s.BorderColor(borderCol),
					)
				}
				x := sw.X.Get()
				y := sw.Y.Get()
				w := sw.Width.Get()
				h := sw.Height.Get()
				if sw.Shaded.Get() {
					h = 32
				}
				return s.Of(
					s.Left(x), s.Top(y), s.Width(w), s.Height(h),
					s.BorderWidth(1.5), s.BorderColor(borderCol),
				)
			}),
		).
		Children(func() {
			// Draggable Titlebar
			ui.Row().
				OnPointer(func(ev ui.PointerEvent) {
					switch ev.Kind {
					case ui.PointerPress:
						if ev.Button == 0 {
							mgr.BringToFront(sw.ID)
							if ev.Clicks >= 2 {
								mgr.ToggleMaximize(sw.ID)
								dragActive = false
								return
							}
							if sw.Maximized.Peek() {
								return
							}
							dragActive = true
							dragStartX = ev.Window.X
							dragStartY = ev.Window.Y
							dragOrigX = sw.X.Peek()
							dragOrigY = sw.Y.Peek()
						}
					case ui.PointerMove:
						if dragActive {
							nx := max(float32(4), dragOrigX+(ev.Window.X-dragStartX))
							ny := max(float32(4), dragOrigY+(ev.Window.Y-dragStartY))
							sw.X.Set(nx)
							sw.Y.Set(ny)
						}
					case ui.PointerRelease, ui.PointerCancel:
						dragActive = false
					}
				}).
				Style(
					s.Width(s.Fill),
					s.Height(32),
					s.Padding(0, 6, 0, 10),
					s.Gap(6),
					s.Align(s.Center),
					s.Background(s.Palette.Background),
					s.BorderWidth(0, 0, 1, 0),
					s.BorderColor(s.Palette.Border),
					s.Cursor(s.CursorGrab),
					s.Shrink(0),
				).
				Children(func() {
					if sw.Icon != nil {
						ui.Icon(sw.Icon).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.Accent))
					}
					ui.Text(func() string { return sw.Title.Get() }).Style(
						s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true),
					)
					if sw.Badge != "" {
						ui.Text(sw.Badge).Style(
							s.FontSize(9.5),
							s.TextColor(s.Palette.Accent),
							s.Background(s.Palette.Accent.Alpha(0.14)),
							s.Padding(1, 5),
							s.Radius(3),
							s.SingleLine(true),
						)
					}
					ui.Spacer()

					// Shade / Roll-up button
					subWinHeaderBtn("Shade", svgChevronUp, func() {
						mgr.ToggleShade(sw.ID)
					})
					// Maximize / Restore button
					ui.Dynamic(func() {
						ic := svgWinMaximize
						if sw.Maximized.Get() {
							ic = svgWinRestore
						}
						subWinHeaderBtn("Maximize", ic, func() {
							mgr.ToggleMaximize(sw.ID)
						})
					})
					// Close button
					subWinHeaderBtn("Close", svgClose, func() {
						mgr.Close(sw.ID)
					})
				})

			// Window Body + Bottom-Right Resize Grip
			ui.Show(func() bool { return !sw.Shaded.Get() }, func() {
				ui.Box().Style(
					s.Width(s.Fill), s.Grow(1), s.MinHeight(0),
					s.Position(s.Relative), s.Overflow(s.Clip),
				).Children(func() {
					if renderBody != nil {
						renderBody(sw)
					}

					// Bottom-right corner resize handle
					ui.Box().
						OnPointer(func(ev ui.PointerEvent) {
							switch ev.Kind {
							case ui.PointerPress:
								if ev.Button == 0 && !sw.Maximized.Peek() {
									mgr.BringToFront(sw.ID)
									resizeActive = true
									resStartX = ev.Window.X
									resStartY = ev.Window.Y
									resOrigW = sw.Width.Peek()
									resOrigH = sw.Height.Peek()
								}
							case ui.PointerMove:
								if resizeActive {
									nw := max(sw.MinWidth, resOrigW+(ev.Window.X-resStartX))
									nh := max(sw.MinHeight, resOrigH+(ev.Window.Y-resStartY))
									sw.Width.Set(nw)
									sw.Height.Set(nh)
								}
							case ui.PointerRelease, ui.PointerCancel:
								resizeActive = false
							}
						}).
						Style(
							s.Position(s.Absolute),
							s.Right(0), s.Bottom(0),
							s.Width(14), s.Height(14),
							s.Cursor(s.CursorPointer),
						).
						Draw(func(p *ui.Painter, r ui.Rect) {
							col := s.RGBA(148, 163, 184, 0.45)
							var grip ui.Path
							grip.MoveTo(r.X+r.W-3, r.Y+r.H-9)
							grip.LineTo(r.X+r.W-9, r.Y+r.H-3)
							grip.MoveTo(r.X+r.W-3, r.Y+r.H-5)
							grip.LineTo(r.X+r.W-5, r.Y+r.H-3)
							p.StrokePath(&grip, 1.2, col)
						})
				})
			})
		})
}

func subWinHeaderBtn(tip string, ic *ui.SVG, onClick func()) {
	ui.ButtonBase().
		Label(tip).
		Tooltip(tip).
		OnClick(onClick).
		Style(
			s.Width(22), s.Height(22), s.Radius(4),
			s.Align(s.Center), s.Justify(s.Center),
			s.TextColor(s.Palette.TextMuted),
			s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
			s.Cursor(s.CursorPointer),
			s.Shrink(0),
		).
		Children(func() {
			ui.Icon(ic).Style(s.Width(11), s.Height(11))
		})
}
