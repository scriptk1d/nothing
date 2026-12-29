// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package main

import (
	"fmt"
	"runtime"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/scriptk1d/nothing/autostart"
	"github.com/scriptk1d/nothing/badge"
	"github.com/scriptk1d/nothing/button"
	"github.com/scriptk1d/nothing/card"
	"github.com/scriptk1d/nothing/conflict"
	"github.com/scriptk1d/nothing/icons"
	"github.com/scriptk1d/nothing/lockscreen"
	"github.com/scriptk1d/nothing/updater"
	"github.com/scriptk1d/nothing/workbench"
)

type showcasePluginMod struct {
	id string
}

func (m showcasePluginMod) ID() string { return m.id }

func (m showcasePluginMod) Register(k *workbench.Kernel) error {
	k.RegisterPanel(workbench.PanelSpec{
		ID:            "modules-nav",
		ModuleID:      m.id,
		FallbackTitle: "Modules",
		Slot:          workbench.SlotLeft,
		DefaultOpen:   true,
		Order:         1,
		Render: func(k *workbench.Kernel) {
			ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
				for _, name := range []string{"updater.service", "workbench.kernel", "lockscreen.guard", "conflict.policy", "autostart.os"} {
					ui.Text("• "+name).Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(s.Palette.Text))
				}
			})
		},
	})
	k.RegisterPanel(workbench.PanelSpec{
		ID:            "task-log",
		ModuleID:      m.id,
		FallbackTitle: "Tasks",
		Slot:          workbench.SlotBottom,
		DefaultOpen:   true,
		Order:         1,
		Render: func(k *workbench.Kernel) {
			ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
				ui.Text("[kernel] 5 modular platform packages registered with 0 sibling imports").Style(
					s.Font("monospace"), s.FontSize(10.5), s.TextColor(s.Palette.Accent),
				)
				ui.Text("[updater] GitHub Releases channel=stable checksum=SHA256+Ed25519 ready").Style(
					s.Font("monospace"), s.FontSize(10.5), s.TextColor(s.Palette.TextMuted),
				)
			})
		},
	})
	k.RegisterPanel(workbench.PanelSpec{
		ID:            "cap-inspector",
		ModuleID:      m.id,
		FallbackTitle: "Capabilities",
		Slot:          workbench.SlotRight,
		DefaultOpen:   false,
		Order:         1,
		Render: func(k *workbench.Kernel) {
			ui.Text("Type-safe Provide[T] / Use[T] registry active.").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		},
	})
	k.RegisterLauncher(workbench.LauncherSpec{
		ID:            "open-telemetry",
		ModuleID:      m.id,
		FallbackTitle: "Open Telemetry Tab",
		Order:         1,
		OnLaunch: func(k *workbench.Kernel) {
			k.OpenTab(&workbench.TabSpec{
				ID:       "telemetry",
				ModuleID: m.id,
				Title:    ui.NewSignal("Telemetry"),
				Closable: true,
				Render: func(k *workbench.Kernel) {
					ui.Text("Live modular workspace tab hosted inside workbench.RenderShell.").Style(
						s.FontSize(11.5), s.TextColor(s.Palette.Text),
					)
				},
			})
		},
	})
	k.RegisterStatusItem(workbench.StatusItemSpec{
		ID:         "mod-count",
		ModuleID:   m.id,
		AlignRight: true,
		Text:       func(*workbench.Kernel) string { return "34 atomic pkgs · CGO=0" },
	})
	return nil
}

func newShowcasePlatformState() (*updater.Controller, *workbench.Kernel, *lockscreen.State, *conflict.ModalState) {
	updCtrl := updater.NewController("v0.5.1", updater.Config{
		Owner:   "scriptk1d",
		Repo:    "nothing",
		AppName: "nothing",
		Channel: updater.ChannelStable,
	})
	updCtrl.ApplyCheckResult(updater.Result{
		Status:         updater.StatusUpdateAvailable,
		Channel:        updater.ChannelStable,
		CurrentVersion: "0.5.1",
		LatestVersion:  "0.6.0",
		AssetName:      "nothing-showcase-linux-amd64.tar.gz",
		AssetSize:      13_600_000,
		MatchedFormat:  updater.FormatPortableTar,
		Env: updater.RuntimeEnv{
			GOOS:   runtime.GOOS,
			GOARCH: runtime.GOARCH,
			Method: updater.InstallPortable,
		},
		Candidates: []updater.CandidateAsset{
			{
				Asset:       updater.ReleaseAsset{Name: "nothing-showcase-linux-amd64.tar.gz", DownloadURL: "https://github.com/scriptk1d/nothing/releases/latest", Size: 13_600_000},
				Format:      updater.FormatPortableTar,
				Recommended: true,
			},
			{
				Asset:  updater.ReleaseAsset{Name: "nothing-showcase-macos.tar.gz", DownloadURL: "https://github.com/scriptk1d/nothing/releases/latest", Size: 15_200_000},
				Format: updater.FormatMacAppZip,
			},
		},
		Changelog: updater.ParseConciseChangelog(
			"## Highlights\n"+
				"- **Online Updater (`nothing/updater`)**: GitHub Releases Stable/Beta channel switching, SHA-256 + Ed25519 verification, concise changelog parser, and cross-platform atomic self-update.\n"+
				"- **Modular Workbench (`nothing/workbench`)**: Type-safe `Provide[T]`/`Use[T]` capability kernel, 5-zone dockable slots, background task scheduler, and close guards.\n"+
				"- **Privacy Lock Screen (`nothing/lockscreen`)**: Pure-Go stdlib PBKDF2-HMAC-SHA256 credential gate with exponential brute-force cooldown and idle timeout.\n"+
				"- **File Conflict Modal (`nothing/conflict`)**: Side-by-side collision resolver with inline rename validation and batch Apply-to-All policy.\n"+
				"- **Launch-at-Login (`nothing/autostart`)**: Pure-Go XDG `.desktop`, macOS `LaunchAgent` plist, and Windows `HKCU\\...\\Run` manager.",
			"0.6.0",
			"nothing",
		),
		CheckedAt: "22:00:00",
	})

	wbKernel, _ := workbench.NewKernel(workbench.AppSpec{
		ID:      "nothing-platform-demo",
		Title:   "Modular Shell",
		Version: "v0.6.0",
		Modules: []workbench.Module{showcasePluginMod{id: "platform-demo"}},
	})
	wbKernel.OpenTab(&workbench.TabSpec{
		ID:       "welcome-tab",
		ModuleID: "platform-demo",
		Title:    ui.NewSignal("Overview.mod"),
		Closable: false,
		Render: func(k *workbench.Kernel) {
			ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				ui.Text("Zero-Coupled Modular Application Kernel").Style(s.FontSize(12.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
				ui.Text("Register dockable Left/Right/Bottom panels, center tabs, typed capabilities, scoped JSON persistence, and background tasks without sibling imports.").Style(
					s.FontSize(11), s.TextColor(s.Palette.TextMuted),
				)
			})
		},
	})

	lockSt := lockscreen.NewState()
	_ = lockSt.SetPassword("nothing")

	conflictSt := conflict.NewModalState()
	return updCtrl, wbKernel, lockSt, conflictSt
}

func (a *showcaseState) renderPlatformSection() {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(12, 16),
		s.Gap(12),
		s.Overflow(s.Scroll),
	).Children(func() {
		updater.RenderBanner(a.updCtrl, func() {
			a.statusToast.Set("Online updater banner clicked -> viewing v0.6.0 release notes")
		})

		// Top row: Online Updater Studio + Security/Conflict/Autostart Platform Controls
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Stretch)).Children(func() {
			ui.Box().Style(s.Width(0), s.Grow(1.35)).Children(func() {
				updater.RenderCard(a.updCtrl, updater.CardOptions{
					Title:          "Online Release Updater (nothing/updater)",
					MaxNotesHeight: 150,
					OnCheck: func() {
						a.statusToast.Set("Simulated GitHub Releases check on " + string(a.updCtrl.Channel.Peek()) + " channel")
					},
					OnDownload: func() {
						a.updCtrl.Downloaded.Set(&updater.DownloadedUpdate{
							Version:        "0.6.0",
							Asset:          a.updCtrl.SelectedCand.Peek().Asset,
							SHA256Verified: true,
						})
						a.statusToast.Set("Update package downloaded and verified with SHA-256")
					},
					OnInstall: func() {
						a.statusToast.Set("Install & Restart ready (atomic self-replace + detached relaunch)")
					},
				})
			})

			ui.Box().Style(s.Width(0), s.Grow(1)).Children(func() {
				card.Card(func() {
					card.Header(icons.Shield, "Security, Conflict & Autostart", "lockscreen · conflict · autostart", func() {
						badge.Status("PURE-GO", badge.ToneSuccess)
					})
					ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
						ui.Text("Launch interactive overlays or inspect OS-native Launch-at-Login registration targets.").Style(
							s.FontSize(11), s.TextColor(s.Palette.TextMuted),
						)
						ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Wrap(true)).Children(func() {
							button.Primary("Preview Lock Screen", func() {
								a.lockState.Lock()
								a.statusToast.Set("Lock screen engaged (demo passphrase: \"nothing\")")
							})
							button.Secondary("File Conflict Modal", func() {
								a.conflictSt.OpenPrompt(conflict.Request{
									DestDir:       "/workspace/releases/v0.6.0",
									Incoming:      conflict.FileMeta{Name: "bundle-linux-amd64.tar.gz", Size: 13_600_000, ModTime: time.Now()},
									Existing:      conflict.FileMeta{Name: "bundle-linux-amd64.tar.gz", Size: 12_900_000, ModTime: time.Now().Add(-2 * time.Hour)},
									ExistingNames: []string{"bundle-linux-amd64.tar.gz"},
									ShowApplyAll:  true,
								}, func(dec conflict.Decision) {
									a.statusToast.Set(fmt.Sprintf("Conflict resolved: action=%s newName=%q applyAll=%v", dec.Action, dec.NewName, dec.ApplyAll))
								})
							})
						})

						// Cross-OS Autostart entry locations
						ui.Column().Style(
							s.Width(s.Fill), s.Padding(8, 10), s.Gap(4), showcaseRad(4),
							s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
						).Children(func() {
							ui.Text("Launch-at-Login Targets (nothing/autostart)").Style(
								s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent),
							)
							for _, pair := range [][2]string{
								{"Linux", "linux"},
								{"macOS", "darwin"},
								{"Windows", "windows"},
							} {
								loc, _ := autostart.EntryLocation(autostart.Config{
									AppID:       "io.github.scriptk1d.nothing",
									DisplayName: "nothing",
									GOOS:        pair[1],
								})
								ui.Text(fmt.Sprintf("%s: %s", pair[0], loc)).Style(
									s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.TextMuted),
								)
							}
						})
					})
				})
			})
		})

		// Bottom row: Live 5-Zone Modular Workbench Shell
		card.Card(func() {
			card.Header(icons.Container, "Modular Application Shell & Capability Kernel (nothing/workbench)",
				"5-zone dockable slots, typed Provide[T]/Use[T] capabilities, scoped store & close guards", func() {
					badge.Pill("KERNEL", badge.ToneAccent)
				})
			workbench.RenderShell(a.wbKernel, workbench.ShellOptions{
				Height:     240,
				LeftWidth:  210,
				RightWidth: 210,
				BottomH:    72,
			})
		})
	})
}
