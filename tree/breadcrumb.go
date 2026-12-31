// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package tree

import (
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

var (
	svgArrowUp = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M8 2.5 3.25 7.25l1.06 1.06 2.94-2.94V13.5h1.5V5.37l2.94 2.94 1.06-1.06z"/></svg>`))
	svgChevronRight = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M5.97 3.22a.75.75 0 0 1 1.06 0l4.25 4.25a.75.75 0 0 1 0 1.06l-4.25 4.25a.75.75 0 0 1-1.06-1.06L9.69 8 5.97 4.28a.75.75 0 0 1 0-1.06z"/></svg>`))
)

// BreadcrumbSegment describes one clickable segment in a drill-down breadcrumb trail.
type BreadcrumbSegment struct {
	Label      string
	FocusValue string
	DropTarget string
	AccentHex  string
}

// BreadcrumbOptions optionally overrides icons and tooltips in RenderBreadcrumbBarWithOptions.
type BreadcrumbOptions struct {
	UpIcon        *ui.SVG
	SeparatorIcon *ui.SVG
	UpTooltip     string
}

// RenderBreadcrumbBar renders a file-manager style directory navigation bar
// with an Up button, clickable breadcrumb segments, optional drag-drop binding, and trailing controls.
func RenderBreadcrumbBar(
	parentFocus string,
	parentDropTarget string,
	segments []BreadcrumbSegment,
	onNavigate func(targetFocus string),
	bindDrop func(el ui.Element, dropTarget string) ui.Element,
	rightExtra func(),
) {
	RenderBreadcrumbBarWithOptions(parentFocus, parentDropTarget, segments, onNavigate, bindDrop, rightExtra, BreadcrumbOptions{})
}

// RenderBreadcrumbBarWithOptions renders a drill-down breadcrumb bar with customizable vector icons.
func RenderBreadcrumbBarWithOptions(
	parentFocus string,
	parentDropTarget string,
	segments []BreadcrumbSegment,
	onNavigate func(targetFocus string),
	bindDrop func(el ui.Element, dropTarget string) ui.Element,
	rightExtra func(),
	opts BreadcrumbOptions,
) {
	if len(segments) == 0 {
		return
	}
	upIcon := opts.UpIcon
	if upIcon == nil {
		upIcon = svgArrowUp
	}
	sepIcon := opts.SeparatorIcon
	if sepIcon == nil {
		sepIcon = svgChevronRight
	}
	upTip := opts.UpTooltip
	if upTip == "" {
		upTip = "Navigate Up"
	}

	ui.Row().
		Style(
			s.Width(s.Fill),
			s.Margin(2, 6, 2, 6),
			s.Padding(3, 6),
			s.Gap(4),
			s.Align(s.Center),
			rad(4),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Accent.Alpha(0.55)),
			s.Overflow(s.Clip),
		).
		Children(func() {
			atRoot := len(segments) <= 1 || parentFocus == ""
			effTip := upTip
			upCur := s.CursorPointer
			upOp := float32(1.0)
			if atRoot {
				effTip = "Already at top level"
				upCur = s.CursorDefault
				upOp = 0.45
			}
			upBtn := ui.ButtonBase().
				Label("Up").
				Tooltip(effTip).
				Disabled(atRoot).
				Style(
					s.Height(24),
					s.Padding(0, 6),
					s.Gap(3),
					s.Align(s.Center),
					rad(3),
					s.Background(s.Palette.SurfaceHover),
					s.Opacity(upOp),
					s.Cursor(upCur),
					s.Shrink(0),
				)
			if !atRoot {
				upBtn.Style(s.Hover(s.Background(s.Palette.Accent.Alpha(0.22)))).
					OnClick(func() {
						if onNavigate != nil {
							onNavigate(parentFocus)
						}
					})
			}
			if bindDrop != nil {
				upBtn = bindDrop(upBtn, parentDropTarget)
			}
			upBtn.Children(func() {
				ui.Icon(upIcon).Style(s.Width(11), s.Height(11), s.TextColor(s.Palette.Accent), s.Shrink(0))
			})

			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(2), s.Overflow(s.Clip)).Children(func() {
				for idx, seg := range segments {
					segCopy := seg
					isLast := idx == len(segments)-1
					if idx > 0 {
						ui.Icon(sepIcon).Style(s.Width(10), s.Height(10), s.TextColor(s.Palette.TextMuted), s.Shrink(0))
					}
					fg := s.Palette.TextMuted
					weight := s.Regular
					if isLast {
						fg = s.Palette.Text
						weight = s.Semibold
					}
					if segCopy.AccentHex != "" {
						fg = s.Hex(segCopy.AccentHex)
					}
					crumb := ui.ButtonBase().
						Label(segCopy.Label).
						Tooltip(segCopy.Label).
						Style(
							s.Height(20),
							s.Padding(0, 4),
							rad(3),
							s.Align(s.Center),
							s.Hover(s.Background(s.Palette.SurfaceHover)),
							s.Cursor(s.CursorPointer),
							s.Shrink(0),
						).
						OnClick(func() {
							if onNavigate != nil {
								onNavigate(segCopy.FocusValue)
							}
						})
					if bindDrop != nil {
						crumb = bindDrop(crumb, segCopy.DropTarget)
					}
					crumb.Children(func() {
						ui.Text(segCopy.Label).Style(
							s.FontSize(11),
							s.FontWeight(weight),
							s.TextColor(fg),
							s.SingleLine(true),
						)
					})
				}
			})

			if rightExtra != nil {
				rightExtra()
			}
		})
}
