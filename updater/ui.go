// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package updater

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"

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

// Controller manages reactive UI signals and background goroutine lifecycle for online updates.
type Controller struct {
	CurrentVersion string
	Config         Config

	Channel          *ui.Signal[Channel]
	Checking         *ui.Signal[bool]
	Result           *ui.Signal[Result]
	SelectedCand     *ui.Signal[CandidateAsset]
	Downloading      *ui.Signal[bool]
	DownloadProgress *ui.Signal[DownloadProgress]
	DownloadError    *ui.Signal[string]
	Downloaded       *ui.Signal[*DownloadedUpdate]
	Applying         *ui.Signal[bool]
	ApplyError       *ui.Signal[string]
	BannerDismissed  *ui.Signal[bool]

	// Optional hooks for host integration or unit testing.
	OnOpenURL        func(url string)
	OnRestartReady   func(res ApplyResult)
	ApplyOverride    func(ctx context.Context, dl DownloadedUpdate, opts ApplyOptions) (ApplyResult, error)
	PrivilegedRunner func(ctx context.Context, script string, sudoPassword string) (string, error)

	mu          sync.Mutex
	uiCtx       *ui.Context
	checkCancel context.CancelFunc
	checkGen    atomic.Uint64
	dlGen       atomic.Uint64
	dlCancel    context.CancelFunc
}

// NewController constructs a reactive update Controller for currentVersion and cfg.
func NewController(currentVersion string, cfg Config) *Controller {
	ch := NormalizeChannel(string(cfg.Channel))
	cfg.Channel = ch
	cur := NormalizeVersion(currentVersion)
	return &Controller{
		CurrentVersion:   cur,
		Config:           cfg,
		Channel:          ui.NewSignal(ch),
		Checking:         ui.NewSignal(false),
		Result:           ui.NewSignalFunc(Result{Status: StatusIdle, Channel: ch, CurrentVersion: cur}, nil),
		SelectedCand:     ui.NewSignalFunc(CandidateAsset{}, nil),
		Downloading:      ui.NewSignal(false),
		DownloadProgress: ui.NewSignalFunc(DownloadProgress{}, nil),
		DownloadError:    ui.NewSignal(""),
		Downloaded:       ui.NewSignalFunc[*DownloadedUpdate](nil, nil),
		Applying:         ui.NewSignal(false),
		ApplyError:       ui.NewSignal(""),
		BannerDismissed:  ui.NewSignal(false),
	}
}

func (c *Controller) postUI(fn func()) {
	c.mu.Lock()
	ctx := c.uiCtx
	c.mu.Unlock()
	if ctx != nil {
		ctx.Post(fn)
	} else {
		fn()
	}
}

// ApplyCheckResult updates reactive state from a completed Result (useful for live checks or preview demos).
func (c *Controller) ApplyCheckResult(res Result) {
	c.Checking.Set(false)
	c.DownloadError.Set("")
	c.ApplyError.Set("")
	c.Downloaded.Set(nil)
	c.BannerDismissed.Set(false)
	if len(res.Candidates) > 0 {
		c.SelectedCand.Set(res.Candidates[0])
	} else if res.AssetName != "" && res.DownloadURL != "" {
		_, fmtKind, _, isUni := ClassifyAssetFormat(res.AssetName)
		c.SelectedCand.Set(CandidateAsset{
			Asset:       ReleaseAsset{Name: res.AssetName, DownloadURL: res.DownloadURL, Size: res.AssetSize},
			Format:      fmtKind,
			IsUniversal: isUni,
			Recommended: true,
		})
	} else {
		c.SelectedCand.Set(CandidateAsset{})
	}
	c.Result.Set(res)
}

// SetChannel switches between ChannelStable and ChannelPrerelease and optionally triggers a fresh check.
func (c *Controller) SetChannel(ch Channel, triggerCheck bool) {
	norm := NormalizeChannel(string(ch))
	c.Channel.Set(norm)
	c.mu.Lock()
	c.Config.Channel = norm
	c.mu.Unlock()
	c.CancelDownload()
	c.Downloaded.Set(nil)
	if triggerCheck {
		c.CheckAsync()
	}
}

// CheckAsync launches a non-blocking GitHub Release update check with generation isolation.
func (c *Controller) CheckAsync() {
	c.mu.Lock()
	if c.checkCancel != nil {
		c.checkCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	c.checkCancel = cancel
	cfg := c.Config
	cfg.Channel = c.Channel.Peek()
	curVer := c.CurrentVersion
	c.mu.Unlock()

	gen := c.checkGen.Add(1)
	c.Checking.Set(true)
	c.DownloadError.Set("")
	c.ApplyError.Set("")

	go func() {
		res := CheckLatest(ctx, curVer, cfg)
		if ctx.Err() != nil || c.checkGen.Load() != gen {
			return
		}
		c.postUI(func() {
			if c.checkGen.Load() != gen {
				return
			}
			c.ApplyCheckResult(res)
		})
	}()
}

// CancelCheck aborts any active update check in progress (UI3-3).
func (c *Controller) CancelCheck() {
	c.checkGen.Add(1)
	c.mu.Lock()
	if c.checkCancel != nil {
		c.checkCancel()
		c.checkCancel = nil
	}
	c.mu.Unlock()
	c.Checking.Set(false)
}

// CancelDownload aborts any active update download.
func (c *Controller) CancelDownload() {
	c.dlGen.Add(1)
	c.mu.Lock()
	if c.dlCancel != nil {
		c.dlCancel()
		c.dlCancel = nil
	}
	c.mu.Unlock()
	c.Downloading.Set(false)
}

// DownloadAsync streams the currently selected CandidateAsset in a background goroutine.
func (c *Controller) DownloadAsync() {
	cand := c.SelectedCand.Peek()
	res := c.Result.Peek()
	if strings.TrimSpace(cand.Asset.DownloadURL) == "" {
		c.DownloadError.Set("No compatible release asset selected")
		return
	}

	c.mu.Lock()
	if c.dlCancel != nil {
		c.dlCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	c.dlCancel = cancel
	client := c.Config.Client
	pubHex := c.Config.Ed25519PubKeyHex
	verifier := c.Config.Verifier
	c.mu.Unlock()

	dlGen := c.dlGen.Add(1)
	c.Downloading.Set(true)
	c.DownloadError.Set("")
	c.DownloadProgress.Set(DownloadProgress{Total: cand.Asset.Size})

	go func() {
		dl, err := DownloadUpdate(ctx, res, cand, client, pubHex, func(p DownloadProgress) {
			if c.dlGen.Load() != dlGen {
				return
			}
			c.postUI(func() {
				if c.dlGen.Load() != dlGen {
					return
				}
				c.DownloadProgress.Set(p)
			})
		})
		if err == nil && verifier != nil {
			ok, vErr := verifier.Verify(ctx, dl.LocalPath, cand.Asset.Name, dl.SHA256Hex, res)
			if vErr != nil {
				_ = os.RemoveAll(filepath.Dir(dl.LocalPath))
				err = vErr
			} else {
				dl.SHA256Verified = ok
			}
		}
		if ctx.Err() != nil || c.dlGen.Load() != dlGen {
			return
		}
		c.postUI(func() {
			if c.dlGen.Load() != dlGen {
				return
			}
			c.Downloading.Set(false)
			if err != nil {
				c.DownloadError.Set(err.Error())
				return
			}
			dlCopy := dl
			c.Downloaded.Set(&dlCopy)
			c.DownloadProgress.Set(DownloadProgress{
				Downloaded: dl.Asset.Size,
				Total:      dl.Asset.Size,
				Percent:    100,
			})
		})
	}()
}

// ApplyAsync installs the downloaded update and invokes OnRestartReady on success.
func (c *Controller) ApplyAsync(opts ApplyOptions) {
	dl := c.Downloaded.Peek()
	if dl == nil {
		c.ApplyError.Set("No downloaded package ready to install")
		return
	}
	c.mu.Lock()
	if opts.BinaryName == "" {
		opts.BinaryName = c.Config.resolvedBinaryName()
	}
	if opts.PrivilegedRunner == nil {
		opts.PrivilegedRunner = c.PrivilegedRunner
	}
	applyOverride := c.ApplyOverride
	onRestartReady := c.OnRestartReady
	c.mu.Unlock()

	c.Applying.Set(true)
	c.ApplyError.Set("")

	go func() {
		var (
			res ApplyResult
			err error
		)
		if applyOverride != nil {
			res, err = applyOverride(context.Background(), *dl, opts)
		} else {
			res, err = ApplyUpdate(context.Background(), *dl, opts)
		}
		c.postUI(func() {
			c.Applying.Set(false)
			if err != nil {
				c.ApplyError.Set(err.Error())
				return
			}
			if onRestartReady != nil {
				onRestartReady(res)
			}
		})
	}()
}

// CardOptions customizes RenderCard layout and actions.
type CardOptions struct {
	Title          string
	MaxNotesHeight float32
	OnCheck        func()
	OnDownload     func()
	OnInstall      func()
}

// RenderCard renders a complete reactive Online Update Center card with channel switcher,
// version & environment badges, streaming progress bar, candidate selector, and concise changelog.
func RenderCard(ctrl *Controller, opts CardOptions) {
	if ctrl == nil {
		return
	}
	if curCtx := ui.Current(); curCtx != nil {
		ctrl.mu.Lock()
		ctrl.uiCtx = curCtx
		ctrl.mu.Unlock()
	}

	title := strings.TrimSpace(opts.Title)
	if title == "" {
		title = "Software Updates"
	}
	notesH := opts.MaxNotesHeight
	if notesH <= 0 {
		notesH = 160
	}

	ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(12, 14),
		s.Gap(10),
		rad(6),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		// Header row: title + Stable/Beta channel segmented toggle + Check button
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8), s.Wrap(true)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true))
				renderVersionPill("v"+ctrl.CurrentVersion, s.Palette.Accent)
			})

			ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
				// Channel segmented switcher
				ui.Row().Style(
					s.Height(24),
					s.Padding(2),
					s.Gap(2),
					rad(4),
					s.Background(s.Palette.Background),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
				).Children(func() {
					renderChannelSeg(ctrl, "Stable", ChannelStable)
					renderChannelSeg(ctrl, "Beta", ChannelPrerelease)
				})

				ui.Dynamic(func() {
					checking := ctrl.Checking.Get()
					label := "Check for Updates"
					if checking {
						label = "Checking..."
					}
					btn := ui.Button(label).
						Disabled(checking).
						Style(
							s.Height(24),
							s.Padding(0, 10),
							rad(4),
							s.FontSize(11),
							s.FontWeight(s.Medium),
							s.Background(s.Palette.SurfaceHover),
							s.BorderWidth(1),
							s.BorderColor(s.Palette.BorderStrong),
							s.TextColor(s.Palette.Text),
							s.SingleLine(true),
						)
					if checking {
						btn.Tooltip("Update check in progress").Style(s.Opacity(0.65), s.Cursor(s.CursorNotAllowed))
						ui.Button("Cancel").Style(
							s.Height(24), s.Padding(0, 8), rad(4), s.FontSize(10.5),
							s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
							s.TextColor(s.Palette.TextMuted), s.Cursor(s.CursorPointer),
						).OnClick(func() { ctrl.CancelCheck() })
					} else {
						btn.Style(s.Cursor(s.CursorPointer)).OnClick(func() {
							if opts.OnCheck != nil {
								opts.OnCheck()
							} else {
								ctrl.CheckAsync()
							}
						})
					}
				})
			})
		})

		// Dynamic status + candidates + download progress + concise changelog
		ui.Dynamic(func() {
			res := ctrl.Result.Get()
			checking := ctrl.Checking.Get()
			downloading := ctrl.Downloading.Get()
			dlErr := ctrl.DownloadError.Get()
			dlReady := ctrl.Downloaded.Get()
			applying := ctrl.Applying.Get()
			applyErr := ctrl.ApplyError.Get()

			// Status summary line
			statusColor := s.Palette.TextMuted
			statusText := "Click Check for Updates to query GitHub Releases."
			switch {
			case checking:
				statusColor = s.Palette.Accent
				statusText = "Checking GitHub Releases on " + string(ctrl.Channel.Get()) + " channel..."
			case res.Status == StatusUpdateAvailable:
				statusColor = s.Hex("#22C55E")
				if res.IsChannelRollback {
					statusText = fmt.Sprintf("Stable release v%s available (channel switch from v%s)", res.LatestVersion, res.CurrentVersion)
				} else {
					statusText = fmt.Sprintf("Update available: v%s -> v%s", res.CurrentVersion, res.LatestVersion)
				}
			case res.Status == StatusUpToDate:
				statusColor = s.Hex("#22C55E")
				statusText = fmt.Sprintf("Up to date (v%s) · checked %s", res.CurrentVersion, res.CheckedAt)
			case res.Status == StatusNoReleaseYet:
				statusText = "No published release found on this channel yet."
			case res.Status == StatusError:
				statusColor = s.Hex("#EF4444")
				statusText = "Update check failed: " + res.ErrorMessage
			}

			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8), s.Wrap(true)).Children(func() {
				ui.Text(statusText).Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(statusColor))
				if res.Env.Method != "" && res.Env.Method != InstallUnknown {
					renderVersionPill(strings.ToUpper(string(res.Env.Method)), s.Palette.TextMuted)
				}
			})

			// Candidate asset selector when multiple compatible formats exist
			if res.Status == StatusUpdateAvailable && len(res.Candidates) > 1 {
				sel := ctrl.SelectedCand.Get()
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
					ui.Text("Package:").Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
					for _, cand := range res.Candidates {
						cItem := cand
						active := sel.Asset.Name == cItem.Asset.Name
						bg := s.Palette.Background
						bc := s.Palette.Border
						fg := s.Palette.TextMuted
						if active {
							bg = s.Palette.Accent.Alpha(0.16)
							bc = s.Palette.Accent
							fg = s.Palette.Accent
						}
						label := fmt.Sprintf("%s (%s)", cItem.Format, FormatByteSize(cItem.Asset.Size))
						ui.Button(label).Style(
							s.Height(22),
							s.Padding(0, 8),
							rad(4),
							s.FontSize(10.5),
							s.Background(bg),
							s.BorderWidth(1),
							s.BorderColor(bc),
							s.TextColor(fg),
							s.Cursor(s.CursorPointer),
							s.SingleLine(true),
						).OnClick(func() {
							ctrl.SelectedCand.Set(cItem)
						})
					}
				})
			}

			// Download progress bar
			if downloading {
				prog := ctrl.DownloadProgress.Get()
				pct := float32(prog.Percent)
				if pct < 0 {
					pct = 0
				}
				if pct > 100 {
					pct = 100
				}
				ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
					info := fmt.Sprintf("Downloading %s / %s (%.0f%%) · %s/s",
						FormatByteSize(prog.Downloaded), FormatByteSize(prog.Total), pct, FormatByteSize(prog.BytesPerSec))
					if prog.Verifying {
						info = "Verifying SHA-256 checksum & signature..."
					}
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
						ui.Text(info).Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(s.Palette.Accent))
						ui.Button("Cancel").Style(
							s.Height(24), s.Padding(0, 8), rad(3), s.FontSize(10),
							s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
							s.TextColor(s.Palette.TextMuted), s.Cursor(s.CursorPointer),
						).OnClick(func() { ctrl.CancelDownload() })
					})
					ui.Box().Style(
						s.Width(s.Fill), s.Height(6), rad(3),
						s.Background(s.Palette.Background), s.Overflow(s.Clip),
					).Children(func() {
						ui.Box().Style(
							s.Width(s.Percent(pct)), s.Height(s.Fill), rad(3),
							s.Background(s.Palette.Accent),
						)
					})
				})
			}

			if dlErr != "" {
				ui.Text("Download error: "+dlErr).Style(s.FontSize(11), s.TextColor(s.Hex("#EF4444")))
			}
			if applyErr != "" {
				ui.Text("Install error: "+applyErr).Style(s.FontSize(11), s.TextColor(s.Hex("#EF4444")))
			}

			// Concise scrollable changelog
			if len(res.Changelog.Items) > 0 || res.Changelog.FallbackSummary != "" {
				ui.ScrollView().Style(
					s.Width(s.Fill),
					s.MaxHeight(notesH),
					s.Padding(8, 10),
					rad(4),
					s.Background(s.Palette.Background),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
				).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
						if len(res.Changelog.Items) > 0 {
							for _, item := range res.Changelog.Items {
								ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(6)).Children(func() {
									ui.Text("•").Style(s.FontSize(11), s.TextColor(s.Palette.Accent))
									line := item.Summary
									if item.Title != "" && item.Summary != "" {
										line = item.Title + ": " + item.Summary
									} else if item.Title != "" {
										line = item.Title
									}
									ui.Text(line).Style(s.FontSize(11), s.TextColor(s.Palette.Text), s.Grow(1))
								})
							}
						} else {
							ui.Text(res.Changelog.FallbackSummary).Style(s.FontSize(11), s.TextColor(s.Palette.Text))
						}
					})
				})
			}

			// Action footer when an update is available
			if res.Status == StatusUpdateAvailable {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
					sel := ctrl.SelectedCand.Get()
					meta := sel.Asset.Name
					if sel.Asset.Size > 0 {
						meta += " · " + FormatByteSize(sel.Asset.Size)
					}
					if dlReady != nil && dlReady.SHA256Verified {
						meta += " · SHA-256 Verified"
					}
					ui.Text(meta).Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))

					ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
						if dlReady != nil {
							lbl := "Install & Restart"
							if applying {
								lbl = "Installing..."
							}
							btn := ui.Button(lbl).
								Disabled(applying).
								Style(
									s.Height(26), s.Padding(0, 12), rad(4),
									s.FontSize(11.5), s.FontWeight(s.Semibold),
									s.Background(s.Hex("#16A34A")), s.TextColor(s.Hex("#FFFFFF")),
									s.SingleLine(true),
								)
							if applying {
								btn.Tooltip("Installing downloaded update").Style(s.Opacity(0.65), s.Cursor(s.CursorNotAllowed))
							} else {
								btn.Style(s.Cursor(s.CursorPointer)).OnClick(func() {
									if opts.OnInstall != nil {
										opts.OnInstall()
									} else {
										ctrl.ApplyAsync(ApplyOptions{AllowDowngrade: res.IsChannelRollback})
									}
								})
							}
						} else if !downloading {
							ui.Button("Download Update").Style(
								s.Height(26), s.Padding(0, 12), rad(4),
								s.FontSize(11.5), s.FontWeight(s.Semibold),
								s.Background(s.Palette.Accent), s.TextColor(s.Hex("#FFFFFF")),
								s.Cursor(s.CursorPointer), s.SingleLine(true),
							).OnClick(func() {
								if opts.OnDownload != nil {
									opts.OnDownload()
								} else {
									ctrl.DownloadAsync()
								}
							})
						}
					})
				})
			}
		})
	})
}

// RenderBanner renders a compact dismissible update notification bar when an update is available.
func RenderBanner(ctrl *Controller, onOpenDetails func()) {
	if ctrl == nil {
		return
	}
	ui.Dynamic(func() {
		res := ctrl.Result.Get()
		if res.Status != StatusUpdateAvailable || ctrl.BannerDismissed.Get() {
			return
		}
		ui.Row().Style(
			s.Width(s.Fill),
			s.Padding(6, 12),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Gap(8),
			rad(4),
			s.Background(s.Palette.Accent.Alpha(0.14)),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Accent.Alpha(0.45)),
		).Children(func() {
			ui.Text(fmt.Sprintf("New version v%s is available (current v%s)", res.LatestVersion, res.CurrentVersion)).Style(
				s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text),
			)
			ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
				if onOpenDetails != nil {
					ui.Button("View Update").Style(
						s.Height(22), s.Padding(0, 9), rad(4), s.FontSize(10.5), s.FontWeight(s.Semibold),
						s.Background(s.Palette.Accent), s.TextColor(s.Hex("#FFFFFF")), s.Cursor(s.CursorPointer),
					).OnClick(onOpenDetails)
				}
				ui.Button("Dismiss").Style(
					s.Height(22), s.Padding(0, 8), rad(4), s.FontSize(10.5),
					s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					s.TextColor(s.Palette.TextMuted), s.Cursor(s.CursorPointer),
				).OnClick(func() { ctrl.BannerDismissed.Set(true) })
			})
		})
	})
}

func renderChannelSeg(ctrl *Controller, label string, target Channel) {
	ui.Dynamic(func() {
		active := ctrl.Channel.Get() == target
		bg := s.Transparent
		fg := s.Palette.TextMuted
		if active {
			bg = s.Palette.Accent
			fg = s.Hex("#FFFFFF")
		}
		ui.Button(label).Style(
			s.Height(s.Fill),
			s.Padding(0, 8),
			rad(3),
			s.FontSize(10.5),
			s.FontWeight(s.Medium),
			s.Background(bg),
			s.TextColor(fg),
			s.Cursor(s.CursorPointer),
			s.SingleLine(true),
		).OnClick(func() {
			if ctrl.Channel.Peek() != target {
				ctrl.SetChannel(target, false)
			}
		})
	})
}

func renderVersionPill(text string, col s.Color) {
	ui.Row().Style(
		s.Height(18),
		s.Padding(0, 6),
		rad(3),
		s.Align(s.Center),
		s.Background(col.Alpha(0.15)),
		s.BorderWidth(1),
		s.BorderColor(col.Alpha(0.40)),
	).Children(func() {
		ui.Text(text).Style(
			s.Font("monospace"),
			s.FontSize(9.5),
			s.FontWeight(s.Semibold),
			s.TextColor(col),
			s.SingleLine(true),
		)
	})
}
