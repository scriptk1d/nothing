// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package conflict provides a 100% pure-Go (CGO_ENABLED=0), zero-sibling-dependency
// interactive file transfer destination collision resolver, batch policy memory
// ("Apply to remaining conflicts"), unique filename generator, and reactive GPU modal.
package conflict

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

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

// ErrCancelled indicates the user cancelled the remaining transfer batch from the conflict dialog.
var (
	ErrCancelled  = errors.New("conflict: transfer cancelled by user")
	ErrPromptBusy = errors.New("conflict: another conflict prompt is already active")
)

// Resolver abstracts file-collision resolution (interactive modal, headless policy, or test stub).
type Resolver interface {
	ResolveConflict(ctx context.Context, req Request) (Decision, error)
}

// Action enumerates how a destination filename collision should be resolved.
type Action string

const (
	ActionOverwrite      Action = "overwrite"
	ActionRenameNew      Action = "rename_new"
	ActionRenameExisting Action = "rename_existing"
	ActionSkip           Action = "skip"
	ActionCancel         Action = "cancel"
)

// RenameMode selects whether the user is renaming the incoming file or the existing destination file.
type RenameMode string

const (
	RenameModeNew      RenameMode = "new"
	RenameModeExisting RenameMode = "existing"
)

// FileMeta describes an incoming or existing file involved in a collision.
type FileMeta struct {
	Name    string
	Size    int64
	ModTime time.Time
}

// Request describes a single destination filename collision to present to the user.
type Request struct {
	DestDir       string
	Incoming      FileMeta
	Existing      FileMeta
	ExistingNames []string
	CaseSensitive bool
	ShowApplyAll  bool
	// NameValidator optionally overrides or augments filename validation, returning an error message or "".
	NameValidator func(name string) string
}

// Decision captures the user's choice from RenderModal.
type Decision struct {
	Action   Action
	NewName  string
	ApplyAll bool
}

// BatchSession remembers "Apply to remaining conflicts" across a multi-file transfer.
type BatchSession struct {
	mu               sync.Mutex
	rememberedAction Action
	cancelled        bool
}

// NewBatchSession creates a new per-batch conflict policy memory.
func NewBatchSession() *BatchSession {
	return &BatchSession{}
}

// Remembered returns any saved batch action and whether the batch was cancelled.
func (b *BatchSession) Remembered() (Action, bool) {
	if b == nil {
		return "", false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.rememberedAction, b.cancelled
}

// Record applies a user Decision to the batch memory when ApplyAll is set or ActionCancel is chosen.
func (b *BatchSession) Record(dec Decision) {
	if b == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if dec.Action == ActionCancel {
		b.cancelled = true
		return
	}
	if dec.ApplyAll && (dec.Action == ActionOverwrite || dec.Action == ActionSkip || dec.Action == ActionRenameNew) {
		b.rememberedAction = dec.Action
	}
}

// IsCancelled reports whether the user cancelled the batch transfer.
func (b *BatchSession) IsCancelled() bool {
	if b == nil {
		return false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.cancelled
}

// SuggestUniqueName generates a non-colliding filename such as "report (2).pdf" against existing.
func SuggestUniqueName(name string, existing map[string]bool, caseSensitive bool) string {
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	if stem == "" && strings.HasPrefix(name, ".") {
		stem = name
		ext = ""
	}
	check := func(cand string) bool {
		if existing == nil {
			return false
		}
		if caseSensitive {
			return existing[cand]
		}
		return existing[strings.ToLower(cand)]
	}
	for i := 2; i < 10_000; i++ {
		cand := fmt.Sprintf("%s (%d)%s", stem, i, ext)
		if !check(cand) {
			return cand
		}
	}
	return fmt.Sprintf("%s (%d)%s", stem, time.Now().Unix(), ext)
}

// ModalState holds reactive UI signals for the centered File Conflict Resolution modal.
type ModalState struct {
	Open          *ui.Signal[bool]
	FileName      *ui.Signal[string]
	DestDisplay   *ui.Signal[string]
	IncomingMeta  *ui.Signal[string]
	ExistingMeta  *ui.Signal[string]
	Mode          *ui.Signal[RenameMode]
	RenameInput   *ui.Signal[string]
	ApplyAll      *ui.Signal[bool]
	ShowApplyAll  *ui.Signal[bool]
	ValidationErr *ui.Signal[string]

	mu            sync.Mutex
	existingSet   map[string]bool
	caseSensitive bool
	nameValidator func(string) string
	onDecision    func(Decision)
	replyCh       chan Decision
}

// NewModalState initializes reactive signals for the collision resolution modal.
func NewModalState() *ModalState {
	return &ModalState{
		Open:          ui.NewSignal(false),
		FileName:      ui.NewSignal(""),
		DestDisplay:   ui.NewSignal(""),
		IncomingMeta:  ui.NewSignal(""),
		ExistingMeta:  ui.NewSignal(""),
		Mode:          ui.NewSignal(RenameModeNew),
		RenameInput:   ui.NewSignal(""),
		ApplyAll:      ui.NewSignal(false),
		ShowApplyAll:  ui.NewSignal(false),
		ValidationErr: ui.NewSignal(""),
	}
}

func (st *ModalState) populate(req Request) {
	existingSet := make(map[string]bool, len(req.ExistingNames)+1)
	add := func(n string) {
		if n == "" {
			return
		}
		if req.CaseSensitive {
			existingSet[n] = true
		} else {
			existingSet[strings.ToLower(n)] = true
		}
	}
	add(req.Incoming.Name)
	add(req.Existing.Name)
	for _, n := range req.ExistingNames {
		add(n)
	}

	suggested := SuggestUniqueName(req.Incoming.Name, existingSet, req.CaseSensitive)

	st.mu.Lock()
	st.existingSet = existingSet
	st.caseSensitive = req.CaseSensitive
	st.nameValidator = req.NameValidator
	st.mu.Unlock()

	st.FileName.Set(req.Incoming.Name)
	st.DestDisplay.Set(req.DestDir)
	st.IncomingMeta.Set(formatFileMeta(req.Incoming))
	st.ExistingMeta.Set(formatFileMeta(req.Existing))
	st.Mode.Set(RenameModeNew)
	st.RenameInput.Set(suggested)
	st.ApplyAll.Set(false)
	st.ShowApplyAll.Set(req.ShowApplyAll)
	st.ValidationErr.Set("")
	st.Open.Set(true)
}

// OpenPrompt opens the modal non-blockingly and invokes onDecision when the user chooses an action.
func (st *ModalState) OpenPrompt(req Request, onDecision func(Decision)) {
	st.mu.Lock()
	st.onDecision = onDecision
	st.replyCh = nil
	st.mu.Unlock()
	st.populate(req)
}

// Prompt opens the modal and blocks a worker goroutine until the user decides or ctx is cancelled.
// Pass postUI (such as uiCtx.Post) when invoking from a non-UI goroutine.
func (st *ModalState) cancelIfPending() {
	st.mu.Lock()
	ch := st.replyCh
	cb := st.onDecision
	st.replyCh = nil
	st.onDecision = nil
	st.mu.Unlock()
	dec := Decision{Action: ActionCancel}
	if ch != nil {
		select {
		case ch <- dec:
		default:
		}
	}
	if cb != nil {
		cb(dec)
	}
}

func (st *ModalState) Prompt(ctx context.Context, req Request, postUI func(func())) (Decision, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	ch := make(chan Decision, 1)
	st.mu.Lock()
	if st.replyCh != nil || st.onDecision != nil {
		st.mu.Unlock()
		return Decision{Action: ActionCancel}, ErrPromptBusy
	}
	st.onDecision = nil
	st.replyCh = ch
	st.mu.Unlock()

	if postUI != nil {
		postUI(func() { st.populate(req) })
	} else {
		st.populate(req)
	}

	select {
	case dec := <-ch:
		if dec.Action == ActionCancel {
			return dec, ErrCancelled
		}
		return dec, nil
	case <-ctx.Done():
		st.mu.Lock()
		if st.replyCh == ch {
			st.replyCh = nil
		}
		st.mu.Unlock()
		if postUI != nil {
			postUI(func() { st.Open.Set(false) })
		} else {
			st.Open.Set(false)
		}
		return Decision{Action: ActionCancel}, ctx.Err()
	}
}

// Resolve completes the active modal with action, validating RenameInput when renaming.
func (st *ModalState) Resolve(action Action) bool {
	var newName string
	if action == ActionRenameNew || action == ActionRenameExisting {
		cand := strings.TrimSpace(st.RenameInput.Peek())
		if errMsg := ValidateFileName(cand); errMsg != "" {
			st.ValidationErr.Set(errMsg)
			return false
		}
		st.mu.Lock()
		validator := st.nameValidator
		key := cand
		if !st.caseSensitive {
			key = strings.ToLower(cand)
		}
		exists := st.existingSet[key]
		st.mu.Unlock()
		if validator != nil {
			if errMsg := strings.TrimSpace(validator(cand)); errMsg != "" {
				st.ValidationErr.Set(errMsg)
				return false
			}
		}
		if exists {
			st.ValidationErr.Set("A file with that name already exists")
			return false
		}
		newName = cand
	}

	dec := Decision{
		Action:   action,
		NewName:  newName,
		ApplyAll: st.ApplyAll.Peek(),
	}
	st.ValidationErr.Set("")
	st.Open.Set(false)

	st.mu.Lock()
	ch := st.replyCh
	cb := st.onDecision
	st.replyCh = nil
	st.onDecision = nil
	st.mu.Unlock()

	if ch != nil {
		select {
		case ch <- dec:
		default:
		}
	}
	if cb != nil {
		cb(dec)
	}
	return true
}

// RenderModal mounts the centered File Conflict Resolution modal using ui.DialogBase (with Esc cancel).
var winReservedNames = map[string]bool{
	"CON": true, "PRN": true, "AUX": true, "NUL": true,
	"COM1": true, "COM2": true, "COM3": true, "COM4": true, "COM5": true,
	"COM6": true, "COM7": true, "COM8": true, "COM9": true,
	"LPT1": true, "LPT2": true, "LPT3": true, "LPT4": true, "LPT5": true,
	"LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true,
}

// ValidateFileName checks cross-platform safety for a target filename (rejecting traversal,
// NUL bytes, path separators, Windows reserved characters/device names, and trailing dots).
func ValidateFileName(name string) string {
	if name == "" || name == "." || name == ".." {
		return "Enter a valid filename"
	}
	if strings.ContainsAny(name, `/\:*?"<>|`+string(rune(0))) {
		return "Filename contains invalid characters"
	}
	if strings.HasSuffix(name, ".") || strings.HasSuffix(name, " ") {
		return "Filename cannot end with a dot or space"
	}
	base := name
	if dot := strings.IndexByte(base, '.'); dot >= 0 {
		base = base[:dot]
	}
	if winReservedNames[strings.ToUpper(base)] {
		return "Filename uses a reserved system name"
	}
	return ""
}

func RenderModal(st *ModalState) {
	if st == nil {
		return
	}
	ui.Effect(func() {
		if !st.Open.Get() {
			st.cancelIfPending()
		}
	})
	ui.DialogBase(st.Open, func(backdrop, panel ui.Element) {
		backdrop.Style(
			s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
			s.ZIndex(8500), s.Align(s.Center), s.Justify(s.Center),
			s.Background(s.RGBA(0, 0, 0, 0.60)),
		)
		panel.Role(ui.RoleDialog).Style(
			s.Width(480),
			s.MaxWidth(s.Percent(94)),
			s.Padding(16, 18),
			s.Gap(12),
			rad(8),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.BorderStrong),
		).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Text("File Conflict").Style(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
				ui.Button("Esc").Style(
					s.Height(20), s.Padding(0, 6), rad(3), s.FontSize(10),
					s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					s.TextColor(s.Palette.TextMuted), s.Cursor(s.CursorPointer),
				).OnClick(func() {
					st.Resolve(ActionCancel)
				})
			})

			ui.Dynamic(func() {
				ui.Text(fmt.Sprintf("%q already exists in %s", st.FileName.Get(), st.DestDisplay.Get())).Style(
					s.FontSize(11.5), s.TextColor(s.Palette.TextMuted),
				)
			})

			// Incoming vs Existing side-by-side comparison cards
			ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				renderMetaBox("Incoming File", st.IncomingMeta, s.Palette.Accent)
				renderMetaBox("Existing Target", st.ExistingMeta, s.Hex("#F59E0B"))
			})

			// Rename mode switcher + validated input
			ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
					renderModeBtn(st, "Rename Incoming", RenameModeNew)
					renderModeBtn(st, "Rename Existing", RenameModeExisting)
				})
				ui.TextInput(st.RenameInput).Placeholder("New filename").Style(
					s.Width(s.Fill), s.Height(28), s.Padding(0, 8), rad(4),
					s.FontSize(11.5), s.Background(s.Palette.Background),
					s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong), s.TextColor(s.Palette.Text),
				)
				ui.Dynamic(func() {
					if errTxt := st.ValidationErr.Get(); errTxt != "" {
						ui.Text(errTxt).Style(s.FontSize(10.5), s.TextColor(s.Hex("#EF4444")))
					}
				})
			})

			// Optional Apply-to-all toggle
			ui.Show(st.ShowApplyAll.Get, func() {
				ui.Checkbox(st.ApplyAll, "Apply choice to remaining conflicts").Style(
					s.FontSize(11), s.TextColor(s.Palette.Text),
				)
			})

			// Action buttons
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(6), s.Wrap(true)).Children(func() {
				ui.Button("Cancel").Style(
					s.Height(28), s.Padding(0, 10), rad(4), s.FontSize(11.5),
					s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					s.TextColor(s.Palette.TextMuted), s.Cursor(s.CursorPointer),
				).OnClick(func() { st.Resolve(ActionCancel) })

				ui.Button("Skip").Style(
					s.Height(28), s.Padding(0, 10), rad(4), s.FontSize(11.5),
					s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
					s.TextColor(s.Palette.Text), s.Cursor(s.CursorPointer),
				).OnClick(func() { st.Resolve(ActionSkip) })

				ui.Button("Rename").Style(
					s.Height(28), s.Padding(0, 12), rad(4), s.FontSize(11.5), s.FontWeight(s.Semibold),
					s.Background(s.Palette.Accent), s.TextColor(s.Hex("#FFFFFF")), s.Cursor(s.CursorPointer),
				).OnClick(func() {
					if st.Mode.Peek() == RenameModeExisting {
						st.Resolve(ActionRenameExisting)
					} else {
						st.Resolve(ActionRenameNew)
					}
				})

				ui.Button("Overwrite").Style(
					s.Height(28), s.Padding(0, 12), rad(4), s.FontSize(11.5), s.FontWeight(s.Semibold),
					s.Background(s.Hex("#DC2626")), s.TextColor(s.Hex("#FFFFFF")), s.Cursor(s.CursorPointer),
				).OnClick(func() { st.Resolve(ActionOverwrite) })
			})
		})
	})
}

func renderMetaBox(label string, sig *ui.Signal[string], accent s.Color) {
	ui.Column().Style(
		s.Width(0), s.Grow(1), s.Padding(8, 10), s.Gap(3), rad(4),
		s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(accent.Alpha(0.35)),
	).Children(func() {
		ui.Text(label).Style(s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(accent))
		ui.Dynamic(func() {
			ui.Text(sig.Get()).Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(s.Palette.Text))
		})
	})
}

func renderModeBtn(st *ModalState, label string, mode RenameMode) {
	ui.Dynamic(func() {
		active := st.Mode.Get() == mode
		bg := s.Palette.Background
		fg := s.Palette.TextMuted
		bc := s.Palette.Border
		if active {
			bg = s.Palette.Accent.Alpha(0.16)
			fg = s.Palette.Accent
			bc = s.Palette.Accent
		}
		ui.Button(label).Style(
			s.Height(22), s.Padding(0, 8), rad(4), s.FontSize(10.5), s.FontWeight(s.Medium),
			s.Background(bg), s.BorderWidth(1), s.BorderColor(bc), s.TextColor(fg), s.Cursor(s.CursorPointer),
		).OnClick(func() { st.Mode.Set(mode) })
	})
}

func formatFileMeta(m FileMeta) string {
	sizeStr := formatBytes(m.Size)
	if m.ModTime.IsZero() {
		return sizeStr
	}
	return sizeStr + " · " + m.ModTime.Format("2006-01-02 15:04")
}

func formatBytes(n int64) string {
	switch {
	case n >= 1<<20:
		return strconv.FormatFloat(float64(n)/float64(1<<20), 'f', 1, 64) + " MB"
	case n >= 1<<10:
		return strconv.FormatFloat(float64(n)/float64(1<<10), 'f', 1, 64) + " KB"
	default:
		return strconv.FormatInt(n, 10) + " B"
	}
}
