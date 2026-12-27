// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package window

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ResizeDir identifies which edge or corner of a floating sub-window is being dragged.
type ResizeDir int

const (
	ResizeNone ResizeDir = iota
	ResizeN
	ResizeS
	ResizeE
	ResizeW
	ResizeNE
	ResizeNW
	ResizeSE
	ResizeSW
)

// SnapZone identifies an OS-style edge or corner tiling region inside the host container.
type SnapZone int

const (
	SnapNone SnapZone = iota
	SnapLeft
	SnapRight
	SnapTopLeft
	SnapBottomLeft
	SnapTopRight
	SnapBottomRight
	SnapMaximize
)

// String returns a human-readable label for z.
func (z SnapZone) String() string {
	switch z {
	case SnapLeft:
		return "Left Half"
	case SnapRight:
		return "Right Half"
	case SnapTopLeft:
		return "Top-Left Quarter"
	case SnapBottomLeft:
		return "Bottom-Left Quarter"
	case SnapTopRight:
		return "Top-Right Quarter"
	case SnapBottomRight:
		return "Bottom-Right Quarter"
	case SnapMaximize:
		return "Maximize"
	default:
		return "None"
	}
}

// ComputeResizedRect calculates the new (x, y, w, h) geometry after dragging
// a sub-window edge or corner by (dx, dy), clamping to minW/minH while keeping
// the opposite edge or corner anchored.
func ComputeResizedRect(dir ResizeDir, origX, origY, origW, origH, dx, dy, minW, minH float32) (x, y, w, h float32) {
	if minW <= 0 {
		minW = 120
	}
	if minH <= 0 {
		minH = 80
	}
	x, y, w, h = origX, origY, origW, origH

	switch dir {
	case ResizeE, ResizeNE, ResizeSE:
		w = origW + dx
		if w < minW {
			w = minW
		}
	case ResizeW, ResizeNW, ResizeSW:
		right := origX + origW
		w = origW - dx
		if w < minW {
			w = minW
		}
		x = right - w
		if x < 0 {
			x = 0
			w = right
			if w < minW {
				w = minW
			}
		}
	}

	switch dir {
	case ResizeS, ResizeSE, ResizeSW:
		h = origH + dy
		if h < minH {
			h = minH
		}
	case ResizeN, ResizeNE, ResizeNW:
		bottom := origY + origH
		h = origH - dy
		if h < minH {
			h = minH
		}
		y = bottom - h
		if y < 0 {
			y = 0
			h = bottom
			if h < minH {
				h = minH
			}
		}
	}

	return x, y, w, h
}

// DetectSnapZone returns the OS-style edge or corner snap zone for a pointer
// position (localX, localY) relative to a host container of size (hostW, hostH).
func DetectSnapZone(localX, localY, hostW, hostH float32) SnapZone {
	if hostW <= 0 || hostH <= 0 {
		return SnapNone
	}
	const edgeMargin float32 = 26
	cornerBand := hostH * 0.28
	if cornerBand > 110 {
		cornerBand = 110
	}
	if cornerBand < 48 {
		cornerBand = 48
	}

	nearLeft := localX <= edgeMargin
	nearRight := localX >= hostW-edgeMargin
	nearTop := localY <= edgeMargin

	if nearLeft {
		if localY <= cornerBand {
			return SnapTopLeft
		}
		if localY >= hostH-cornerBand {
			return SnapBottomLeft
		}
		return SnapLeft
	}
	if nearRight {
		if localY <= cornerBand {
			return SnapTopRight
		}
		if localY >= hostH-cornerBand {
			return SnapBottomRight
		}
		return SnapRight
	}
	if nearTop {
		return SnapMaximize
	}
	return SnapNone
}

// SnapZoneRect computes the target (x, y, w, h) rectangle for a snap zone
// inside a host container of size (hostW, hostH) with outer/inner margin pad.
func SnapZoneRect(zone SnapZone, hostW, hostH, pad float32) (x, y, w, h float32) {
	if pad < 0 {
		pad = 8
	}
	usableW := hostW - 2*pad
	if usableW < 160 {
		usableW = 160
	}
	usableH := hostH - 2*pad
	if usableH < 120 {
		usableH = 120
	}
	halfW := (usableW - pad) / 2
	halfH := (usableH - pad) / 2

	switch zone {
	case SnapLeft:
		return pad, pad, halfW, usableH
	case SnapRight:
		return pad + halfW + pad, pad, halfW, usableH
	case SnapTopLeft:
		return pad, pad, halfW, halfH
	case SnapBottomLeft:
		return pad, pad + halfH + pad, halfW, halfH
	case SnapTopRight:
		return pad + halfW + pad, pad, halfW, halfH
	case SnapBottomRight:
		return pad + halfW + pad, pad + halfH + pad, halfW, halfH
	case SnapMaximize:
		return pad, pad, usableW, usableH
	default:
		return 0, 0, 0, 0
	}
}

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
	Minimized *ui.Signal[bool]
	Maximized *ui.Signal[bool]
	Snap      *ui.Signal[SnapZone]

	restoreX   float32
	restoreY   float32
	restoreW   float32
	restoreH   float32
	hasRestore bool
}

// Manager tracks z-ordered floating sub-windows inside a container or desktop workbench,
// including Aero Snap state and native OS window detachment/docking.
type Manager struct {
	Windows     *ui.Signal[[]*SubWindow]
	ZOrder      *ui.Signal[[]string]
	Active      *ui.Signal[string]
	SnapPreview *ui.Signal[SnapZone]
	Detached    *ui.Signal[[]*SubWindow]

	// WrapDetachedView optionally wraps the ui.View mounted inside detached native OS
	// windows (for example to bind theme and zoom signals in the new OS window).
	WrapDetachedView func(inner func())

	// OnDetach is an optional custom hook invoked when Detach is called.
	// If it returns true, Manager skips creating the default mygo.NewWindow.
	OnDetach func(sw *SubWindow) bool

	// OnDockBack is an optional notification callback invoked after a detached
	// sub-window is docked back into the in-app floating layer.
	OnDockBack func(sw *SubWindow)

	hostOriginX float32
	hostOriginY float32
	hostW       float32
	hostH       float32
	detachedOS  map[string]*mygo.Window
}

// NewManager creates a reactive floating sub-window manager.
func NewManager() *Manager {
	return &Manager{
		Windows:     ui.NewSignalFunc([]*SubWindow{}, nil),
		ZOrder:      ui.NewSignalFunc([]string{}, nil),
		Active:      ui.NewSignal(""),
		SnapPreview: ui.NewSignal(SnapNone),
		Detached:    ui.NewSignalFunc([]*SubWindow{}, nil),
		detachedOS:  make(map[string]*mygo.Window),
	}
}

// SetHostBounds explicitly updates the tracked host container dimensions (useful
// for programmatic snapping and unit testing).
func (m *Manager) SetHostBounds(w, h float32) {
	if m == nil {
		return
	}
	m.hostW = w
	m.hostH = h
}

// Open creates or focuses a floating sub-window. If X/Y are 0, it cascades automatically.
// If a window with the same ID is currently detached as a native OS window, it focuses
// that OS window instead of creating a duplicate.
func (m *Manager) Open(spec SubWindowSpec) *SubWindow {
	if m == nil || spec.ID == "" {
		return nil
	}
	if existing := m.Find(spec.ID); existing != nil {
		if spec.Title != "" {
			existing.Title.Set(spec.Title)
		}
		existing.Shaded.Set(false)
		existing.Minimized.Set(false)
		m.BringToFront(spec.ID)
		return existing
	}
	if detached := m.FindDetached(spec.ID); detached != nil {
		if spec.Title != "" {
			detached.Title.Set(spec.Title)
		}
		if osWin := m.detachedOS[spec.ID]; osWin != nil {
			osWin.Focus()
		}
		return detached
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
		Minimized: ui.NewSignal(false),
		Maximized: ui.NewSignal(false),
		Snap:      ui.NewSignal(SnapNone),
	}

	next := make([]*SubWindow, len(cur)+1)
	copy(next, cur)
	next[len(cur)] = sw
	m.Windows.Set(next)
	m.BringToFront(spec.ID)
	return sw
}

// Find returns the in-app floating sub-window with id, or nil if not open.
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

// FindDetached returns the detached sub-window with id, or nil if not detached.
func (m *Manager) FindDetached(id string) *SubWindow {
	if m == nil {
		return nil
	}
	for _, sw := range m.Detached.Peek() {
		if sw.ID == id {
			return sw
		}
	}
	return nil
}

// IsDetached reports whether id is currently popped out into a native OS window.
func (m *Manager) IsDetached(id string) bool {
	return m.FindDetached(id) != nil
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

func (m *Manager) removeFromFloating(id string) {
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

func (m *Manager) removeFromDetached(id string) *SubWindow {
	cur := m.Detached.Peek()
	var found *SubWindow
	next := make([]*SubWindow, 0, len(cur))
	for _, sw := range cur {
		if sw.ID == id {
			found = sw
		} else {
			next = append(next, sw)
		}
	}
	if found != nil {
		m.Detached.Set(next)
	}
	return found
}

// Close removes a sub-window from the manager (closing its native OS window if detached).
func (m *Manager) Close(id string) {
	if m == nil || id == "" {
		return
	}
	m.removeFromFloating(id)
	m.removeFromDetached(id)
	if osWin, ok := m.detachedOS[id]; ok {
		delete(m.detachedOS, id)
		if osWin != nil {
			osWin.Close()
		}
	}
}

// CloseAll closes every floating and detached sub-window managed by m.
func (m *Manager) CloseAll() {
	if m == nil {
		return
	}
	m.Windows.Set([]*SubWindow{})
	m.ZOrder.Set([]string{})
	m.Active.Set("")
	m.SnapPreview.Set(SnapNone)
	m.Detached.Set([]*SubWindow{})
	for id, osWin := range m.detachedOS {
		delete(m.detachedOS, id)
		if osWin != nil {
			osWin.Close()
		}
	}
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
		if sw.hasRestore {
			sw.Width.Set(sw.restoreW)
			sw.Height.Set(sw.restoreH)
			sw.hasRestore = false
		}
		sw.Maximized.Set(false)
		sw.Minimized.Set(false)
		sw.Snap.Set(SnapNone)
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

// Minimize hides a floating sub-window into the in-app bottom taskbar dock.
func (m *Manager) Minimize(id string) {
	if m == nil {
		return
	}
	sw := m.Find(id)
	if sw == nil {
		return
	}
	sw.Minimized.Set(true)
	if m.Active.Peek() == id {
		nextActive := ""
		for _, zid := range m.ZOrder.Peek() {
			if cand := m.Find(zid); cand != nil && !cand.Minimized.Peek() {
				nextActive = zid
			}
		}
		m.Active.Set(nextActive)
	}
}

// RestoreMinimized restores a minimized floating sub-window and focuses it.
func (m *Manager) RestoreMinimized(id string) {
	if m == nil {
		return
	}
	if sw := m.Find(id); sw != nil {
		sw.Minimized.Set(false)
		m.BringToFront(id)
	}
}

// ToggleMinimize minimizes or restores a floating sub-window.
func (m *Manager) ToggleMinimize(id string) {
	if sw := m.Find(id); sw != nil {
		if sw.Minimized.Peek() {
			m.RestoreMinimized(id)
		} else {
			m.Minimize(id)
		}
	}
}

// TileGrid arranges all visible (non-minimized) floating sub-windows in an even tiled grid
// across the host container (1=maximize, 2=left/right halves, 3-4=quarters, 5+=grid).
func (m *Manager) TileGrid() {
	if m == nil {
		return
	}
	visible := make([]*SubWindow, 0, len(m.Windows.Peek()))
	for _, id := range m.ZOrder.Peek() {
		if sw := m.Find(id); sw != nil && !sw.Minimized.Peek() {
			visible = append(visible, sw)
		}
	}
	n := len(visible)
	if n == 0 {
		return
	}
	if n == 1 {
		m.Snap(visible[0].ID, SnapMaximize)
		return
	}
	if n == 2 {
		m.Snap(visible[0].ID, SnapLeft)
		m.Snap(visible[1].ID, SnapRight)
		return
	}
	if n <= 4 {
		zones := []SnapZone{SnapTopLeft, SnapTopRight, SnapBottomLeft, SnapBottomRight}
		if n == 3 {
			m.Snap(visible[0].ID, SnapLeft)
			m.Snap(visible[1].ID, SnapTopRight)
			m.Snap(visible[2].ID, SnapBottomRight)
			return
		}
		for i, sw := range visible {
			m.Snap(sw.ID, zones[i])
		}
		return
	}
	hostW, hostH := m.hostW, m.hostH
	if hostW <= 0 {
		hostW = 960
	}
	if hostH <= 0 {
		hostH = 560
	}
	cols := 3
	rows := (n + cols - 1) / cols
	const pad float32 = 8
	cellW := (hostW - pad*float32(cols+1)) / float32(cols)
	cellH := (hostH - pad*float32(rows+1)) / float32(rows)
	for i, sw := range visible {
		c := i % cols
		r := i / cols
		sw.Maximized.Set(false)
		sw.Shaded.Set(false)
		sw.Snap.Set(SnapNone)
		sw.X.Set(pad + float32(c)*(cellW+pad))
		sw.Y.Set(pad + float32(r)*(cellH+pad))
		sw.Width.Set(max(sw.MinWidth, cellW))
		sw.Height.Set(max(sw.MinHeight, cellH))
	}
}

// ToggleMaximize maximizes or restores a floating sub-window within its host container.
func (m *Manager) ToggleMaximize(id string) {
	sw := m.Find(id)
	if sw == nil {
		return
	}
	if sw.Maximized.Peek() {
		m.Snap(id, SnapNone)
	} else {
		m.Snap(id, SnapMaximize)
	}
}

// Snap tiles a floating sub-window to an OS-style edge/corner zone, or restores
// its pre-snap freeform geometry when zone == SnapNone.
func (m *Manager) Snap(id string, zone SnapZone) {
	if m == nil {
		return
	}
	sw := m.Find(id)
	if sw == nil {
		return
	}
	m.BringToFront(id)

	if zone == SnapNone {
		sw.Maximized.Set(false)
		sw.Snap.Set(SnapNone)
		if sw.hasRestore {
			sw.X.Set(sw.restoreX)
			sw.Y.Set(sw.restoreY)
			sw.Width.Set(sw.restoreW)
			sw.Height.Set(sw.restoreH)
			sw.hasRestore = false
		}
		return
	}

	if !sw.hasRestore && sw.Snap.Peek() == SnapNone && !sw.Maximized.Peek() {
		sw.restoreX = sw.X.Peek()
		sw.restoreY = sw.Y.Peek()
		sw.restoreW = sw.Width.Peek()
		sw.restoreH = sw.Height.Peek()
		sw.hasRestore = true
	}

	sw.Shaded.Set(false)
	sw.Minimized.Set(false)
	if zone == SnapMaximize {
		sw.Maximized.Set(true)
		sw.Snap.Set(SnapMaximize)
		return
	}

	sw.Maximized.Set(false)
	sw.Snap.Set(zone)

	hostW, hostH := m.hostW, m.hostH
	if hostW <= 0 {
		hostW = 960
	}
	if hostH <= 0 {
		hostH = 560
	}
	rx, ry, rw, rh := SnapZoneRect(zone, hostW, hostH, 8)
	if rw < sw.MinWidth {
		rw = sw.MinWidth
	}
	if rh < sw.MinHeight {
		rh = sw.MinHeight
	}
	sw.X.Set(rx)
	sw.Y.Set(ry)
	sw.Width.Set(rw)
	sw.Height.Set(rh)
}

// Detach pops an in-app floating sub-window out into a real native OS window
// (via mygo.NewWindow). The native window includes a "Dock Back" bar so the user
// can re-dock it into the host container at any time.
func (m *Manager) Detach(id string, renderBody func(sw *SubWindow)) *mygo.Window {
	if m == nil || id == "" {
		return nil
	}
	sw := m.Find(id)
	if sw == nil {
		return m.detachedOS[id]
	}

	// Move from floating layer to detached list.
	m.removeFromFloating(id)
	curDet := m.Detached.Peek()
	nextDet := make([]*SubWindow, len(curDet)+1)
	copy(nextDet, curDet)
	nextDet[len(curDet)] = sw
	m.Detached.Set(nextDet)

	if m.OnDetach != nil && m.OnDetach(sw) {
		return nil
	}

	const barH = 34
	winW := int(sw.Width.Peek())
	if winW < int(sw.MinWidth) {
		winW = int(sw.MinWidth)
	}
	if winW < 300 {
		winW = 360
	}
	winH := int(sw.Height.Peek()) + barH
	if winH < int(sw.MinHeight)+barH {
		winH = int(sw.MinHeight) + barH
	}
	if winH < 220 {
		winH = 260
	}

	renderDetachedContent := func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Background(s.Palette.Surface),
		).Children(func() {
			// Compact Dock-Back Bar inside the native OS window
			ui.Row().Style(
				s.Width(s.Fill),
				s.Height(barH),
				s.Padding(0, 10),
				s.Gap(8),
				s.Align(s.Center),
				s.Background(s.Palette.Background),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(s.Palette.Border),
				s.Shrink(0),
			).Children(func() {
				if sw.Icon != nil {
					ui.Icon(sw.Icon).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.Accent))
				}
				ui.Text(func() string { return sw.Title.Get() }).Style(
					s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true),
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
				ui.ButtonBase().
					Label("Dock Back").
					Tooltip("Dock back into main window").
					OnClick(func() {
						m.DockBack(sw.ID)
					}).
					Style(
						s.Height(24),
						s.Padding(0, 8),
						s.Gap(5),
						s.Radius(5),
						s.Align(s.Center),
						s.Background(s.Palette.Accent.Alpha(0.14)),
						s.BorderWidth(1),
						s.BorderColor(s.Palette.Accent.Alpha(0.4)),
						s.TextColor(s.Palette.Accent),
						s.Hover(s.Background(s.Palette.Accent.Alpha(0.24))),
						s.Cursor(s.CursorPointer),
					).
					Children(func() {
						ui.Icon(svgDockIn).Style(s.Width(12), s.Height(12))
						ui.Text("Dock Back").Style(s.FontSize(11), s.FontWeight(s.Medium))
					})
			})

			// Sub-window body
			ui.Box().Style(
				s.Width(s.Fill),
				s.Grow(1),
				s.MinHeight(0),
				s.Overflow(s.Clip),
			).Children(func() {
				if renderBody != nil {
					renderBody(sw)
				}
			})
		})
	}

	osWin := mygo.NewWindow(mygo.WindowOptions{
		Title:     sw.Title.Peek(),
		Width:     winW,
		Height:    winH,
		MinWidth:  int(sw.MinWidth),
		MinHeight: int(sw.MinHeight) + barH,
		Content: ui.View(func() {
			if m.WrapDetachedView != nil {
				m.WrapDetachedView(renderDetachedContent)
			} else {
				renderDetachedContent()
			}
		}),
	})

	if osWin != nil {
		m.detachedOS[id] = osWin
		osWin.OnClosed(func() {
			// If closed via native OS close button (not via DockBack), clean up detached state.
			if m.detachedOS[id] == osWin {
				delete(m.detachedOS, id)
				m.removeFromDetached(id)
			}
		})
	}
	return osWin
}

// DockBack closes the detached native OS window (if any) and returns the sub-window
// to the in-app floating layer, bringing it to the front.
func (m *Manager) DockBack(id string) *SubWindow {
	if m == nil || id == "" {
		return nil
	}
	sw := m.removeFromDetached(id)
	if osWin, ok := m.detachedOS[id]; ok {
		delete(m.detachedOS, id)
		if osWin != nil {
			osWin.Close()
		}
	}
	if sw == nil {
		return m.Find(id)
	}

	cur := m.Windows.Peek()
	next := make([]*SubWindow, len(cur)+1)
	copy(next, cur)
	next[len(cur)] = sw
	m.Windows.Set(next)
	sw.Shaded.Set(false)
	sw.Minimized.Set(false)
	m.BringToFront(sw.ID)
	if m.OnDockBack != nil {
		m.OnDockBack(sw)
	}
	return sw
}

// DockAll returns every detached native OS window back to the in-app floating layer.
func (m *Manager) DockAll() {
	if m == nil {
		return
	}
	det := append([]*SubWindow(nil), m.Detached.Peek()...)
	for _, sw := range det {
		m.DockBack(sw.ID)
	}
}

// RenderLayer mounts the z-ordered floating sub-windows overlay inside a Relative container.
// renderBody is invoked to render the inner content of each open sub-window (and is reused
// automatically when a sub-window is popped out into a native OS window).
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
			// Host bounds tracker + live translucent Aero Snap preview overlay
			previewLayer := ui.Box().
				PassThrough(true).
				Style(
					s.Position(s.Absolute),
					s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
				).
				Draw(func(p *ui.Painter, r ui.Rect) {
					mgr.hostOriginX = r.X
					mgr.hostOriginY = r.Y
					mgr.hostW = r.W
					mgr.hostH = r.H

					zone := mgr.SnapPreview.Peek()
					if zone == SnapNone {
						return
					}
					sx, sy, sw, sh := SnapZoneRect(zone, r.W, r.H, 8)
					rect := ui.Rect{X: r.X + sx, Y: r.Y + sy, W: sw, H: sh}
					p.Fill(rect, s.RGBA(59, 130, 246, 0.16), 8)
					p.Border(rect, s.RGBA(59, 130, 246, 0.78), 2, 8)
				})
			ui.Effect(func() {
				_ = mgr.SnapPreview.Get()
				previewLayer.Repaint()
			})

			ui.Dynamic(func() {
				zorder := mgr.ZOrder.Get()
				for _, id := range zorder {
					sw := mgr.Find(id)
					if sw != nil && !sw.Minimized.Get() {
						renderSingleSubWindow(mgr, sw, renderBody)
					}
				}
			})

			// Minimized Taskbar Dock centered at the bottom of the host container
			ui.Dynamic(func() {
				wins := mgr.Windows.Get()
				minimized := make([]*SubWindow, 0, len(wins))
				for _, sw := range wins {
					if sw.Minimized.Get() {
						minimized = append(minimized, sw)
					}
				}
				if len(minimized) == 0 {
					return
				}
				ui.Row().
					PassThrough(true).
					Style(
						s.Position(s.Absolute),
						s.Left(8), s.Right(8), s.Bottom(8),
						s.Justify(s.Center),
					).
					Children(func() {
						ui.Row().
							PassThrough(false).
							Style(
								s.Padding(4, 6),
								s.Gap(6),
								s.Radius(8),
								s.Align(s.Center),
								s.Background(s.Palette.Surface),
								s.BorderWidth(1),
								s.BorderColor(s.Palette.BorderStrong),
								s.Shadow(s.BoxShadow{Y: 6, Blur: 18, Color: s.RGBA(0, 0, 0, 0.36)}),
							).
							Children(func() {
								for _, item := range minimized {
									mw := item
									ui.Row().Style(
										s.Height(24),
										s.Padding(0, 6, 0, 8),
										s.Gap(5),
										s.Radius(5),
										s.Align(s.Center),
										s.Background(s.Palette.Background),
										s.BorderWidth(1),
										s.BorderColor(s.Palette.Border),
									).Children(func() {
										ui.ButtonBase().
											Label("Restore "+mw.Title.Peek()).
											Tooltip("Restore window").
											OnClick(func() { mgr.RestoreMinimized(mw.ID) }).
											Style(s.Align(s.Center), s.Gap(5), s.Cursor(s.CursorPointer)).
											Children(func() {
												if mw.Icon != nil {
													ui.Icon(mw.Icon).Style(s.Width(11), s.Height(11), s.TextColor(s.Palette.Accent))
												}
												ui.Text(func() string { return mw.Title.Get() }).Style(
													s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text), s.SingleLine(true),
												)
											})
										subWinHeaderBtn("Close", svgClose, func() { mgr.Close(mw.ID) })
									})
								}
							})
					})
			})
		})
}

func renderSingleSubWindow(mgr *Manager, sw *SubWindow, renderBody func(sw *SubWindow)) {
	var dragActive bool
	var dragPendingRestore bool
	var dragStartX, dragStartY float32
	var dragOrigX, dragOrigY float32
	var dragRatioX float32

	var resizeDir ResizeDir
	var resStartX, resStartY float32
	var resOrigX, resOrigY, resOrigW, resOrigH float32

	startResize := func(dir ResizeDir, ev ui.PointerEvent) {
		if ev.Button != 0 || sw.Maximized.Peek() || sw.Shaded.Peek() {
			return
		}
		mgr.BringToFront(sw.ID)
		if sw.Snap.Peek() != SnapNone {
			sw.Snap.Set(SnapNone)
			sw.hasRestore = false
		}
		resizeDir = dir
		resStartX = ev.Window.X
		resStartY = ev.Window.Y
		resOrigX = sw.X.Peek()
		resOrigY = sw.Y.Peek()
		resOrigW = sw.Width.Peek()
		resOrigH = sw.Height.Peek()
	}

	handleResize := func(dir ResizeDir) func(ev ui.PointerEvent) {
		return func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				startResize(dir, ev)
			case ui.PointerMove:
				if resizeDir == dir {
					dx := ev.Window.X - resStartX
					dy := ev.Window.Y - resStartY
					nx, ny, nw, nh := ComputeResizedRect(dir, resOrigX, resOrigY, resOrigW, resOrigH, dx, dy, sw.MinWidth, sw.MinHeight)
					sw.X.Set(nx)
					sw.Y.Set(ny)
					sw.Width.Set(nw)
					sw.Height.Set(nh)
				}
			case ui.PointerRelease, ui.PointerCancel:
				if resizeDir == dir {
					resizeDir = ResizeNone
				}
			}
		}
	}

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
			// Draggable Titlebar with Aero Snap & Context Menu
			ui.Row().
				ContextMenu(func(m *ui.Menu) {
					m.Item("Snap Left Half").OnClick(func() { mgr.Snap(sw.ID, SnapLeft) })
					m.Item("Snap Right Half").OnClick(func() { mgr.Snap(sw.ID, SnapRight) })
					m.Separator()
					m.Item("Snap Top-Left Quarter").OnClick(func() { mgr.Snap(sw.ID, SnapTopLeft) })
					m.Item("Snap Bottom-Left Quarter").OnClick(func() { mgr.Snap(sw.ID, SnapBottomLeft) })
					m.Item("Snap Top-Right Quarter").OnClick(func() { mgr.Snap(sw.ID, SnapTopRight) })
					m.Item("Snap Bottom-Right Quarter").OnClick(func() { mgr.Snap(sw.ID, SnapBottomRight) })
					m.Separator()
					if sw.Maximized.Peek() || sw.Snap.Peek() != SnapNone {
						m.Item("Restore Size").OnClick(func() { mgr.Snap(sw.ID, SnapNone) })
					} else {
						m.Item("Maximize").OnClick(func() { mgr.Snap(sw.ID, SnapMaximize) })
					}
					m.Item("Minimize to Dock").OnClick(func() { mgr.Minimize(sw.ID) })
					m.Item("Pop Out to OS Window").OnClick(func() { mgr.Detach(sw.ID, renderBody) })
					m.Separator()
					m.Item("Close").OnClick(func() { mgr.Close(sw.ID) })
				}).
				OnPointer(func(ev ui.PointerEvent) {
					switch ev.Kind {
					case ui.PointerPress:
						if ev.Button == 0 {
							mgr.BringToFront(sw.ID)
							if ev.Clicks >= 2 {
								mgr.ToggleMaximize(sw.ID)
								dragActive = false
								dragPendingRestore = false
								mgr.SnapPreview.Set(SnapNone)
								return
							}
							dragActive = true
							dragStartX = ev.Window.X
							dragStartY = ev.Window.Y
							dragOrigX = sw.X.Peek()
							dragOrigY = sw.Y.Peek()
							dragPendingRestore = sw.Maximized.Peek() || sw.Snap.Peek() != SnapNone
							if curW := sw.Width.Peek(); curW > 0 {
								dragRatioX = ev.X / curW
								if dragRatioX < 0.1 {
									dragRatioX = 0.1
								}
								if dragRatioX > 0.9 {
									dragRatioX = 0.9
								}
							} else {
								dragRatioX = 0.5
							}
						}
					case ui.PointerMove:
						if !dragActive {
							return
						}
						dx := ev.Window.X - dragStartX
						dy := ev.Window.Y - dragStartY
						if dragPendingRestore {
							if dx*dx+dy*dy < 16 {
								return
							}
							// Unsnap/unmaximize and center the restored width proportionally under the pointer.
							rw := sw.Width.Peek()
							if sw.hasRestore {
								rw = sw.restoreW
								sw.Width.Set(sw.restoreW)
								sw.Height.Set(sw.restoreH)
								sw.hasRestore = false
							}
							sw.Maximized.Set(false)
							sw.Snap.Set(SnapNone)
							localX := ev.Window.X - mgr.hostOriginX
							localY := ev.Window.Y - mgr.hostOriginY
							dragOrigX = max(float32(4), localX-rw*dragRatioX)
							dragOrigY = max(float32(4), localY-16)
							dragStartX = ev.Window.X
							dragStartY = ev.Window.Y
							dx, dy = 0, 0
							dragPendingRestore = false
						}
						nx := max(float32(0), dragOrigX+dx)
						ny := max(float32(0), dragOrigY+dy)
						sw.X.Set(nx)
						sw.Y.Set(ny)

						// Live OS-style Aero Snap zone detection
						localX := ev.Window.X - mgr.hostOriginX
						localY := ev.Window.Y - mgr.hostOriginY
						zone := DetectSnapZone(localX, localY, mgr.hostW, mgr.hostH)
						if mgr.SnapPreview.Peek() != zone {
							mgr.SnapPreview.Set(zone)
						}
					case ui.PointerRelease, ui.PointerCancel:
						if dragActive {
							zone := mgr.SnapPreview.Peek()
							mgr.SnapPreview.Set(SnapNone)
							dragActive = false
							dragPendingRestore = false
							if ev.Kind == ui.PointerRelease && zone != SnapNone {
								mgr.Snap(sw.ID, zone)
							}
						}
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

					// Windows 11-style Snap Layouts Popover Picker
					renderSnapLayoutPicker(mgr, sw, renderBody)
					// Pop Out to Native OS Window button
					subWinHeaderBtn("Pop Out to OS Window", svgPopOut, func() {
						mgr.Detach(sw.ID, renderBody)
					})
					// Shade / Roll-up button
					subWinHeaderBtn("Shade", svgChevronUp, func() {
						mgr.ToggleShade(sw.ID)
					})
					// Minimize to In-App Taskbar Dock button
					subWinHeaderBtn("Minimize to Dock", svgWinMinimize, func() {
						mgr.Minimize(sw.ID)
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

			// Window Body
			ui.Show(func() bool { return !sw.Shaded.Get() }, func() {
				ui.Box().Style(
					s.Width(s.Fill), s.Grow(1), s.MinHeight(0),
					s.Position(s.Relative), s.Overflow(s.Clip),
				).Children(func() {
					if renderBody != nil {
						renderBody(sw)
					}
				})
			})

			// 8-Directional Edge & Corner Resize Handles (active when not maximized or shaded)
			ui.Show(func() bool { return !sw.Maximized.Get() && !sw.Shaded.Get() }, func() {
				// North edge (5px tall so titlebar buttons at y=5..27 remain unobstructed)
				ui.Box().
					OnPointer(handleResize(ResizeN)).
					Style(
						s.Position(s.Absolute),
						s.Top(0), s.Left(10), s.Right(10), s.Height(5),
						s.Cursor(s.CursorResizeNS),
					)
				// South edge
				ui.Box().
					OnPointer(handleResize(ResizeS)).
					Style(
						s.Position(s.Absolute),
						s.Bottom(0), s.Left(12), s.Right(12), s.Height(6),
						s.Cursor(s.CursorResizeNS),
					)
				// West edge
				ui.Box().
					OnPointer(handleResize(ResizeW)).
					Style(
						s.Position(s.Absolute),
						s.Left(0), s.Top(10), s.Bottom(12), s.Width(6),
						s.Cursor(s.CursorResizeEW),
					)
				// East edge
				ui.Box().
					OnPointer(handleResize(ResizeE)).
					Style(
						s.Position(s.Absolute),
						s.Right(0), s.Top(10), s.Bottom(12), s.Width(6),
						s.Cursor(s.CursorResizeEW),
					)
				// North-West corner
				ui.Box().
					OnPointer(handleResize(ResizeNW)).
					Style(
						s.Position(s.Absolute),
						s.Top(0), s.Left(0), s.Width(10), s.Height(8),
						s.Cursor(s.CursorResizeNWSE),
					)
				// North-East corner
				ui.Box().
					OnPointer(handleResize(ResizeNE)).
					Style(
						s.Position(s.Absolute),
						s.Top(0), s.Right(0), s.Width(10), s.Height(8),
						s.Cursor(s.CursorResizeNESW),
					)
				// South-West corner
				ui.Box().
					OnPointer(handleResize(ResizeSW)).
					Style(
						s.Position(s.Absolute),
						s.Bottom(0), s.Left(0), s.Width(12), s.Height(12),
						s.Cursor(s.CursorResizeNESW),
					)
				// South-East corner (with subtle diagonal grip indicator)
				ui.Box().
					OnPointer(handleResize(ResizeSE)).
					Style(
						s.Position(s.Absolute),
						s.Bottom(0), s.Right(0), s.Width(14), s.Height(14),
						s.Cursor(s.CursorResizeNWSE),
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

func renderSnapLayoutPicker(mgr *Manager, sw *SubWindow, renderBody func(sw *SubWindow)) {
	openSig := ui.NewSignal(false)
	btn := ui.ButtonBase().
		Label("Snap Layouts").
		Tooltip("Snap Layouts").
		OnClick(func() {
			openSig.Update(func(v bool) bool { return !v })
		}).
		Style(
			s.Width(22), s.Height(22), s.Radius(4),
			s.Align(s.Center), s.Justify(s.Center),
			s.TextColor(s.Palette.TextMuted),
			s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
			s.Cursor(s.CursorPointer),
			s.Shrink(0),
		).
		Children(func() {
			ui.Icon(svgSnapGrid).Style(s.Width(11), s.Height(11))
		})

	ui.Popover(btn, openSig, func(panel ui.Element) {
		panel.Style(
			s.Width(210),
			s.Padding(10),
			s.Radius(8),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.BorderStrong),
			s.Shadow(s.BoxShadow{Y: 10, Blur: 26, Color: s.RGBA(0, 0, 0, 0.42)}),
		)
		snapBtn := func(label string, zone SnapZone) {
			active := sw.Snap.Peek() == zone
			borderCol := s.Palette.Border
			bg := s.Palette.Background
			fg := s.Palette.Text
			if active {
				borderCol = s.Palette.Accent
				bg = s.Palette.Accent.Alpha(0.16)
				fg = s.Palette.Accent
			}
			ui.ButtonBase().
				Label(label).
				OnClick(func() {
					openSig.Set(false)
					mgr.Snap(sw.ID, zone)
				}).
				Style(
					s.Grow(1), s.Basis(0), s.Height(26), s.Padding(0, 6), s.Radius(4),
					s.Align(s.Center), s.Justify(s.Center),
					s.Background(bg), s.BorderWidth(1), s.BorderColor(borderCol),
					s.TextColor(fg),
					s.Hover(s.BorderColor(s.Palette.Accent), s.Background(s.Palette.SurfaceHover)),
					s.Cursor(s.CursorPointer),
				).
				Children(func() {
					ui.Text(label).Style(s.FontSize(10.5), s.FontWeight(s.Medium), s.SingleLine(true))
				})
		}

		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			ui.Text("Snap Layout").Style(s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
			ui.Row().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
				snapBtn("Left Half", SnapLeft)
				snapBtn("Right Half", SnapRight)
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
				snapBtn("Top-Left", SnapTopLeft)
				snapBtn("Top-Right", SnapTopRight)
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
				snapBtn("Bot-Left", SnapBottomLeft)
				snapBtn("Bot-Right", SnapBottomRight)
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
				snapBtn("Maximize", SnapMaximize)
				snapBtn("Freeform", SnapNone)
			})
			ui.ButtonBase().
				Label("Pop Out to OS Window").
				OnClick(func() {
					openSig.Set(false)
					mgr.Detach(sw.ID, renderBody)
				}).
				Style(
					s.Width(s.Fill), s.Height(26), s.Padding(0, 8), s.Gap(6), s.Radius(4),
					s.Align(s.Center), s.Justify(s.Center),
					s.Background(s.Palette.Accent.Alpha(0.14)),
					s.BorderWidth(1), s.BorderColor(s.Palette.Accent.Alpha(0.45)),
					s.TextColor(s.Palette.Accent),
					s.Hover(s.Background(s.Palette.Accent.Alpha(0.24))),
					s.Cursor(s.CursorPointer),
				).
				Children(func() {
					ui.Icon(svgPopOut).Style(s.Width(11), s.Height(11))
					ui.Text("Pop Out to OS Window").Style(s.FontSize(10.5), s.FontWeight(s.Semibold))
				})
		})
	})
}
