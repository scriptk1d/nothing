// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package window

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func radPx(base float32) float32 {
	c := ui.Current()
	if c == nil {
		return base
	}
	th := c.Theme()
	if th == nil {
		return base
	}
	if th.Radius <= 0 {
		return 0
	}
	return max(0, base*(th.Radius/4.0))
}

func rad(base float32) s.Attr {
	return s.Dynamic(func() s.Attr {
		return s.Radius(radPx(base))
	})
}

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
	SnapTop
	SnapBottom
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
	case SnapTop:
		return "Top Half"
	case SnapBottom:
		return "Bottom Half"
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

func absF32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// ComputeDragRestoreRatio calculates the horizontal pointer anchor ratio [0.15, 0.85]
// when dragging a maximized or snapped floating sub-window back to freeform mode,
// using the window's actual rendered width rather than its pre-maximize width.
func ComputeDragRestoreRatio(localClickX, renderedWidth float32) float32 {
	if renderedWidth <= 0 {
		return 0.5
	}
	return min(0.85, max(0.15, localClickX/renderedWidth))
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
	cornerBandX := min(float32(140), hostW*0.22)

	nearLeft := localX <= edgeMargin
	nearRight := localX >= hostW-edgeMargin
	nearTop := localY <= edgeMargin
	nearBottom := localY >= hostH-edgeMargin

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
		if localX <= cornerBandX {
			return SnapTopLeft
		}
		if localX >= hostW-cornerBandX {
			return SnapTopRight
		}
		return SnapMaximize
	}
	if nearBottom {
		if localX <= cornerBandX {
			return SnapBottomLeft
		}
		if localX >= hostW-cornerBandX {
			return SnapBottomRight
		}
		return SnapBottom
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
	case SnapTop:
		return pad, pad, usableW, halfH
	case SnapBottom:
		return pad, pad + halfH + pad, usableW, halfH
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

type peerRect struct {
	X, Y, W, H float32
}

// snapMagneticPosition snaps (x, y) magnetically within 10px to container margins
// and peer floating sub-window edges while keeping the titlebar reachable.
func snapMagneticPosition(x, y, w, h, hostW, hostH float32, peers []peerRect) (float32, float32) {
	const thresh float32 = 10
	const pad float32 = 8

	bestDX := thresh + 1
	sx := x
	tryX := func(tx float32) {
		if d := absF32(tx - x); d <= thresh && d < bestDX {
			bestDX = d
			sx = tx
		}
	}

	bestDY := thresh + 1
	sy := y
	tryY := func(ty float32) {
		if d := absF32(ty - y); d <= thresh && d < bestDY {
			bestDY = d
			sy = ty
		}
	}

	tryX(pad)
	tryY(pad)
	if hostW > 0 {
		tryX(hostW - pad - w)
	}
	if hostH > 0 {
		tryY(hostH - pad - h)
	}

	for _, p := range peers {
		if y+h+thresh >= p.Y && p.Y+p.H+thresh >= y {
			tryX(p.X + p.W + 6)
			tryX(p.X - w - 6)
			tryX(p.X)
			tryX(p.X + p.W - w)
		}
		if x+w+thresh >= p.X && p.X+p.W+thresh >= x {
			tryY(p.Y + p.H + 6)
			tryY(p.Y - h - 6)
			tryY(p.Y)
			tryY(p.Y + p.H - h)
		}
	}

	if sx < 0 {
		sx = 0
	}
	if sy < 0 {
		sy = 0
	}
	if hostW > 80 && sx > hostW-64 {
		sx = hostW - 64
	}
	if hostH > 48 && sy > hostH-36 {
		sy = hostH - 36
	}
	return sx, sy
}

// DetachWindowOptions configures native OS windows created by Manager.Detach
// or Manager.DetachWithOptions, including frameless chrome and custom corner radius.
type DetachWindowOptions struct {
	Frameless         bool
	TitleBarStyle     mygo.TitleBarStyle
	TitleBarHeight    int
	HideWindowButtons bool
	CornerRadius      int
	AlwaysOnTop       bool
	Transparent       bool
	BackgroundColor   string
	HideDockBar       bool
	// Configure optionally mutates the underlying mygo.WindowOptions before NewWindow is called.
	Configure func(opts *mygo.WindowOptions, sw *SubWindow)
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
	snapRatioW float32
	snapRatioH float32
	pinRight   bool
	pinBottom  bool
}

// Manager tracks z-ordered floating sub-windows inside a container or desktop workbench,
// including Aero Snap state, viewport resize reflow, and native OS window detachment/docking.
type Manager struct {
	Windows     *ui.Signal[[]*SubWindow]
	ZOrder      *ui.Signal[[]string]
	Active      *ui.Signal[string]
	SnapPreview *ui.Signal[SnapZone]
	Detached    *ui.Signal[[]*SubWindow]

	// DetachOptions provides default native OS window options (such as Frameless,
	// CornerRadius, or Configure) used whenever Manager.Detach spawns a native window.
	DetachOptions DetachWindowOptions

	// WrapDetachedView optionally wraps the ui.View mounted inside detached native OS
	// windows (for example to bind theme and zoom signals in the new OS window).
	WrapDetachedView func(inner func())

	// OnDetachWindow is an optional factory invoked when Detach is called.
	// When it returns a non-nil *mygo.Window, Manager automatically registers and
	// manages that window's lifecycle across Open (focus), Close, CloseAll, and DockBack.
	OnDetachWindow func(sw *SubWindow) *mygo.Window

	// OnDetach is an optional custom hook invoked when Detach is called.
	// If it returns true, Manager skips creating the default mygo.NewWindow; callers
	// may register their custom window or teardown callback via RegisterDetachedWindow
	// or RegisterDetachedCloser so Close, CloseAll, and DockBack clean it up automatically.
	OnDetach func(sw *SubWindow) bool

	// OnDockBack is an optional notification callback invoked after a detached
	// sub-window is docked back into the in-app floating layer.
	OnDockBack func(sw *SubWindow)

	hostOriginX     float32
	hostOriginY     float32
	hostW           float32
	hostH           float32
	detachedOS      map[string]*mygo.Window
	detachedClosers map[string]func()
	detachedFocus   map[string]func()
}

// NewManager creates a reactive floating sub-window manager.
func NewManager() *Manager {
	return &Manager{
		Windows:         ui.NewSignalFunc([]*SubWindow{}, nil),
		ZOrder:          ui.NewSignalFunc([]string{}, nil),
		Active:          ui.NewSignal(""),
		SnapPreview:     ui.NewSignal(SnapNone),
		Detached:        ui.NewSignalFunc([]*SubWindow{}, nil),
		detachedOS:      make(map[string]*mygo.Window),
		detachedClosers: make(map[string]func()),
		detachedFocus:   make(map[string]func()),
	}
}

func (m *Manager) ensureDetachedMaps() {
	if m.detachedOS == nil {
		m.detachedOS = make(map[string]*mygo.Window)
	}
	if m.detachedClosers == nil {
		m.detachedClosers = make(map[string]func())
	}
	if m.detachedFocus == nil {
		m.detachedFocus = make(map[string]func())
	}
}

// RegisterDetachedWindow binds a caller-created native *mygo.Window to id so
// Manager.Open focuses it and Manager.Close, CloseAll, and DockBack close it automatically.
func (m *Manager) RegisterDetachedWindow(id string, osWin *mygo.Window) {
	if m == nil || id == "" || osWin == nil {
		return
	}
	m.ensureDetachedMaps()
	m.detachedOS[id] = osWin
	osWin.OnClosed(func() {
		if m.detachedOS[id] == osWin {
			delete(m.detachedOS, id)
			delete(m.detachedClosers, id)
			delete(m.detachedFocus, id)
			m.removeFromDetached(id)
		}
	})
}

// RegisterDetachedCloser binds custom close and optional focus callbacks for an externally
// managed detached window (for example, inside a custom OnDetach hook) so Close, CloseAll,
// DockBack, and Open participate in Manager's lifecycle without external map duplication.
func (m *Manager) RegisterDetachedCloser(id string, closeFn func(), focusFn ...func()) {
	if m == nil || id == "" {
		return
	}
	m.ensureDetachedMaps()
	if closeFn != nil {
		m.detachedClosers[id] = closeFn
	}
	if len(focusFn) > 0 && focusFn[0] != nil {
		m.detachedFocus[id] = focusFn[0]
	}
}

// DetachedWindow returns the registered native *mygo.Window for id, or nil if none is active.
func (m *Manager) DetachedWindow(id string) *mygo.Window {
	if m == nil || m.detachedOS == nil {
		return nil
	}
	return m.detachedOS[id]
}

func (m *Manager) closeRegisteredDetached(id string) {
	if m == nil {
		return
	}
	if m.detachedClosers != nil {
		if fn, ok := m.detachedClosers[id]; ok {
			delete(m.detachedClosers, id)
			if fn != nil {
				fn()
			}
		}
	}
	if m.detachedFocus != nil {
		delete(m.detachedFocus, id)
	}
	if m.detachedOS != nil {
		if osWin, ok := m.detachedOS[id]; ok {
			delete(m.detachedOS, id)
			if osWin != nil {
				osWin.Close()
			}
		}
	}
}

// SetHostBounds updates the tracked host container dimensions and automatically reflows
// snapped or out-of-bounds floating sub-windows to fit the new viewport size.
func (m *Manager) SetHostBounds(w, h float32) {
	if m == nil || w <= 0 || h <= 0 {
		return
	}
	oldW, oldH := m.hostW, m.hostH
	m.hostW = w
	m.hostH = h
	if (oldW > 0 && oldH > 0) && (absF32(oldW-w) > 0.5 || absF32(oldH-h) > 0.5) {
		m.ReflowForHostBounds(w, h)
	}
}

// ReflowForHostBounds recalculates snapped sub-window rectangles and clamps free-floating
// sub-windows when the host container resizes to (hostW, hostH).
func (m *Manager) ReflowForHostBounds(hostW, hostH float32) {
	if m == nil || hostW <= 0 || hostH <= 0 {
		return
	}
	m.hostW = hostW
	m.hostH = hostH
	for _, sw := range m.Windows.Peek() {
		if sw == nil {
			continue
		}
		zone := sw.Snap.Peek()
		if zone != SnapNone && zone != SnapMaximize {
			rx, ry, rw, rh := SnapZoneRect(zone, hostW, hostH, 8)
			const pad float32 = 8
			availW := max(120, hostW-pad*2)
			availH := max(100, hostH-pad*2)
			if sw.snapRatioW > 0.1 && sw.snapRatioW < 0.9 {
				switch zone {
				case SnapLeft, SnapTopLeft, SnapBottomLeft:
					rw = availW*sw.snapRatioW - pad*0.5
				case SnapRight, SnapTopRight, SnapBottomRight:
					rw = availW*sw.snapRatioW - pad*0.5
					rx = hostW - pad - rw
				}
			}
			if sw.snapRatioH > 0.1 && sw.snapRatioH < 0.9 {
				switch zone {
				case SnapTop, SnapTopLeft, SnapTopRight:
					rh = availH*sw.snapRatioH - pad*0.5
				case SnapBottom, SnapBottomLeft, SnapBottomRight:
					rh = availH*sw.snapRatioH - pad*0.5
					ry = hostH - pad - rh
				}
			}
			sw.X.Set(rx)
			sw.Y.Set(ry)
			sw.Width.Set(max(sw.MinWidth, rw))
			sw.Height.Set(max(sw.MinHeight, rh))
			continue
		}
		if sw.Maximized.Peek() {
			continue
		}
		// Keep edge-pinned or free-floating windows anchored and reachable within the resized container
		x, y := sw.X.Peek(), sw.Y.Peek()
		w, h := sw.Width.Peek(), sw.Height.Peek()
		if sw.pinRight && hostW > w+16 {
			x = hostW - w - 8
			sw.X.Set(x)
		}
		if sw.pinBottom && hostH > h+16 {
			y = hostH - h - 8
			sw.Y.Set(y)
		}
		if hostW > 120 && w > hostW-16 {
			w = max(sw.MinWidth, hostW-16)
			sw.Width.Set(w)
		}
		if hostH > 120 && h > hostH-16 {
			h = max(sw.MinHeight, hostH-16)
			sw.Height.Set(h)
		}
		if hostW > 80 && x+64 > hostW {
			x = max(4, hostW-w-8)
			sw.X.Set(x)
		}
		if hostH > 48 && y+36 > hostH {
			y = max(4, hostH-36)
			sw.Y.Set(y)
		}
	}
}

// Open creates or focuses a floating sub-window. If X/Y are 0, it cascades automatically.
// If a window with the same ID is currently detached as a native OS window, it focuses
// that OS window instead of creating a duplicate.
func (m *Manager) Open(spec SubWindowSpec) *SubWindow {
	if m == nil || spec.ID == "" {
		return nil
	}
	m.ensureDetachedMaps()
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
		} else if focusFn := m.detachedFocus[spec.ID]; focusFn != nil {
			focusFn()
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
		minW = 220
	}
	minH := spec.MinHeight
	if minH <= 0 {
		minH = 130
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

// HasFloatingOrDetached reports whether any sub-window is currently open in the floating layer or detached as an OS window.
func (m *Manager) HasFloatingOrDetached() bool {
	if m == nil {
		return false
	}
	return len(m.Windows.Peek()) > 0 || len(m.Detached.Peek()) > 0
}

// BringToFront moves id to the top of the z-order stack and marks it active.
// If id is already at the top of ZOrder, ZOrder is not mutated, avoiding unnecessary
// list reconciliation while preserving active pointer capture during drag/resize.
func (m *Manager) BringToFront(id string) {
	if m == nil || id == "" {
		return
	}
	if m.Active.Peek() != id {
		m.Active.Set(id)
	}
	cur := m.ZOrder.Peek()
	if len(cur) > 0 && cur[len(cur)-1] == id {
		return
	}
	next := make([]string, 0, len(cur)+1)
	for _, k := range cur {
		if k != id {
			next = append(next, k)
		}
	}
	next = append(next, id)
	m.ZOrder.Set(next)
}

func (m *Manager) otherPeerRects(excludeID string) []peerRect {
	if m == nil {
		return nil
	}
	var out []peerRect
	for _, sw := range m.Windows.Peek() {
		if sw == nil || sw.ID == excludeID || sw.Minimized.Peek() || sw.Maximized.Peek() {
			continue
		}
		h := sw.Height.Peek()
		if sw.Shaded.Peek() {
			h = 32
		}
		out = append(out, peerRect{
			X: sw.X.Peek(),
			Y: sw.Y.Peek(),
			W: sw.Width.Peek(),
			H: h,
		})
	}
	return out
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

// Close removes a sub-window from the manager (closing its native OS window or custom detached closer if detached).
func (m *Manager) Close(id string) {
	if m == nil || id == "" {
		return
	}
	m.removeFromFloating(id)
	m.removeFromDetached(id)
	m.closeRegisteredDetached(id)
}

// CloseAll closes every floating and detached sub-window managed by m.
func (m *Manager) CloseAll() {
	if m == nil {
		return
	}
	det := append([]*SubWindow(nil), m.Detached.Peek()...)
	m.Windows.Set([]*SubWindow{})
	m.ZOrder.Set([]string{})
	m.Active.Set("")
	m.SnapPreview.Set(SnapNone)
	m.Detached.Set([]*SubWindow{})
	for _, sw := range det {
		if sw != nil {
			m.closeRegisteredDetached(sw.ID)
		}
	}
	for id := range m.detachedClosers {
		m.closeRegisteredDetached(id)
	}
	for id := range m.detachedOS {
		m.closeRegisteredDetached(id)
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
	sw.snapRatioW = 0
	sw.snapRatioH = 0
	sw.pinRight = false
	sw.pinBottom = false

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
// (via mygo.NewWindow) using Manager.DetachOptions.
func (m *Manager) Detach(id string, renderBody func(sw *SubWindow)) *mygo.Window {
	if m == nil {
		return nil
	}
	return m.DetachWithOptions(id, m.DetachOptions, renderBody)
}

// DetachWithOptions pops an in-app floating sub-window out into a native OS window
// configured with explicit DetachWindowOptions (such as Frameless or CornerRadius).
func (m *Manager) DetachWithOptions(id string, opts DetachWindowOptions, renderBody func(sw *SubWindow)) *mygo.Window {
	if m == nil || id == "" {
		return nil
	}
	m.ensureDetachedMaps()
	sw := m.Find(id)
	if sw == nil {
		return m.detachedOS[id]
	}

	m.removeFromFloating(id)
	curDet := m.Detached.Peek()
	nextDet := make([]*SubWindow, len(curDet)+1)
	copy(nextDet, curDet)
	nextDet[len(curDet)] = sw
	m.Detached.Set(nextDet)

	if m.OnDetachWindow != nil {
		if customWin := m.OnDetachWindow(sw); customWin != nil {
			m.RegisterDetachedWindow(id, customWin)
			return customWin
		}
	}
	if m.OnDetach != nil && m.OnDetach(sw) {
		return m.detachedOS[id]
	}

	barH := 34
	if opts.HideDockBar {
		barH = 0
	}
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
			if !opts.HideDockBar {
				dockRow := ui.Row()
				if opts.Frameless {
					dockRow.DragWindow()
				}
				dockRow.Style(
					s.Width(s.Fill),
					s.Height(float32(barH)),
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
							rad(3),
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
							rad(5),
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
					if opts.Frameless {
						subWinHeaderBtn("Close", svgClose, func() {
							m.Close(sw.ID)
						})
					}
				})
			}

			ui.Box().Style(
				s.Width(s.Fill),
				s.Height(0),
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

	winOpts := mygo.WindowOptions{
		Title:             sw.Title.Peek(),
		Width:             winW,
		Height:            winH,
		MinWidth:          int(sw.MinWidth),
		MinHeight:         int(sw.MinHeight) + barH,
		Frameless:         opts.Frameless,
		TitleBarStyle:     opts.TitleBarStyle,
		TitleBarHeight:    opts.TitleBarHeight,
		HideWindowButtons: opts.HideWindowButtons,
		CornerRadius:      opts.CornerRadius,
		AlwaysOnTop:       opts.AlwaysOnTop,
		Transparent:       opts.Transparent,
		BackgroundColor:   opts.BackgroundColor,
		Content: ui.View(func() {
			if m.WrapDetachedView != nil {
				m.WrapDetachedView(renderDetachedContent)
			} else {
				renderDetachedContent()
			}
		}),
	}
	if opts.Configure != nil {
		opts.Configure(&winOpts, sw)
	}

	osWin := mygo.NewWindow(winOpts)
	if osWin != nil {
		m.RegisterDetachedWindow(id, osWin)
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
	m.closeRegisteredDetached(id)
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
// Crucially, it uses keyed ui.For(mgr.ZOrder, ...) rather than ui.Dynamic so raising a window
// to the top of ZOrder reorders its scene node in place without unmounting it or breaking
// active pointer capture during dragging or 8-edge resizing.
func RenderLayer(mgr *Manager, renderBody func(sw *SubWindow)) {
	if mgr == nil {
		return
	}
	hostCtx := ui.Current()
	var reflowScheduled bool
	var pendingReflowW, pendingReflowH float32

	// Pre-layout synchronous window resize listener (fires inside engine.setSize outside Draw!).
	if hostCtx != nil {
		sizeReader := hostCtx.Size()
		ui.Watch(sizeReader.Get, func(sz, old ui.Size) {
			if mgr.hostW > 0 && mgr.hostH > 0 {
				dw := sz.Width - old.Width
				dh := sz.Height - old.Height
				if absF32(dw) > 0.5 || absF32(dh) > 0.5 {
					estW := max(120, mgr.hostW+dw)
					estH := max(100, mgr.hostH+dh)
					mgr.ReflowForHostBounds(estW, estH)
				}
			}
		})
	}

	layerBox := ui.Box().
		PassThrough(true).
		Style(
			s.Position(s.Absolute),
			s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
		)

	getHostBounds := func() (ox, oy, w, h float32) {
		b := layerBox.Bounds()
		if b.W > 0 && b.H > 0 {
			return b.X, b.Y, b.W, b.H
		}
		return mgr.hostOriginX, mgr.hostOriginY, mgr.hostW, mgr.hostH
	}

	layerBox.Children(func() {
		// Host bounds tracker + live translucent Aero Snap preview overlay.
		// Internal container resizes (such as splitters) post via hostCtx.Post so signals are NEVER written inside Draw.
		previewLayer := ui.Box().
			PassThrough(true).
			Style(
				s.Position(s.Absolute),
				s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
			).
			Draw(func(p *ui.Painter, r ui.Rect) {
				prevW, prevH := mgr.hostW, mgr.hostH
				mgr.hostOriginX = r.X
				mgr.hostOriginY = r.Y
				mgr.hostW = r.W
				mgr.hostH = r.H
				if prevW > 0 && prevH > 0 && (absF32(prevW-r.W) > 0.5 || absF32(prevH-r.H) > 0.5) {
					pendingReflowW = r.W
					pendingReflowH = r.H
					if !reflowScheduled && hostCtx != nil {
						reflowScheduled = true
						hostCtx.Post(func() {
							reflowScheduled = false
							mgr.ReflowForHostBounds(pendingReflowW, pendingReflowH)
						})
					}
				}

				zone := mgr.SnapPreview.Peek()
				if zone == SnapNone {
					return
				}
				sx, sy, sw, sh := SnapZoneRect(zone, r.W, r.H, 8)
				rect := ui.Rect{X: r.X + sx, Y: r.Y + sy, W: sw, H: sh}
				cr := float32(8)
				if th := p.Theme(); th != nil {
					if th.Radius <= 0 {
						cr = 0
					} else {
						cr = 8 * (th.Radius / 4.0)
					}
				}
				p.Fill(rect, s.RGBA(59, 130, 246, 0.16), cr)
				p.Border(rect, s.RGBA(59, 130, 246, 0.82), 2, cr)
			})
		ui.Effect(func() {
			_ = mgr.SnapPreview.Get()
			previewLayer.Repaint()
		})

		// Keyed Z-order sub-window stack: preserves mounted elements & pointer capture across BringToFront!
		ui.For(mgr.ZOrder, func(id string) string { return id }, func(id string) {
			sw := mgr.Find(id)
			if sw == nil {
				return
			}
			ui.Show(func() bool { return !sw.Minimized.Get() }, func() {
				renderSingleSubWindow(mgr, sw, renderBody, getHostBounds)
			})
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
							rad(8),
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
									rad(5),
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

func renderSingleSubWindow(
	mgr *Manager,
	sw *SubWindow,
	renderBody func(sw *SubWindow),
	getHostBounds func() (ox, oy, w, h float32),
) {
	var dragActive bool
	var dragMoved bool
	var dragPendingRestore bool
	var dragStartX, dragStartY float32
	var dragOrigX, dragOrigY float32
	var dragCancelX, dragCancelY, dragCancelW, dragCancelH float32
	var dragCancelMax bool
	var dragCancelSnap SnapZone
	var dragRatioX float32

	var subWinCol ui.Element
	subWinCol = ui.Column().
		PassThrough(false).
		OnPressInside(func() {
			mgr.BringToFront(sw.ID)
		}).
		Style(
			s.Position(s.Absolute),
			rad(8),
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
		)

	subWinCol.Children(func() {
		// Draggable Titlebar with Aero Snap, Magnetic Snapping & Context Menu
		ui.Row().
			Label(sw.ID+" titlebar").
			ContextMenu(func(m *ui.Menu) {
				m.Item("Snap Left Half").OnClick(func() { mgr.Snap(sw.ID, SnapLeft) })
				m.Item("Snap Right Half").OnClick(func() { mgr.Snap(sw.ID, SnapRight) })
				m.Item("Snap Top Half").OnClick(func() { mgr.Snap(sw.ID, SnapTop) })
				m.Item("Snap Bottom Half").OnClick(func() { mgr.Snap(sw.ID, SnapBottom) })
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
							dragMoved = false
							dragPendingRestore = false
							mgr.SnapPreview.Set(SnapNone)
							return
						}
						dragActive = true
						dragMoved = false
						dragStartX = ev.Window.X
						dragStartY = ev.Window.Y
						dragOrigX = sw.X.Peek()
						dragOrigY = sw.Y.Peek()
						dragCancelX, dragCancelY = dragOrigX, dragOrigY
						dragCancelW, dragCancelH = sw.Width.Peek(), sw.Height.Peek()
						dragCancelMax, dragCancelSnap = sw.Maximized.Peek(), sw.Snap.Peek()
						dragPendingRestore = dragCancelMax || dragCancelSnap != SnapNone
						renderedW := subWinCol.Bounds().W
						if renderedW <= 0 {
							if sw.Maximized.Peek() {
								_, _, hw, _ := getHostBounds()
								if hw > 16 {
									renderedW = hw - 16
								}
							}
							if renderedW <= 0 {
								renderedW = sw.Width.Peek()
							}
						}
						dragRatioX = ComputeDragRestoreRatio(ev.X, renderedW)
					}
				case ui.PointerMove:
					if !dragActive {
						return
					}
					dx := ev.Window.X - dragStartX
					dy := ev.Window.Y - dragStartY
					if absF32(dx) > 2 || absF32(dy) > 2 {
						dragMoved = true
					}
					if !dragMoved {
						return
					}
					ox, oy, hostW, hostH := getHostBounds()
					if dragPendingRestore {
						if dx*dx+dy*dy < 16 {
							return
						}
						rw := sw.Width.Peek()
						if sw.hasRestore {
							rw = sw.restoreW
							sw.Width.Set(sw.restoreW)
							sw.Height.Set(sw.restoreH)
							sw.hasRestore = false
						}
						sw.Maximized.Set(false)
						sw.Snap.Set(SnapNone)
						localX := ev.Window.X - ox
						localY := ev.Window.Y - oy
						dragOrigX = max(float32(4), localX-rw*dragRatioX)
						dragOrigY = max(float32(4), localY-16)
						dragStartX = ev.Window.X
						dragStartY = ev.Window.Y
						dx, dy = 0, 0
						dragPendingRestore = false
					}

					rawX := dragOrigX + dx
					rawY := dragOrigY + dy
					curH := sw.Height.Peek()
					if sw.Shaded.Peek() {
						curH = 32
					}
					nx, ny := snapMagneticPosition(rawX, rawY, sw.Width.Peek(), curH, hostW, hostH, mgr.otherPeerRects(sw.ID))
					sw.X.Set(nx)
					sw.Y.Set(ny)

					localX := ev.Window.X - ox
					localY := ev.Window.Y - oy
					zone := SnapNone
					if !sw.Shaded.Peek() {
						zone = DetectSnapZone(localX, localY, hostW, hostH)
					}
					if mgr.SnapPreview.Peek() != zone {
						mgr.SnapPreview.Set(zone)
					}
				case ui.PointerRelease, ui.PointerCancel:
					if dragActive {
						zone := mgr.SnapPreview.Peek()
						mgr.SnapPreview.Set(SnapNone)
						wasMoved := dragMoved
						dragActive = false
						dragMoved = false
						dragPendingRestore = false
						if ev.Kind == ui.PointerCancel && wasMoved {
							sw.X.Set(dragCancelX)
							sw.Y.Set(dragCancelY)
							sw.Width.Set(dragCancelW)
							sw.Height.Set(dragCancelH)
							sw.Maximized.Set(dragCancelMax)
							sw.Snap.Set(dragCancelSnap)
						} else if ev.Kind == ui.PointerRelease && wasMoved && zone != SnapNone {
							mgr.Snap(sw.ID, zone)
						} else if ev.Kind == ui.PointerRelease && wasMoved {
							_, _, hw, hh := getHostBounds()
							sw.pinRight = hw > 0 && sw.X.Peek()+sw.Width.Peek() >= hw-14
							sw.pinBottom = hh > 0 && sw.Y.Peek()+sw.Height.Peek() >= hh-14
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
						rad(3),
						s.SingleLine(true),
					)
				}
				ui.Spacer()

				renderSnapLayoutPicker(mgr, sw, renderBody)
				subWinHeaderBtn("Pop Out to OS Window", svgPopOut, func() {
					mgr.Detach(sw.ID, renderBody)
				})
				subWinHeaderBtn("Shade", svgChevronUp, func() {
					mgr.ToggleShade(sw.ID)
				})
				subWinHeaderBtn("Minimize to Dock", svgWinMinimize, func() {
					mgr.Minimize(sw.ID)
				})
				ui.Dynamic(func() {
					ic := svgWinMaximize
					if sw.Maximized.Get() {
						ic = svgWinRestore
					}
					subWinHeaderBtn("Maximize", ic, func() {
						mgr.ToggleMaximize(sw.ID)
					})
				})
				subWinHeaderBtn("Close", svgClose, func() {
					mgr.Close(sw.ID)
				})
			})

		// Window Body: strict s.Height(0), s.Grow(1), s.MinHeight(0) prevents tall children or ui.List from overflowing!
		ui.Show(func() bool { return !sw.Shaded.Get() }, func() {
			ui.Box().Style(
				s.Width(s.Fill), s.Height(0), s.Grow(1), s.MinHeight(0),
				s.Position(s.Relative), s.Overflow(s.Clip),
			).Children(func() {
				if renderBody != nil {
					renderBody(sw)
				}
			})
		})

		// 8-Directional Edge & Corner Resize Hit-Strips (with PassThrough(false) and Close-button clearance)
		ui.Show(func() bool { return !sw.Maximized.Get() }, func() {
			makeResizeHandle := func(dir ResizeDir, dirName string, cursor s.CursorShape, posAttr s.Attr, allowShaded bool, drawFn func(*ui.Painter, ui.Rect)) {
				var active bool
				var startX, startY float32
				var origX, origY, origW, origH float32

				el := ui.Box().
					PassThrough(false).
					Label(sw.ID+" resize "+dirName).
					OnPointer(func(ev ui.PointerEvent) {
						if sw.Maximized.Peek() || (!allowShaded && sw.Shaded.Peek()) {
							return
						}
						switch ev.Kind {
						case ui.PointerPress:
							if ev.Button == 0 {
								mgr.BringToFront(sw.ID)
								if curZone := sw.Snap.Peek(); curZone != SnapNone {
									keepSnap := (curZone == SnapLeft && dir == ResizeE) ||
										(curZone == SnapRight && dir == ResizeW) ||
										(curZone == SnapTop && dir == ResizeS) ||
										(curZone == SnapBottom && dir == ResizeN)
									if !keepSnap {
										sw.Snap.Set(SnapNone)
										sw.snapRatioW = 0
										sw.snapRatioH = 0
										sw.hasRestore = false
									}
								}
								active = true
								startX = ev.Window.X
								startY = ev.Window.Y
								origX = sw.X.Peek()
								origY = sw.Y.Peek()
								origW = sw.Width.Peek()
								origH = sw.Height.Peek()
							}
						case ui.PointerMove:
							if active {
								dx := ev.Window.X - startX
								dy := ev.Window.Y - startY
								nx, ny, nw, nh := ComputeResizedRect(dir, origX, origY, origW, origH, dx, dy, sw.MinWidth, sw.MinHeight)
								sw.X.Set(nx)
								sw.Y.Set(ny)
								sw.Width.Set(nw)
								sw.Height.Set(nh)
								_, _, hw, hh := getHostBounds()
								if curZone := sw.Snap.Peek(); curZone != SnapNone && hw > 32 && hh > 32 {
									if curZone == SnapLeft || curZone == SnapRight {
										sw.snapRatioW = (nw + 4) / max(1, hw-16)
									} else if curZone == SnapTop || curZone == SnapBottom {
										sw.snapRatioH = (nh + 4) / max(1, hh-16)
									}
								}
							}
						case ui.PointerRelease:
							active = false
						case ui.PointerCancel:
							if active {
								sw.X.Set(origX)
								sw.Y.Set(origY)
								sw.Width.Set(origW)
								sw.Height.Set(origH)
							}
							active = false
						}
					}).
					Style(
						s.Position(s.Absolute),
						s.Cursor(cursor),
						posAttr,
					)
				if drawFn != nil {
					el.Draw(drawFn)
				}
			}

			// 4 Edges (top rim kept at 4px and stops at Right(28) so Close [x] at top-right is completely clear)
			makeResizeHandle(ResizeN, "n", s.CursorResizeNS, s.Of(s.Top(0), s.Left(10), s.Right(28), s.Height(4)), false, nil)
			makeResizeHandle(ResizeS, "s", s.CursorResizeNS, s.Of(s.Bottom(0), s.Left(12), s.Right(15), s.Height(6)), false, nil)
			makeResizeHandle(ResizeW, "w", s.CursorResizeEW, s.Of(s.Left(0), s.Top(8), s.Bottom(12), s.Width(6)), true, nil)
			makeResizeHandle(ResizeE, "e", s.CursorResizeEW, s.Of(s.Right(0), s.Top(28), s.Bottom(15), s.Width(6)), true, nil)

			// 4 Corners (ne stays strictly in outer 5x4px corner clear of Close button)
			makeResizeHandle(ResizeNW, "nw", s.CursorResizeNWSE, s.Of(s.Top(0), s.Left(0), s.Width(10), s.Height(8)), false, nil)
			makeResizeHandle(ResizeNE, "ne", s.CursorResizeNESW, s.Of(s.Top(0), s.Right(0), s.Width(5), s.Height(4)), false, nil)
			makeResizeHandle(ResizeSW, "sw", s.CursorResizeNESW, s.Of(s.Bottom(0), s.Left(0), s.Width(12), s.Height(12)), false, nil)
			makeResizeHandle(ResizeSE, "se", s.CursorResizeNWSE, s.Of(s.Bottom(0), s.Right(0), s.Width(15), s.Height(15)), false, func(p *ui.Painter, r ui.Rect) {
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
			s.Width(22), s.Height(22), rad(4),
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
			s.Width(22), s.Height(22), rad(4),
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
			s.Width(214),
			s.Padding(10),
			rad(8),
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
					s.Grow(1), s.Basis(0), s.Height(26), s.Padding(0, 6), rad(4),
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

		ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
			ui.Text("Snap Layout").Style(s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
			ui.Row().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
				snapBtn("Left Half", SnapLeft)
				snapBtn("Right Half", SnapRight)
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
				snapBtn("Top Half", SnapTop)
				snapBtn("Bot Half", SnapBottom)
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
					s.Width(s.Fill), s.Height(26), s.Padding(0, 8), s.Gap(6), rad(4),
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

// MoveBy shifts floating sub-window id by (dx, dy) DIPs without requiring pointer dragging (UI6-1).
func (m *Manager) MoveBy(id string, dx, dy float32) bool {
	sw := m.Find(id)
	if sw == nil || sw.Maximized.Peek() {
		return false
	}
	sw.Snap.Set(SnapNone)
	sw.X.Set(max(float32(0), sw.X.Peek()+dx))
	sw.Y.Set(max(float32(0), sw.Y.Peek()+dy))
	return true
}

// ResizeBy adjusts floating sub-window id dimensions by (dw, dh) DIPs clamped to MinWidth/MinHeight (UI6-1).
func (m *Manager) ResizeBy(id string, dw, dh float32) bool {
	sw := m.Find(id)
	if sw == nil || sw.Maximized.Peek() {
		return false
	}
	nw := max(sw.MinWidth, sw.Width.Peek()+dw)
	nh := max(sw.MinHeight, sw.Height.Peek()+dh)
	sw.Width.Set(nw)
	sw.Height.Set(nh)
	return true
}

// SetRect sets floating sub-window id position and dimensions directly (UI6-1).
func (m *Manager) SetRect(id string, x, y, w, h float32) bool {
	sw := m.Find(id)
	if sw == nil {
		return false
	}
	sw.Maximized.Set(false)
	sw.Snap.Set(SnapNone)
	sw.X.Set(max(float32(0), x))
	sw.Y.Set(max(float32(0), y))
	sw.Width.Set(max(sw.MinWidth, w))
	sw.Height.Set(max(sw.MinHeight, h))
	return true
}
