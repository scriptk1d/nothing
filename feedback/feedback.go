// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package feedback provides atomic, zero-sibling-dependency status banners, determinate
// and indeterminate progress bars, inline spinners, stacked floating Toast notifications,
// ISO 9241-115 progressive-disclosure info popovers, empty states, and animated shimmer
// loading skeletons for MyGo applications.
package feedback

import (
	"fmt"
	"math"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TruncateRunes truncates str to at most maxRunes Unicode code points without splitting multi-byte UTF-8 sequences.
func TruncateRunes(str string, maxRunes int) string {
	if maxRunes <= 0 || str == "" {
		return ""
	}
	if utf8.RuneCountInString(str) <= maxRunes {
		return str
	}
	r := []rune(str)
	if len(r) <= maxRunes {
		return str
	}
	return string(r[:maxRunes]) + "..."
}

// SoftWrapTokens inserts zero-width break opportunities into long unbroken tokens (such as URLs or hashes)
// so compact notification cards never overflow horizontally.
func SoftWrapTokens(str string, chunk int) string {
	if chunk <= 0 || len(str) <= chunk {
		return str
	}
	var b strings.Builder
	b.Grow(len(str) + 16)
	run := 0
	for _, r := range str {
		if r == ' ' || r == '\n' || r == '\t' {
			run = 0
		} else {
			run++
			if run > chunk && (r == '/' || r == '?' || r == '&' || r == '=' || r == ':' || r == '-' || r == '_' || run >= chunk+14) {
				b.WriteRune('\u200b')
				run = 0
			}
		}
		b.WriteRune(r)
	}
	return b.String()
}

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

// Tone selects semantic accent coloring for alerts, toasts, spinners, and progress indicators.
type Tone string

const (
	ToneNeutral Tone = "neutral"
	ToneAccent  Tone = "accent"
	ToneSuccess Tone = "success"
	ToneWarning Tone = "warning"
	ToneDanger  Tone = "danger"
)

var (
	svgInfo = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M8 1.4a6.6 6.6 0 1 0 0 13.2A6.6 6.6 0 0 0 8 1.4zM8 0a8 8 0 1 1 0 16A8 8 0 0 1 8 0zm-.75 6.8h1.5v5h-1.5v-5zm0-2.5h1.5v1.5h-1.5V4.3z"/></svg>`))
	svgClose = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M4.28 3.22a.75.75 0 0 0-1.06 1.06L6.94 8l-3.72 3.72a.75.75 0 1 0 1.06 1.06L8 9.06l3.72 3.72a.75.75 0 1 0 1.06-1.06L9.06 8l3.72-3.72a.75.75 0 0 0-1.06-1.06L8 6.94z"/></svg>`))
	toastSeq atomic.Uint64
)

func toneColor(tone Tone) s.Color {
	switch tone {
	case ToneSuccess:
		return s.Palette.Success
	case ToneWarning:
		return s.Palette.Warning
	case ToneDanger:
		return s.Palette.Danger
	case ToneAccent:
		return s.Palette.Accent
	default:
		return s.Palette.TextMuted
	}
}

func closeIconButton(tip string, onClick func()) ui.Element {
	return ui.ButtonBase().
		Focusable().
		Label(tip).
		Tooltip(tip).
		OnClick(onClick).
		Style(
			s.Width(24), s.Height(24), rad(4),
			s.Align(s.Center), s.Justify(s.Center),
			s.TextColor(s.Palette.TextMuted),
			s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
			s.Cursor(s.CursorPointer), s.Shrink(0),
		).
		Children(func() {
			ui.Icon(svgClose).Style(s.Width(12), s.Height(12))
		})
}

// Alert renders a contextual banner with a semantic left accent stripe and optional dismiss button.
func Alert(title, message string, tone Tone, onDismiss func()) ui.Element {
	accent := toneColor(tone)
	return ui.Row().Style(
		s.Width(s.Fill),
		s.Padding(10, 12),
		s.Gap(10),
		rad(6),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Background(accent.Alpha(0.10)),
		s.BorderWidth(1, 1, 1, 3),
		s.BorderColor(accent.Alpha(0.45)),
	).Children(func() {
		ui.Column().Style(s.Gap(2), s.MinWidth(0), s.Grow(1)).Children(func() {
			if title != "" {
				ui.Text(title).Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(accent))
			}
			if message != "" {
				ui.Text(message).Style(s.FontSize(11), s.TextColor(s.Palette.Text))
			}
		})
		if onDismiss != nil {
			closeIconButton("Dismiss", onDismiss)
		}
	})
}

// DefaultToastDuration is the default auto-dismiss lifetime for floating toast notifications.
const DefaultToastDuration = 4 * time.Second

// Toast represents one floating notification card managed by ToastManager.
type Toast struct {
	ID          string
	Title       string
	Message     string
	Tone        Tone
	Duration    time.Duration
	ActionLabel string
	OnAction    func()
}

// Notifier abstracts toast/notification delivery so business logic stays decoupled from UI state.
type Notifier interface {
	Push(tone Tone, title, detail string) int
	Dismiss(id int)
	Clear()
}

// ToastManager maintains a reactive bounded stack of floating toast notifications
// with UI-thread auto-dismiss scheduling.
type ToastManager struct {
	Items           *ui.Signal[[]Toast]
	History         *ui.Signal[[]Toast]
	MaxVisible      int
	DefaultDuration time.Duration

	expiries       map[string]time.Time
	pausedRemain   map[string]time.Duration
	pendingDismiss []string
}

// NewToastManager creates a reactive toast notification manager capped at maxVisible items (default 4).
func NewToastManager(maxVisible int) *ToastManager {
	if maxVisible <= 0 {
		maxVisible = 4
	}
	return &ToastManager{
		Items:           ui.NewSignalFunc([]Toast{}, nil),
		History:         ui.NewSignalFunc([]Toast{}, nil),
		MaxVisible:      maxVisible,
		DefaultDuration: DefaultToastDuration,
		expiries:        make(map[string]time.Time),
		pausedRemain:    make(map[string]time.Duration),
	}
}

func (m *ToastManager) ensureInit() {
	if m.Items == nil {
		m.Items = ui.NewSignalFunc([]Toast{}, nil)
	}
	if m.History == nil {
		m.History = ui.NewSignalFunc([]Toast{}, nil)
	}
	if m.expiries == nil {
		m.expiries = make(map[string]time.Time)
	}
	if m.pausedRemain == nil {
		m.pausedRemain = make(map[string]time.Duration)
	}
}

func (m *ToastManager) recordHistory(t Toast) {
	if t.OnAction == nil && t.Tone != ToneDanger {
		return
	}
	cur := m.History.Peek()
	for _, existing := range cur {
		if existing.ID == t.ID {
			return
		}
	}
	next := make([]Toast, 0, len(cur)+1)
	next = append(next, t)
	next = append(next, cur...)
	if len(next) > 20 {
		next = next[:20]
	}
	m.History.Set(next)
}

// Recent returns recently archived actionable or danger toasts so Undo actions
// remain reachable even after toast dismissal or viewport eviction (UI3-6).
func (m *ToastManager) Recent() []Toast {
	if m == nil {
		return nil
	}
	m.ensureInit()
	cur := m.History.Peek()
	out := make([]Toast, len(cur))
	copy(out, cur)
	return out
}

func (m *ToastManager) resolveDuration(override time.Duration) time.Duration {
	if override < 0 {
		return 0
	}
	if override > 0 {
		return override
	}
	if m.DefaultDuration < 0 {
		return 0
	}
	if m.DefaultDuration > 0 {
		return m.DefaultDuration
	}
	return DefaultToastDuration
}

// Push appends a new toast notification to the stack, evicting the oldest if over MaxVisible.
func (m *ToastManager) Push(title, message string, tone Tone) string {
	return m.PushWithDuration(title, message, tone, 0, "", nil)
}

// PushWithAction appends a sticky interactive toast notification with an inline action button.
// Per UI3-6, actionable toasts do not auto-dismiss by default so display duration never becomes an action deadline.
func (m *ToastManager) PushWithAction(title, message string, tone Tone, actionLabel string, onAction func()) string {
	return m.PushWithDuration(title, message, tone, -1, actionLabel, onAction)
}

// PushSticky appends a persistent toast notification that stays visible until dismissed or acted upon.
func (m *ToastManager) PushSticky(title, message string, tone Tone, actionLabel string, onAction func()) string {
	return m.PushWithDuration(title, message, tone, -1, actionLabel, onAction)
}

// PushWithDuration appends a toast notification with an explicit auto-dismiss duration
// (0 uses DefaultDuration / DefaultToastDuration, except actionable or ToneDanger toasts which stay sticky;
// negative disables auto-dismiss).
func (m *ToastManager) PushWithDuration(title, message string, tone Tone, duration time.Duration, actionLabel string, onAction func()) string {
	if m == nil {
		return ""
	}
	m.ensureInit()
	if duration == 0 && (onAction != nil || tone == ToneDanger) {
		duration = -1
	}
	id := fmt.Sprintf("toast-%d", toastSeq.Add(1))
	t := Toast{
		ID:          id,
		Title:       title,
		Message:     message,
		Tone:        tone,
		Duration:    m.resolveDuration(duration),
		ActionLabel: actionLabel,
		OnAction:    onAction,
	}
	m.recordHistory(t)
	cur := m.Items.Peek()
	next := make([]Toast, 0, len(cur)+1)
	next = append(next, cur...)
	next = append(next, t)
	maxVis := m.MaxVisible
	if maxVis <= 0 {
		maxVis = 4
	}
	for len(next) > maxVis {
		// 3-tier eviction priority: (1) normal toasts -> (2) passive danger toasts -> (3) actionable toasts.
		evictIdx := -1
		for i := 0; i < len(next)-1; i++ {
			if next[i].OnAction == nil && next[i].Tone != ToneDanger {
				evictIdx = i
				break
			}
		}
		if evictIdx < 0 {
			for i := 0; i < len(next)-1; i++ {
				if next[i].OnAction == nil {
					evictIdx = i
					break
				}
			}
		}
		if evictIdx < 0 {
			evictIdx = 0
		}
		ev := next[evictIdx]
		delete(m.expiries, ev.ID)
		delete(m.pausedRemain, ev.ID)
		next = append(next[:evictIdx], next[evictIdx+1:]...)
	}
	m.Items.Set(next)
	return id
}

// PauseExpiry suspends auto-dismiss countdown for id while hovered or focused.
func (m *ToastManager) PauseExpiry(id string) {
	if m == nil || id == "" {
		return
	}
	m.ensureInit()
	if exp, ok := m.expiries[id]; ok {
		rem := time.Until(exp)
		if rem < 500*time.Millisecond {
			rem = 500 * time.Millisecond
		}
		m.pausedRemain[id] = rem
		delete(m.expiries, id)
	}
}

// ResumeExpiry resumes auto-dismiss countdown for id after hover/focus leaves.
func (m *ToastManager) ResumeExpiry(id string) {
	if m == nil || id == "" {
		return
	}
	m.ensureInit()
	if rem, ok := m.pausedRemain[id]; ok {
		m.expiries[id] = time.Now().Add(rem)
		delete(m.pausedRemain, id)
	}
}

// Dismiss removes the toast with id from the stack.
func (m *ToastManager) Dismiss(id string) {
	if m == nil || id == "" {
		return
	}
	m.ensureInit()
	delete(m.expiries, id)
	delete(m.pausedRemain, id)
	cur := m.Items.Peek()
	next := make([]Toast, 0, len(cur))
	changed := false
	for _, t := range cur {
		if t.ID != id {
			next = append(next, t)
		} else {
			changed = true
		}
	}
	if changed {
		m.Items.Set(next)
	}
}

// Clear dismisses all active toast notifications.
func (m *ToastManager) Clear() {
	if m == nil {
		return
	}
	m.ensureInit()
	clear(m.expiries)
	clear(m.pausedRemain)
	m.pendingDismiss = m.pendingDismiss[:0]
	m.Items.Set([]Toast{})
}

func (m *ToastManager) checkExpiries(p *ui.Painter) {
	m.ensureInit()
	items := m.Items.Peek()
	if len(items) == 0 {
		return
	}
	now := p.Now()
	var minRemain time.Duration
	for _, t := range items {
		if t.Duration <= 0 {
			continue
		}
		if _, paused := m.pausedRemain[t.ID]; paused {
			continue
		}
		exp, ok := m.expiries[t.ID]
		if !ok {
			exp = now.Add(t.Duration)
			m.expiries[t.ID] = exp
		}
		rem := exp.Sub(now)
		if rem <= 0 {
			m.pendingDismiss = append(m.pendingDismiss, t.ID)
		} else if minRemain == 0 || rem < minRemain {
			minRemain = rem
		}
	}
	if len(m.pendingDismiss) == 0 && minRemain > 0 {
		p.RepaintAfter(minRemain)
	}
}

func (m *ToastManager) flushExpired() {
	if len(m.pendingDismiss) == 0 {
		return
	}
	ids := append([]string(nil), m.pendingDismiss...)
	m.pendingDismiss = m.pendingDismiss[:0]
	for _, id := range ids {
		m.Dismiss(id)
	}
}

// RenderToastViewport mounts a non-blocking bottom-right toast stack inside a Relative container.
func RenderToastViewport(mgr *ToastManager) {
	if mgr == nil || mgr.Items == nil {
		return
	}
	ui.Dynamic(func() {
		items := mgr.Items.Get()
		if len(items) == 0 {
			return
		}
		ui.AfterFrame(func() {
			mgr.flushExpired()
		})
		ui.Column().
			PassThrough(true).
			Style(
				s.Position(s.Absolute),
				s.Right(16),
				s.Bottom(34),
				s.Width(320), s.MaxWidth(s.Percent(95)),
				s.Gap(8),
				s.Align(s.End),
			).
			Children(func() {
				ui.Box().PassThrough(true).Style(s.Position(s.Absolute), s.Width(1), s.Height(1)).Draw(func(p *ui.Painter, _ ui.Rect) {
					mgr.checkExpiries(p)
				})
				for _, item := range items {
					t := item
					accent := toneColor(t.Tone)
					ui.Row().
						PassThrough(false).
						OnHover(func(in bool) {
							if in {
								mgr.PauseExpiry(t.ID)
							} else {
								mgr.ResumeExpiry(t.ID)
							}
						}).
						Style(
							s.Width(s.Fill),
							s.Padding(10, 12),
							s.Gap(10),
							rad(7),
							s.Align(s.Center),
							s.Justify(s.SpaceBetween),
							s.Background(s.Palette.Surface),
							s.BorderWidth(1, 1, 1, 3),
							s.BorderColor(accent),
							s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: s.RGBA(0, 0, 0, 0.38)}),
						).
						Children(func() {
							ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
								if t.Title != "" {
									ui.Text(t.Title).Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(accent), s.SingleLine(true))
								}
								if t.Message != "" {
									ui.Text(SoftWrapTokens(t.Message, 28)).Style(s.FontSize(11), s.TextColor(s.Palette.Text))
								}
							})
							if t.ActionLabel != "" && t.OnAction != nil {
								ui.ButtonBase().
									Label(t.ActionLabel).
									OnClick(func() {
										t.OnAction()
										mgr.Dismiss(t.ID)
									}).
									Style(
										s.Height(24), s.Padding(0, 8), rad(4),
										s.Align(s.Center), s.Justify(s.Center),
										s.Background(accent.Alpha(0.16)),
										s.TextColor(accent),
										s.Hover(s.Background(accent.Alpha(0.28))),
										s.Cursor(s.CursorPointer), s.Shrink(0),
									).
									Children(func() {
										ui.Text(t.ActionLabel).Style(s.FontSize(10.5), s.FontWeight(s.Semibold))
									})
							}
							closeIconButton("Dismiss notification", func() {
								mgr.Dismiss(t.ID)
							})
						})
				}
			})
	})
}

// Progress renders a horizontal progress track clamped to [0, 100] with optional label.
func Progress(percent float32, tone Tone, label string) ui.Element {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	accent := toneColor(tone)
	return ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		if label != "" {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
				ui.Text(label).Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
				ui.Text(fmt.Sprintf("%.0f%%", percent)).Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
			})
		}
		ui.Box().Style(
			s.Width(s.Fill),
			s.Height(6),
			rad(3),
			s.Background(s.Palette.Border),
			s.Overflow(s.Clip),
		).Children(func() {
			ui.Box().Style(
				s.Width(s.Percent(percent)),
				s.Height(s.Fill),
				rad(3),
				s.Background(accent),
			)
		})
	})
}

// ProgressIndeterminate renders an animated endless shuttle progress track for tasks of unknown duration.
func ProgressIndeterminate(tone Tone, label string) ui.Element {
	accent := toneColor(tone)
	const cycle = 1350 * time.Millisecond
	buildTrack := func() ui.Element {
		var (
			started bool
			start   time.Time
		)
		return ui.Box().
			Role(ui.RoleProgress).
			Label(func() string {
				if label != "" {
					return label
				}
				return "Loading"
			}()).
			Style(s.Width(s.Fill), s.Height(6), rad(3)).
			Draw(func(p *ui.Painter, r ui.Rect) {
				if r.W < 4 || r.H < 1 {
					return
				}
				now := p.Now()
				if !started {
					start = now
					started = true
				}
				var cycles float64
				if !p.ReduceMotion() {
					cycles = float64(now.Sub(start)) / float64(cycle)
					p.AnimationFrame()
				}
				cr := float32(3)
				if p.Theme().Radius <= 0 {
					cr = 0
				}
				p.Clip(r, cr, func() {
					p.Fill(r, s.Palette.Border, cr)
					u := math.Mod(cycles+0.26, 1.0)
					eased := float32(0.5 - 0.5*math.Cos(u*math.Pi))
					segW := r.W * float32(0.24+0.20*math.Sin(u*math.Pi))
					segX := r.X - segW + eased*(r.W+segW*1.65)
					p.FillGradient(ui.Rect{X: segX, Y: r.Y, W: segW, H: r.H}, ui.LinearGradient{
						Angle: 90,
						Oklab: true,
						Stops: []ui.GradientStop{
							{Color: accent.Alpha(0.18), At: 0.0},
							{Color: accent, At: 0.55},
							{Color: accent.Alpha(0.85), At: 1.0},
						},
					}, cr)
				})
			})
	}
	if label == "" {
		return buildTrack()
	}
	return ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		ui.Text(label).Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
		buildTrack()
	})
}

// Spinner renders a compact animated elastic-arc loading spinner with semantic Tone coloring.
func Spinner(size float32, tone Tone) ui.Element {
	if size <= 0 {
		size = 18
	}
	accent := toneColor(tone)
	var (
		started bool
		start   time.Time
		path    ui.Path
	)
	const cycle = 1050 * time.Millisecond
	return ui.Box().
		Role(ui.RoleProgress).
		Label("Loading").
		Style(s.Width(size), s.Height(size), s.Shrink(0)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W < 2 || r.H < 2 {
				return
			}
			now := p.Now()
			if !started {
				start = now
				started = true
			}
			var cycles float64
			if !p.ReduceMotion() {
				cycles = float64(now.Sub(start)) / float64(cycle)
				p.AnimationFrame()
			}
			dim := min(r.W, r.H)
			sw := max(1.5, dim*0.12)
			cx, cy := r.X+r.W*0.5, r.Y+r.H*0.5
			radius := max(2.0, (dim-sw)*0.5-0.5)

			path.Reset().Circle(cx, cy, radius)
			p.StrokePath(&path, sw, accent.Alpha(0.18))

			sweep := float32(0.28 + 0.44*(0.5-0.5*math.Cos(cycles*2*math.Pi)))
			rotDeg := float32(math.Mod(cycles*360.0*1.35+295.0, 360.0))
			p.Transform(ui.Rotation(rotDeg).Around(cx, cy), func() {
				path.Reset().Circle(cx, cy, radius).Trim(0, sweep).Cap(ui.RoundCap)
				p.StrokePath(&path, sw, accent)
			})
		})
}

// InfoPopover renders an unobtrusive 18x18 info icon button implementing ISO 9241-115:2024
// progressive disclosure: contextual help stays out of the primary visual field until hovered or clicked.
func InfoPopover(title string, helpTextFn func() string) ui.Element {
	if title == "" {
		title = "More Info"
	}
	openSig := ui.NewSignal(false)
	btn := ui.ButtonBase().
		Label(title).
		Tooltip(func() string {
			if helpTextFn == nil {
				return ""
			}
			return helpTextFn()
		}).
		OnClick(func() {
			openSig.Update(func(v bool) bool { return !v })
		}).
		Style(
			s.Width(18),
			s.Height(18),
			s.Align(s.Center),
			s.Justify(s.Center),
			rad(9),
			s.TextColor(s.Palette.TextMuted),
			s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Accent)),
			s.Cursor(s.CursorPointer),
			s.Shrink(0),
		).
		Children(func() {
			ui.Icon(svgInfo).Style(s.Width(12), s.Height(12))
		})

	ui.Popover(btn, openSig, func(panel ui.Element) {
		panel.Style(
			s.MaxWidth(320),
			s.Padding(10, 12),
			rad(6),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.BorderStrong),
			s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: s.RGBA(0, 0, 0, 0.35)}),
		)
		ui.Column().Style(s.Gap(6), s.Width(s.Fill), s.MinWidth(0)).Children(func() {
			ui.Row().Style(s.Justify(s.SpaceBetween), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
				ui.Text(title).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent))
				closeIconButton("Close", func() {
					openSig.Set(false)
				})
			})
			ui.Text(func() string {
				if helpTextFn == nil {
					return ""
				}
				return helpTextFn()
			}).Style(s.FontSize(11), s.TextColor(s.Palette.Text), s.Width(s.Fill))
		})
	})
	return btn
}

// EmptyState renders a centered empty-state placeholder with optional icon, centered title and hint,
// and a wrapping centered CTA action row that adapts cleanly inside narrow containers.
func EmptyState(icon *ui.SVG, title, hint string, action func()) {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(12, 16),
		s.Gap(6),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.MinWidth(0),
	).Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Width(22), s.Height(22), s.TextColor(s.Palette.TextMuted), s.Opacity(0.7))
		}
		if title != "" {
			ui.Text(title).Style(
				s.Width(s.Fill),
				s.TextAlign(s.Center),
				s.FontSize(12),
				s.FontWeight(s.Semibold),
				s.TextColor(s.Palette.Text),
			)
		}
		if hint != "" {
			ui.Text(hint).Style(
				s.Width(s.Fill),
				s.TextAlign(s.Center),
				s.FontSize(11),
				s.TextColor(s.Palette.TextMuted),
			)
		}
		if action != nil {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Padding(4, 0, 0, 0),
				s.Gap(6),
				s.Wrap(true),
				s.Align(s.Center),
				s.Justify(s.Center),
			).Children(action)
		}
	})
}

// Skeleton renders a rounded placeholder block with a smooth animated GPU shimmer wave
// (resting automatically when desktop ReduceMotion is active and sharpening to 0px when Theme.Radius <= 0).
func Skeleton(width, height, radius float32) ui.Element {
	if height <= 0 {
		height = 14
	}
	if radius <= 0 {
		radius = 4
	}
	wAttr := s.Width(s.Fill)
	if width > 0 {
		wAttr = s.Width(width)
	}
	var (
		started bool
		start   time.Time
	)
	const cycle = 1500 * time.Millisecond
	return ui.Box().
		Style(wAttr, s.Height(height), rad(radius)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W < 2 || r.H < 2 {
				return
			}
			now := p.Now()
			if !started {
				start = now
				started = true
			}
			still := p.ReduceMotion()
			var cycles float64
			if !still {
				cycles = float64(now.Sub(start)) / float64(cycle)
				p.AnimationFrame()
			}
			cr := radius
			if t := p.Theme(); t != nil {
				if t.Radius <= 0 {
					cr = 0
				} else {
					cr = radius * (t.Radius / 4.0)
				}
			}
			p.Clip(r, cr, func() {
				p.Fill(r, s.Palette.SurfaceHover, cr)
				if !still {
					u := float32(math.Mod(cycles+0.35, 1.0))
					bandW := max(48, r.W*0.46)
					bandX := r.X - bandW + u*(r.W+bandW*2)
					hi := s.Palette.BorderStrong.Alpha(0.52)
					p.FillGradient(ui.Rect{X: bandX, Y: r.Y, W: bandW, H: r.H}, ui.LinearGradient{
						Angle: 100,
						Oklab: true,
						Stops: []ui.GradientStop{
							{Color: hi.Alpha(0.0), At: 0.0},
							{Color: hi, At: 0.5},
							{Color: hi.Alpha(0.0), At: 1.0},
						},
					}, 0)
				}
			})
		})
}

// ToastViewportOptions configures optional labels for toast viewports and top-layer overlays.
type ToastViewportOptions struct {
	DismissTooltip string
}

// RenderToastOverlay mounts the non-blocking toast notification stack inside a top-layer ui.Overlay
// so notifications remain crisp and interactive above modal dialog backdrops.
func RenderToastOverlay(mgr *ToastManager, _ ...ToastViewportOptions) {
	if mgr == nil || mgr.Items == nil {
		return
	}
	ui.Dynamic(func() {
		if len(mgr.Items.Get()) == 0 {
			return
		}
		ui.Overlay(func() {
			RenderToastViewport(mgr)
		})
	})
}
