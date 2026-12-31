// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package transfer provides a zero-coupled background task and file transfer queue
// manager with live throughput, ETA estimation, filter tabs, and pause/resume/cancel/retry
// controls for MyGo desktop applications.
package transfer

import (
	"fmt"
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

// Direction classifies a transfer or background job direction.
type Direction string

const (
	DirDownload Direction = "download"
	DirUpload   Direction = "upload"
	DirSync     Direction = "sync"
	DirTask     Direction = "task"
)

// Status represents the lifecycle state of a queued job.
type Status string

const (
	StatusQueued    Status = "queued"
	StatusRunning   Status = "running"
	StatusPaused    Status = "paused"
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
	StatusCanceled  Status = "canceled"
)

// Job describes one tracked file transfer or asynchronous background operation.
type Job struct {
	ID         string
	Title      string
	Subtitle   string
	Direction  Direction
	BytesDone  int64
	BytesTotal int64
	SpeedBPS   int64
	Status     Status
	ErrorMsg   string
}

// Percent returns completion percentage in [0, 100].
func (j Job) Percent() float32 {
	if j.Status == StatusCompleted {
		return 100
	}
	if j.BytesTotal <= 0 {
		return 0
	}
	p := float32(float64(j.BytesDone) / float64(j.BytesTotal) * 100.0)
	if p < 0 {
		return 0
	}
	if p > 100 {
		return 100
	}
	return p
}

// ETASeconds estimates remaining seconds at current SpeedBPS, or -1 if unavailable.
func (j Job) ETASeconds() int64 {
	if j.Status != StatusRunning || j.SpeedBPS <= 0 || j.BytesTotal <= j.BytesDone {
		return -1
	}
	return (j.BytesTotal - j.BytesDone) / j.SpeedBPS
}

// FormatBytes formats bytes into human-readable units (`B`, `KB`, `MB`, `GB`).
func FormatBytes(b int64) string {
	if b < 1024 {
		return fmt.Sprintf("%d B", b)
	}
	const u = 1024.0
	if b < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(b)/u)
	}
	if b < 1024*1024*1024 {
		return fmt.Sprintf("%.1f MB", float64(b)/(u*u))
	}
	return fmt.Sprintf("%.2f GB", float64(b)/(u*u*u))
}

// FormatRate formats bytes-per-second throughput (`12.4 MB/s`).
func FormatRate(bps int64) string {
	if bps <= 0 {
		return "0 B/s"
	}
	return FormatBytes(bps) + "/s"
}

// FormatETA formats remaining seconds into `12s`, `3m 04s`, or `1h 15m`.
func FormatETA(sec int64) string {
	if sec < 0 {
		return "--"
	}
	if sec < 60 {
		return fmt.Sprintf("%ds", sec)
	}
	if sec < 3600 {
		return fmt.Sprintf("%dm %02ds", sec/60, sec%60)
	}
	return fmt.Sprintf("%dh %02dm", sec/3600, (sec%3600)/60)
}

// Summary aggregates queue-wide metrics across all jobs.
type Summary struct {
	Total      int
	Active     int
	Queued     int
	Paused     int
	Completed  int
	Failed     int
	Canceled   int
	TotalSpeed int64
	OverallPct float32
}

// JobController abstracts authoritative transfer engine actions so UI controls can delegate
// Pause/Resume/Cancel/Retry/ClearCompleted to a real backend instead of only mutating local state.
type JobController interface {
	Pause(id string) error
	Resume(id string) error
	Cancel(id string) error
	Retry(id string) error
	ClearCompleted() error
}

// Queue manages a thread-safe reactive list of transfer/task jobs and UI filter state.
type Queue struct {
	Jobs   *ui.Signal[[]Job]
	Filter *ui.Signal[string] // "all", "active", "completed", "failed"
	mu     sync.Mutex
	seq    atomic.Int64
}

// NewQueue creates an empty reactive transfer Queue.
func NewQueue(initial ...Job) *Queue {
	cp := make([]Job, len(initial))
	copy(cp, initial)
	q := &Queue{
		Jobs:   ui.NewSignalFunc(cp, nil),
		Filter: ui.NewSignal("all"),
	}
	q.seq.Store(int64(len(cp) + 1))
	return q
}

func (q *Queue) ensureInitLocked() {
	if q.Jobs == nil {
		q.Jobs = ui.NewSignalFunc([]Job{}, nil)
	}
	if q.Filter == nil {
		q.Filter = ui.NewSignal("all")
	}
}

// Enqueue appends a job to the queue (assigning an ID if empty) and returns its ID.
func (q *Queue) Enqueue(job Job) string {
	if q == nil {
		return ""
	}
	if job.ID == "" {
		job.ID = fmt.Sprintf("job-%d", q.seq.Add(1))
	}
	if job.Status == "" {
		job.Status = StatusQueued
	}
	if job.Direction == "" {
		job.Direction = DirDownload
	}
	q.mu.Lock()
	q.ensureInitLocked()
	cur := q.Jobs.Peek()
	next := append(append([]Job{}, cur...), job)
	q.Jobs.Set(next)
	q.mu.Unlock()
	return job.ID
}

func (q *Queue) mutate(id string, fn func(j *Job)) bool {
	if q == nil || id == "" {
		return false
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	q.ensureInitLocked()
	cur := q.Jobs.Peek()
	next := make([]Job, len(cur))
	copy(next, cur)
	for i := range next {
		if next[i].ID == id {
			fn(&next[i])
			q.Jobs.Set(next)
			return true
		}
	}
	return false
}

// UpdateProgress updates progress bytes and throughput for job id.
func (q *Queue) UpdateProgress(id string, bytesDone, speedBPS int64) bool {
	return q.mutate(id, func(j *Job) {
		j.BytesDone = bytesDone
		j.SpeedBPS = speedBPS
		if j.BytesTotal > 0 && bytesDone >= j.BytesTotal {
			j.BytesDone = j.BytesTotal
			j.SpeedBPS = 0
			j.Status = StatusCompleted
		} else if j.Status == StatusQueued {
			j.Status = StatusRunning
		}
	})
}

// Pause pauses a running or queued job.
func (q *Queue) Pause(id string) bool {
	return q.mutate(id, func(j *Job) {
		if j.Status == StatusRunning || j.Status == StatusQueued {
			j.Status = StatusPaused
			j.SpeedBPS = 0
		}
	})
}

// Resume resumes a paused job.
func (q *Queue) Resume(id string) bool {
	return q.mutate(id, func(j *Job) {
		if j.Status == StatusPaused || j.Status == StatusQueued {
			j.Status = StatusRunning
		}
	})
}

// Cancel cancels an active or paused job.
func (q *Queue) Cancel(id string) bool {
	return q.mutate(id, func(j *Job) {
		if j.Status != StatusCompleted {
			j.Status = StatusCanceled
			j.SpeedBPS = 0
		}
	})
}

// Retry restarts a failed or canceled job from queued/running state.
func (q *Queue) Retry(id string) bool {
	return q.mutate(id, func(j *Job) {
		if j.Status == StatusFailed || j.Status == StatusCanceled {
			j.Status = StatusRunning
			j.ErrorMsg = ""
		}
	})
}

// ClearCompleted removes all completed and canceled jobs from the queue.
func (q *Queue) ClearCompleted() int {
	if q == nil {
		return 0
	}
	cur := q.Jobs.Peek()
	kept := make([]Job, 0, len(cur))
	removed := 0
	for _, j := range cur {
		if j.Status == StatusCompleted || j.Status == StatusCanceled {
			removed++
			continue
		}
		kept = append(kept, j)
	}
	if removed > 0 {
		q.Jobs.Set(kept)
	}
	return removed
}

// ComputeSummary computes aggregate progress and live bandwidth across jobs.
func ComputeSummary(jobs []Job) Summary {
	var s Summary
	s.Total = len(jobs)
	var doneSum, totalSum int64
	for _, j := range jobs {
		switch j.Status {
		case StatusRunning:
			s.Active++
		case StatusQueued:
			s.Active++
			s.Queued++
		case StatusPaused:
			s.Active++
			s.Paused++
		case StatusCompleted:
			s.Completed++
		case StatusFailed:
			s.Failed++
		case StatusCanceled:
			s.Canceled++
		}
		if j.Status == StatusRunning {
			s.TotalSpeed += j.SpeedBPS
		}
		if j.BytesTotal > 0 {
			doneSum += min64(j.BytesDone, j.BytesTotal)
			totalSum += j.BytesTotal
		}
	}
	if totalSum > 0 {
		s.OverallPct = float32(float64(doneSum) / float64(totalSum) * 100.0)
	}
	return s
}

func min64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

// Options customizes callbacks for Render.
type Options struct {
	Title      string
	Controller JobController
	OnPause    func(id string)
	OnResume   func(id string)
	OnCancel   func(id string)
	OnRetry    func(id string)
}

// Render mounts the interactive Transfer & Background Task Queue panel.
func Render(q *Queue, opts Options) ui.Element {
	if q == nil {
		q = SampleQueue()
	}
	title := opts.Title
	if title == "" {
		title = "Transfer & Task Queue"
	}

	return ui.Column().Label("transfer-queue").Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.MinHeight(0),
		rad(8),
		s.Overflow(s.Clip),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		// Header with aggregate telemetry & filter pills
		ui.Dynamic(func() {
			jobs := q.Jobs.Get()
			filter := q.Filter.Get()
			sum := ComputeSummary(jobs)

			ui.Column().Style(
				s.Width(s.Fill), s.Padding(10, 12), s.Gap(8),
				s.Background(s.Palette.Background),
				s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
			).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
						ui.Text(title).Style(s.FontSize(12.5), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
						ui.Text(fmt.Sprintf("%.0f%% · %s", sum.OverallPct, FormatRate(sum.TotalSpeed))).Style(
							s.Font("monospace"), s.FontSize(10.5), s.FontWeight(s.Semibold),
							s.TextColor(s.Palette.Accent),
							s.Padding(2, 7), rad(4),
							s.Background(s.Palette.Accent.Alpha(0.14)),
						)
					})
					xferBtn("Clear Done", "xfer-clear-done", false, func() {
						if opts.Controller != nil {
							if err := opts.Controller.ClearCompleted(); err != nil {
								return
							}
						}
						q.ClearCompleted()
					})
				})

				ui.Row().Style(s.Width(s.Fill), s.Gap(5), s.Wrap(true)).Children(func() {
					tab := func(key, label string, count int) {
						xferBtn(fmt.Sprintf("%s (%d)", label, count), "xfer-tab:"+key, filter == key, func() {
							q.Filter.Set(key)
						})
					}
					tab("all", "All", sum.Total)
					tab("active", "Active", sum.Active)
					tab("completed", "Completed", sum.Completed)
					tab("failed", "Failed", sum.Failed)
				})
			})
		})

		// Scrollable job rows
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(0), s.Grow(1)).Children(func() {
			ui.Dynamic(func() {
				jobs := q.Jobs.Get()
				filter := q.Filter.Get()

				var visible []Job
				for _, j := range jobs {
					switch filter {
					case "active":
						if j.Status != StatusRunning && j.Status != StatusQueued && j.Status != StatusPaused {
							continue
						}
					case "completed":
						if j.Status != StatusCompleted {
							continue
						}
					case "failed":
						if j.Status != StatusFailed {
							continue
						}
					}
					visible = append(visible, j)
				}

				ui.Column().Style(s.Width(s.Fill), s.Padding(8, 10), s.Gap(7)).Children(func() {
					if len(visible) == 0 {
						ui.Text("No matching transfers in queue.").Style(
							s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Padding(8),
						)
						return
					}
					for _, jobItem := range visible {
						j := jobItem
						renderJobRow(q, j, opts)
					}
				})
			})
		})
	})
}

func renderJobRow(q *Queue, j Job, opts Options) {
	accent := statusAccent(j.Status)
	pct := j.Percent()
	dirTag := strings.ToUpper(string(j.Direction))

	ui.Column().Style(
		s.Width(s.Fill), s.Padding(8, 10), s.Gap(5), rad(6),
		s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(6), s.MinWidth(0), s.Grow(1)).Children(func() {
				ui.Text(dirTag).Style(
					s.Font("monospace"), s.FontSize(9), s.FontWeight(s.Bold),
					s.TextColor(accent), s.Padding(1, 5), rad(3),
					s.Background(accent.Alpha(0.14)), s.Shrink(0),
				)
				ui.Text(j.Title).Style(
					s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text),
					s.SingleLine(true), s.Overflow(s.Clip),
				)
			})

			ui.Row().Style(s.Align(s.Center), s.Gap(4), s.Shrink(0)).Children(func() {
				switch j.Status {
				case StatusRunning:
					xferBtn("Pause", "xfer-pause:"+j.ID, false, func() {
						if opts.Controller != nil {
							if err := opts.Controller.Pause(j.ID); err != nil {
								q.mutate(j.ID, func(jb *Job) { jb.ErrorMsg = err.Error() })
								return
							}
						}
						q.Pause(j.ID)
						if opts.OnPause != nil {
							opts.OnPause(j.ID)
						}
					})
					xferBtn("Cancel", "xfer-cancel:"+j.ID, false, func() {
						if opts.Controller != nil {
							if err := opts.Controller.Cancel(j.ID); err != nil {
								q.mutate(j.ID, func(jb *Job) { jb.ErrorMsg = err.Error() })
								return
							}
						}
						q.Cancel(j.ID)
						if opts.OnCancel != nil {
							opts.OnCancel(j.ID)
						}
					})
				case StatusPaused, StatusQueued:
					xferBtn("Resume", "xfer-resume:"+j.ID, true, func() {
						if opts.Controller != nil {
							if err := opts.Controller.Resume(j.ID); err != nil {
								q.mutate(j.ID, func(jb *Job) { jb.ErrorMsg = err.Error() })
								return
							}
						}
						q.Resume(j.ID)
						if opts.OnResume != nil {
							opts.OnResume(j.ID)
						}
					})
					xferBtn("Cancel", "xfer-cancel:"+j.ID, false, func() {
						if opts.Controller != nil {
							if err := opts.Controller.Cancel(j.ID); err != nil {
								q.mutate(j.ID, func(jb *Job) { jb.ErrorMsg = err.Error() })
								return
							}
						}
						q.Cancel(j.ID)
						if opts.OnCancel != nil {
							opts.OnCancel(j.ID)
						}
					})
				case StatusFailed, StatusCanceled:
					xferBtn("Retry", "xfer-retry:"+j.ID, true, func() {
						if opts.Controller != nil {
							if err := opts.Controller.Retry(j.ID); err != nil {
								q.mutate(j.ID, func(jb *Job) { jb.ErrorMsg = err.Error() })
								return
							}
						}
						q.Retry(j.ID)
						if opts.OnRetry != nil {
							opts.OnRetry(j.ID)
						}
					})
				}
			})
		})

		// Progress track
		ui.Box().Style(
			s.Width(s.Fill), s.Height(5), rad(3),
			s.Background(s.Palette.Surface), s.Overflow(s.Clip),
		).Children(func() {
			ui.Box().Style(
				s.Width(s.Percent(pct)), s.Height(s.Fill), rad(3),
				s.Background(accent),
			)
		})

		// Telemetry subtitle line
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			leftInfo := fmt.Sprintf("%s / %s (%.0f%%)", FormatBytes(j.BytesDone), FormatBytes(j.BytesTotal), pct)
			if j.ErrorMsg != "" {
				leftInfo = j.ErrorMsg
			} else if j.Subtitle != "" {
				leftInfo = j.Subtitle + " · " + leftInfo
			}
			col := s.Palette.TextMuted
			if j.Status == StatusFailed {
				col = s.Hex("#f43f5e")
			}
			ui.Text(leftInfo).Style(s.Font("monospace"), s.FontSize(9.8), s.TextColor(col), s.SingleLine(true), s.Overflow(s.Clip))

			rightInfo := strings.ToUpper(string(j.Status))
			if j.Status == StatusRunning {
				rightInfo = fmt.Sprintf("%s · ETA %s", FormatRate(j.SpeedBPS), FormatETA(j.ETASeconds()))
			}
			ui.Text(rightInfo).Style(s.Font("monospace"), s.FontSize(9.8), s.FontWeight(s.Semibold), s.TextColor(accent), s.SingleLine(true), s.Shrink(0))
		})
	})
}

func statusAccent(st Status) s.Color {
	switch st {
	case StatusCompleted:
		return s.Hex("#34d399")
	case StatusFailed:
		return s.Hex("#f43f5e")
	case StatusPaused:
		return s.Hex("#fbbf24")
	case StatusCanceled:
		return s.Hex("#94a3b8")
	case StatusQueued:
		return s.Hex("#38bdf8")
	default:
		return s.Hex("#3b82f6")
	}
}

func xferBtn(text, label string, active bool, onClick func()) {
	bg := s.Palette.Surface
	bd := s.Palette.Border
	fg := s.Palette.TextMuted
	if active {
		bg = s.Palette.Accent.Alpha(0.16)
		bd = s.Palette.Accent
		fg = s.Palette.Accent
	}
	ui.ButtonBase().
		Label(label).
		OnClick(onClick).
		Style(
			s.Height(24), s.Padding(0, 8), rad(4),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(bg), s.BorderWidth(1), s.BorderColor(bd),
			s.Hover(s.BorderColor(s.Palette.Accent), s.TextColor(s.Palette.Text)),
			s.Cursor(s.CursorPointer),
		).
		Children(func() {
			ui.Text(text).Style(s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(fg), s.SingleLine(true))
		})
}

// SampleQueue builds a realistic multi-state transfer queue for demos and tests.
func SampleQueue() *Queue {
	return NewQueue(
		Job{
			ID: "xfer-1", Title: "nothing-darwin-arm64.tar.gz", Subtitle: "ap-southeast-1",
			Direction: DirUpload, BytesDone: 13417500, BytesTotal: 17890000, SpeedBPS: 4472500,
			Status: StatusRunning,
		},
		Job{
			ID: "xfer-2", Title: "telemetry-snapshot-2026-12.parquet", Subtitle: "analytics-lake",
			Direction: DirDownload, BytesDone: 48200000, BytesTotal: 64000000, SpeedBPS: 7900000,
			Status: StatusRunning,
		},
		Job{
			ID: "xfer-3", Title: "catppuccin-theme-pack.json", Subtitle: "cdn-edge",
			Direction: DirDownload, BytesDone: 412800, BytesTotal: 412800, SpeedBPS: 0,
			Status: StatusCompleted,
		},
		Job{
			ID: "xfer-4", Title: "replica-wal-segment-0094.zst", Subtitle: "us-west-2",
			Direction: DirSync, BytesDone: 8192000, BytesTotal: 32768000, SpeedBPS: 0,
			Status: StatusFailed, ErrorMsg: "upstream TLS handshake timeout after 10s",
		},
	)
}
