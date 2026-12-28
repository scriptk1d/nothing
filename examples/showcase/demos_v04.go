// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/scriptk1d/nothing/card"
	"github.com/scriptk1d/nothing/explorer"
	"github.com/scriptk1d/nothing/feedback"
	"github.com/scriptk1d/nothing/form"
	"github.com/scriptk1d/nothing/hexview"
	"github.com/scriptk1d/nothing/icons"
	"github.com/scriptk1d/nothing/transfer"
)

func (a *showcaseState) renderFilesAndTransfersDemo() {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(12, 14),
		s.Gap(10),
		s.Overflow(s.Clip),
	).Children(func() {
		// Upper 58%: Commander Dual-Pane Virtual File Explorer (nothing/explorer)
		ui.Box().Style(
			s.Width(s.Fill),
			s.Height(0),
			s.Grow(3),
			s.MinHeight(0),
		).Children(func() {
			explorer.RenderDualPane(a.expLeft, a.expRight, explorer.DualPaneOptions{
				LeftTitle:  "WORKSPACE",
				RightTitle: "RELEASE STAGING",
				OnTransfer: func(srcPath, dstDir string) {
					a.toastMgr.Push("Transferred Item", srcPath+" -> "+dstDir, feedback.ToneSuccess)
					a.statusToast.Set("Copied " + srcPath + " into " + dstDir)
				},
				OnOpenFile: func(entry explorer.Entry) {
					a.statusToast.Set(fmt.Sprintf("Opened virtual file: %s (%s)", entry.Path, explorer.FormatSize(entry.Size)))
				},
			})
		})

		// Lower 42%: Live Transfer & Background Task Queue (nothing/transfer)
		ui.Box().Style(
			s.Width(s.Fill),
			s.Height(0),
			s.Grow(2),
			s.MinHeight(0),
		).Children(func() {
			transfer.Render(a.xferQueue, transfer.Options{
				Title: "Background Transfer & Sync Queue (nothing/transfer)",
				OnPause: func(id string) {
					a.statusToast.Set("Paused job: " + id)
				},
				OnResume: func(id string) {
					a.statusToast.Set("Resumed job: " + id)
				},
				OnRetry: func(id string) {
					a.toastMgr.Push("Retrying Transfer", "Re-queued "+id, feedback.ToneAccent)
				},
			})
		})
	})
}

func (a *showcaseState) renderFormsAndHexDemo() {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(12, 14),
		s.Gap(12),
		s.Overflow(s.Clip),
	).Children(func() {
		// Left 35%: Schema-Driven 3-Step Validated Wizard (nothing/form)
		ui.Column().Style(
			s.Width(0),
			s.Grow(11),
			s.Height(s.Fill),
			s.MinWidth(0),
			s.Overflow(s.Scroll),
		).Children(func() {
			card.Card(func() {
				card.Header(
					icons.Shield,
					"Schema Form & Wizard (nothing/form)",
					"Conditional VisibleWhen fields, range checks & step gating",
					nil,
				)
				form.RenderWizard(a.formWizard, form.WizardOptions{
					OnFinish: func(values map[string]string) {
						a.toastMgr.Push("Profile Deployed", values["service_name"]+" ("+values["protocol"]+":"+values["port"]+")", feedback.ToneSuccess)
						a.statusToast.Set("Validated & deployed profile: " + values["service_name"])
					},
				})
			})
		})

		// Right 65%: Virtualized 16-Byte/Row Binary Hex + ASCII Inspector (nothing/hexview)
		ui.Column().Style(
			s.Width(0),
			s.Grow(20),
			s.Height(s.Fill),
			s.MinWidth(0),
		).Children(func() {
			hexview.Render(a.hexState, hexview.Options{
				ShowInspector: true,
				VisibleRows:   13,
				OnSelectByte: func(offset int, val byte) {
					a.statusToast.Set(fmt.Sprintf("Inspected offset 0x%04X = 0x%02X (%d)", offset, val, val))
				},
			})
		})
	})
}
