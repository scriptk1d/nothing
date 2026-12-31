// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package panel provides atomic, zero-sibling-dependency disclosure and workflow
// navigation containers for MyGo applications: Accordion, slide-over Drawer,
// multi-step Stepper, and vertical Timeline.
package panel

import (
	"fmt"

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

// Tone selects semantic accent coloring for timeline dots and step markers.
type Tone string

const (
	ToneNeutral Tone = "neutral"
	ToneAccent  Tone = "accent"
	ToneSuccess Tone = "success"
	ToneWarning Tone = "warning"
	ToneDanger  Tone = "danger"
)

func toneColor(tone Tone) s.Color {
	switch tone {
	case ToneSuccess:
		return s.Hex("#34d399")
	case ToneWarning:
		return s.Hex("#fbbf24")
	case ToneDanger:
		return s.Hex("#f87171")
	case ToneAccent:
		return s.Palette.Accent
	default:
		return s.Hex("#94a3b8")
	}
}

var (
	svgChevronDown = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M4 6l4 4 4-4"/></svg>`))
	svgChevronRight = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M6 4l4 4-4 4"/></svg>`))
	svgCheck = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3.5 8.5L6.5 11.5L12.5 4.5"/></svg>`))
	svgClose = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M4.28 3.22a.75.75 0 0 0-1.06 1.06L6.94 8l-3.72 3.72a.75.75 0 1 0 1.06 1.06L8 9.06l3.72 3.72a.75.75 0 1 0 1.06-1.06L9.06 8l3.72-3.72a.75.75 0 0 0-1.06-1.06L8 6.94z"/></svg>`))
)

// AccordionItem defines one collapsible section inside an Accordion.
type AccordionItem struct {
	ID       string
	Title    string
	Subtitle string
	Badge    string
	Icon     *ui.SVG
	Body     func()
}

// AccordionOptions configures Accordion expansion mode.
type AccordionOptions struct {
	SingleExpand bool
	OnToggle     func(id string, expanded bool)
}

// NewOpenKeys creates a non-comparable reactive map signal for Accordion open state.
func NewOpenKeys(initial ...string) *ui.Signal[map[string]bool] {
	m := make(map[string]bool, len(initial))
	for _, k := range initial {
		if k != "" {
			m[k] = true
		}
	}
	return ui.NewSignalFunc(m, nil)
}

// ToggleAccordionKey flips id inside openKeys, collapsing siblings when singleExpand is true.
func ToggleAccordionKey(openKeys *ui.Signal[map[string]bool], id string, singleExpand bool) bool {
	if openKeys == nil || id == "" {
		return false
	}
	cur := openKeys.Peek()
	wasOpen := cur[id]
	var next map[string]bool
	if singleExpand {
		next = make(map[string]bool, 1)
		if !wasOpen {
			next[id] = true
		}
	} else {
		next = make(map[string]bool, len(cur)+1)
		for k, v := range cur {
			if v {
				next[k] = true
			}
		}
		if wasOpen {
			delete(next, id)
		} else {
			next[id] = true
		}
	}
	openKeys.Set(next)
	return !wasOpen
}

// Accordion renders a bordered stack of collapsible disclosure sections.
func Accordion(items []AccordionItem, openKeys *ui.Signal[map[string]bool], opts AccordionOptions) ui.Element {
	if openKeys == nil {
		openKeys = NewOpenKeys()
	}
	return ui.Column().Style(
		s.Width(s.Fill),
		rad(7),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Overflow(s.Clip),
	).Children(func() {
		for idx, entry := range items {
			it := entry
			isLast := idx == len(items)-1
			isItemOpen := func() bool {
				return openKeys.Get()[it.ID]
			}

			ui.ButtonBase().
				Label(it.Title).
				OnClick(func() {
					nowOpen := ToggleAccordionKey(openKeys, it.ID, opts.SingleExpand)
					if opts.OnToggle != nil {
						opts.OnToggle(it.ID, nowOpen)
					}
				}).
				Style(
					s.Width(s.Fill),
					s.Padding(10, 12),
					s.Gap(8),
					s.Align(s.Center),
					s.Justify(s.SpaceBetween),
					s.Background(s.Palette.Surface),
					s.Dynamic(func() s.Attr {
						borderBot := float32(1)
						if isLast && !isItemOpen() {
							borderBot = 0
						}
						return s.BorderWidth(0, 0, borderBot, 0)
					}),
					s.BorderColor(s.Palette.Border),
					s.Hover(s.Background(s.Palette.SurfaceHover)),
					s.Cursor(s.CursorPointer),
				).
				Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(8), s.MinWidth(0), s.Grow(1)).Children(func() {
						ui.Dynamic(func() {
							chev := svgChevronRight
							if isItemOpen() {
								chev = svgChevronDown
							}
							ui.Icon(chev).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.TextMuted), s.Shrink(0))
						})
						if it.Icon != nil {
							ui.Icon(it.Icon).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.Accent), s.Shrink(0))
						}
						ui.Column().Style(s.Gap(1), s.MinWidth(0)).Children(func() {
							ui.Text(it.Title).Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true))
							if it.Subtitle != "" {
								ui.Text(it.Subtitle).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
							}
						})
					})
					if it.Badge != "" {
						ui.Text(it.Badge).Style(
							s.FontSize(9.5),
							s.FontWeight(s.Semibold),
							s.TextColor(s.Palette.Accent),
							s.Background(s.Palette.Accent.Alpha(0.14)),
							s.Padding(1, 6),
							rad(4),
							s.Shrink(0),
						)
					}
				})

			if it.Body != nil {
				bodyBorder := float32(1)
				if isLast {
					bodyBorder = 0
				}
				ui.Show(isItemOpen, func() {
					ui.Column().Style(
						s.Width(s.Fill),
						s.Padding(10, 14),
						s.Gap(6),
						s.Background(s.Palette.Background),
						s.BorderWidth(0, 0, bodyBorder, 0),
						s.BorderColor(s.Palette.Border),
					).Children(it.Body)
				})
			}
		}
	})
}

// DrawerSide specifies which edge of the container a slide-over Drawer docks to.
type DrawerSide string

const (
	DrawerRight  DrawerSide = "right"
	DrawerLeft   DrawerSide = "left"
	DrawerBottom DrawerSide = "bottom"
)

// DrawerConfig configures a slide-over Drawer overlay inside a Relative root container.
type DrawerConfig struct {
	Open     *ui.Signal[bool]
	Side     DrawerSide
	Size     float32
	Title    string
	Subtitle string
	Body     func()
	Footer   func()
}

// Drawer mounts a reactive slide-over panel overlay with a backdrop scrim and Escape key
// dismiss binding inside a Relative container.
func Drawer(cfg DrawerConfig) {
	if cfg.Open == nil {
		return
	}
	side := cfg.Side
	if side == "" {
		side = DrawerRight
	}
	sz := cfg.Size
	if sz <= 0 {
		if side == DrawerBottom {
			sz = 260
		} else {
			sz = 360
		}
	}

	ui.Show(func() bool { return cfg.Open.Get() }, func() {
		ui.Shortcut(0, ui.KeyEscape, func() {
			cfg.Open.Set(false)
		})
		ui.Box().
			OnClick(func() { cfg.Open.Set(false) }).
			Style(
				s.Position(s.Absolute),
				s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
				s.Background(s.RGBA(0, 0, 0, 0.52)),
			).
			Children(func() {
				var posAttrs []s.Attr
				switch side {
				case DrawerLeft:
					posAttrs = []s.Attr{
						s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Left(0),
						s.Width(sz), s.MaxWidth(s.Percent(90)),
						s.BorderWidth(0, 1, 0, 0),
					}
				case DrawerBottom:
					posAttrs = []s.Attr{
						s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0),
						s.Height(sz), s.MaxHeight(s.Percent(85)),
						s.BorderWidth(1, 0, 0, 0),
					}
				default:
					posAttrs = []s.Attr{
						s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Right(0),
						s.Width(sz), s.MaxWidth(s.Percent(90)),
						s.BorderWidth(0, 0, 0, 1),
					}
				}

				sheet := ui.Column().
					Role(ui.RoleDialog).
					OnClick(func() {}).
					Style(posAttrs...).
					Style(
						s.Background(s.Palette.Surface),
						s.BorderColor(s.Palette.BorderStrong),
						s.Shadow(s.BoxShadow{Y: 0, Blur: 32, Color: s.RGBA(0, 0, 0, 0.45)}),
						s.Overflow(s.Clip),
					)

				sheet.Children(func() {
					// Header
					ui.Row().Style(
						s.Width(s.Fill),
						s.Padding(12, 16),
						s.Align(s.Center),
						s.Justify(s.SpaceBetween),
						s.BorderWidth(0, 0, 1, 0),
						s.BorderColor(s.Palette.Border),
						s.Shrink(0),
					).Children(func() {
						ui.Column().Style(s.Gap(2), s.MinWidth(0), s.Grow(1)).Children(func() {
							if cfg.Title != "" {
								ui.Text(cfg.Title).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text), s.SingleLine(true))
							}
							if cfg.Subtitle != "" {
								ui.Text(cfg.Subtitle).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
							}
						})
						ui.ButtonBase().
							Label("Close drawer").
							Tooltip("Close (Esc)").
							OnClick(func() { cfg.Open.Set(false) }).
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
					})

					// Scrollable body constrained via s.Height(0), s.Grow(1), s.MinHeight(0)
					ui.Column().Style(
						s.Width(s.Fill),
						s.Height(0),
						s.Grow(1),
						s.MinHeight(0),
						s.Padding(14, 16),
						s.Gap(10),
						s.Overflow(s.Scroll),
					).Children(func() {
						if cfg.Body != nil {
							cfg.Body()
						}
					})

					// Sticky footer
					if cfg.Footer != nil {
						ui.Row().Style(
							s.Width(s.Fill),
							s.Padding(10, 16),
							s.Gap(8),
							s.Align(s.Center),
							s.Justify(s.End),
							s.Background(s.Palette.Background),
							s.BorderWidth(1, 0, 0, 0),
							s.BorderColor(s.Palette.Border),
							s.Shrink(0),
						).Children(cfg.Footer)
					}
				})
			})
	})
}

// StepItem describes one stage in a horizontal workflow Stepper.
type StepItem struct {
	Title    string
	Subtitle string
}

// StepperOptions configures a Stepper widget.
type StepperOptions struct {
	Clickable bool
	OnChange  func(stepIdx int)
}

// Stepper renders a multi-step progress header with completed checkmarks, active accent ring,
// and horizontal connector rails.
func Stepper(steps []StepItem, activeIdx *ui.Signal[int], opts StepperOptions) ui.Element {
	if activeIdx == nil {
		activeIdx = ui.NewSignal(0)
	}
	return ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Dynamic(func() {
			cur := activeIdx.Get()
			for idx, item := range steps {
				i := idx
				st := item
				completed := i < cur
				isActive := i == cur

				circleBg := s.Palette.Background
				circleBorder := s.Palette.BorderStrong
				circleFg := s.Palette.TextMuted
				titleFg := s.Palette.TextMuted
				if completed {
					circleBg = s.Hex("#34d399")
					circleBorder = s.Hex("#34d399")
					circleFg = s.Hex("#0f172a")
					titleFg = s.Palette.Text
				} else if isActive {
					circleBg = s.Palette.Accent
					circleBorder = s.Palette.Accent
					circleFg = s.Hex("#ffffff")
					titleFg = s.Palette.Text
				}

				var stepNode ui.Element
				if opts.Clickable {
					stepNode = ui.ButtonBase().
						Label(st.Title).
						Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Shrink(0), s.Cursor(s.CursorPointer)).
						OnClick(func() {
							activeIdx.Set(i)
							if opts.OnChange != nil {
								opts.OnChange(i)
							}
						})
				} else {
					stepNode = ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Shrink(0))
				}
				stepNode.Children(func() {
					ui.Box().Style(
						s.Width(24), s.Height(24),
						s.Dynamic(func() s.Attr {
							if radPx(4) <= 0 {
								return s.Radius(0)
							}
							return s.Radius(12)
						}),
						s.Align(s.Center), s.Justify(s.Center),
						s.Background(circleBg),
						s.BorderWidth(1.5), s.BorderColor(circleBorder),
						s.Shrink(0),
					).Children(func() {
						if completed {
							ui.Icon(svgCheck).Style(s.Width(12), s.Height(12), s.TextColor(circleFg))
						} else {
							ui.Text(fmt.Sprintf("%d", i+1)).Style(
								s.Font("monospace"), s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(circleFg),
							)
						}
					})
					ui.Column().Style(s.Gap(1)).Children(func() {
						ui.Text(st.Title).Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(titleFg), s.SingleLine(true))
						if st.Subtitle != "" {
							ui.Text(st.Subtitle).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
						}
					})
				})

				if i < len(steps)-1 {
					railCol := s.Palette.Border
					if i < cur {
						railCol = s.Hex("#34d399").Alpha(0.65)
					}
					ui.Box().Style(s.Grow(1), s.MinWidth(14), s.Height(2), rad(1), s.Background(railCol))
				}
			}
		})
	})
}

// TimelineEvent describes one chronological entry in a vertical Timeline.
type TimelineEvent struct {
	Title     string
	Timestamp string
	Detail    string
	Tone      Tone
}

// Timeline renders a vertical activity log with semantic color nodes and connecting rails.
func Timeline(events []TimelineEvent) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.Gap(0)).Children(func() {
		for idx, item := range events {
			ev := item
			isLast := idx == len(events)-1
			dotCol := toneColor(ev.Tone)

			ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Stretch)).Children(func() {
				// Left rail column (dot + vertical stem)
				ui.Column().Style(s.Width(16), s.Align(s.Center), s.Shrink(0)).Children(func() {
					ui.Box().Style(
						s.Width(10), s.Height(10),
						s.Dynamic(func() s.Attr {
							if radPx(4) <= 0 {
								return s.Radius(0)
							}
							return s.Radius(5)
						}),
						s.Background(dotCol),
						s.BorderWidth(2), s.BorderColor(s.Palette.Surface),
						s.Shrink(0),
					)
					if !isLast {
						ui.Box().Style(s.Width(1.5), s.Grow(1), s.MinHeight(16), s.Background(s.Palette.Border))
					}
				})

				// Event content column
				botPad := float32(12)
				if isLast {
					botPad = 2
				}
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2), s.Padding(0, 0, botPad, 0)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
						ui.Text(ev.Title).Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true))
						if ev.Timestamp != "" {
							ui.Text(ev.Timestamp).Style(s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.Shrink(0))
						}
					})
					if ev.Detail != "" {
						ui.Text(ev.Detail).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
					}
				})
			})
		}
	})
}
