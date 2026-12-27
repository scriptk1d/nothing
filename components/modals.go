// SPDX-License-Identifier: LicenseRef-MIT-No-Anthropic AND LicenseRef-MITNC-1.1
// Copyright (c) 2026 scriptk1d

package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ModalBackdropAlpha is the standardized backdrop scrim opacity for modal dialogs.
const ModalBackdropAlpha = 0.60

// ModalBackdropColor returns the unified modal backdrop scrim color.
func ModalBackdropColor() s.Color {
	return s.RGBA(0, 0, 0, ModalBackdropAlpha)
}

// ApplyCompactDialogPanelStyle applies standardized chrome to compact alert or form modals.
func ApplyCompactDialogPanelStyle(panel ui.Element, preferredW float32) {
	w := preferredW
	if w <= 0 {
		w = 460
	}
	panel.Role(ui.RoleDialog).Style(
		s.Width(w),
		s.MinWidth(300),
		s.MaxWidth(s.Percent(95)),
		s.MaxHeight(s.Percent(92)),
		s.Padding(16, 20),
		s.Radius(8),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.BorderStrong),
		s.Shadow(s.BoxShadow{Y: 10, Blur: 28, Color: s.RGBA(0, 0, 0, 0.42)}),
		s.Overflow(s.Clip),
	)
}

// RenderEmptyState renders a centered empty-state placeholder with optional icon, title, hint, and action.
func RenderEmptyState(icon *ui.SVG, title, hint string, action func()) {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(20, 16),
		s.Gap(6),
		s.Align(s.Center),
		s.Justify(s.Center),
	).Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Width(22), s.Height(22), s.TextColor(s.Palette.TextMuted), s.Opacity(0.7))
		}
		if title != "" {
			ui.Text(title).Style(
				s.FontSize(12),
				s.FontWeight(s.Semibold),
				s.TextColor(s.Palette.Text),
			)
		}
		if hint != "" {
			ui.Text(hint).Style(
				s.FontSize(11),
				s.TextColor(s.Palette.TextMuted),
			)
		}
		if action != nil {
			ui.Row().Style(s.Padding(4, 0, 0, 0)).Children(action)
		}
	})
}
