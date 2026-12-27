// SPDX-License-Identifier: LicenseRef-MIT-No-Anthropic AND LicenseRef-MITNC-1.1
// Copyright (c) 2026 scriptk1d

package tree

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/scriptk1d/nothing/icons"
)

// BreadcrumbSegment describes one clickable segment in a drill-down breadcrumb trail.
type BreadcrumbSegment struct {
	Label      string
	FocusValue string
	DropTarget string
	AccentHex  string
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
	if len(segments) == 0 {
		return
	}
	ui.Row().
		Style(
			s.Width(s.Fill),
			s.Margin(2, 6, 2, 6),
			s.Padding(3, 6),
			s.Gap(4),
			s.Align(s.Center),
			s.Radius(4),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Accent.Alpha(0.55)),
			s.Overflow(s.Clip),
		).
		Children(func() {
			upBtn := ui.ButtonBase().
				Label("Up").
				Tooltip("Navigate Up").
				Style(
					s.Height(20),
					s.Padding(0, 5),
					s.Gap(3),
					s.Align(s.Center),
					s.Radius(3),
					s.Background(s.Palette.SurfaceHover),
					s.Hover(s.Background(s.Palette.Accent.Alpha(0.22))),
					s.Cursor(s.CursorPointer),
					s.Shrink(0),
				).
				OnClick(func() {
					if onNavigate != nil {
						onNavigate(parentFocus)
					}
				})
			if bindDrop != nil {
				upBtn = bindDrop(upBtn, parentDropTarget)
			}
			upBtn.Children(func() {
				ui.Icon(icons.ArrowUp).Style(s.Width(11), s.Height(11), s.TextColor(s.Palette.Accent), s.Shrink(0))
			})

			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(2), s.Overflow(s.Clip)).Children(func() {
				for idx, seg := range segments {
					segCopy := seg
					isLast := idx == len(segments)-1
					if idx > 0 {
						ui.Icon(icons.ChevronRight).Style(s.Width(10), s.Height(10), s.TextColor(s.Palette.TextMuted), s.Shrink(0))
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
							s.Radius(3),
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
