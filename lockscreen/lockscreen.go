// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package lockscreen provides a 100% pure-Go (CGO_ENABLED=0), zero-sibling-dependency
// full-window privacy lock screen with stdlib PBKDF2-HMAC-SHA256 credential hashing,
// exponential brute-force cooldown, idle-timeout tracking, and a reactive GPU overlay.
package lockscreen

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"errors"
	"fmt"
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

// Stage identifies whether the lock overlay is prompting to unlock or configure a first-time password.
type Stage string

const (
	StageLocked Stage = "locked"
	StageSetup  Stage = "setup"
)

// State holds reactive lock-screen signals, salted PBKDF2-HMAC-SHA256 digest, and brute-force cooldown state.
// CredentialVerifier abstracts lockscreen credential storage and verification
// (enabling OS keyrings, biometrics, PAM, or custom KDF backends).
type CredentialVerifier interface {
	Configured() bool
	Set(secret string) error
	Verify(secret string) (bool, error)
	Clear()
}

// PBKDF2Verifier is the default pure-Go RFC 2898 PBKDF2-HMAC-SHA256 credential verifier.
type PBKDF2Verifier struct {
	Iterations int
	mu         sync.Mutex
	salt       []byte
	hash       []byte
}

func (v *PBKDF2Verifier) iterCount() int {
	if v.Iterations > 0 {
		return v.Iterations
	}
	return 60_000
}

func (v *PBKDF2Verifier) Configured() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return len(v.hash) == 32 && len(v.salt) > 0
}

func (v *PBKDF2Verifier) Set(secret string) error {
	if len(secret) < 1 {
		return errors.New("lockscreen: password cannot be empty")
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	digest := pbkdf2SHA256([]byte(secret), salt, v.iterCount(), 32)
	v.mu.Lock()
	v.salt = salt
	v.hash = digest
	v.mu.Unlock()
	return nil
}

func (v *PBKDF2Verifier) Verify(secret string) (bool, error) {
	v.mu.Lock()
	salt := append([]byte(nil), v.salt...)
	hash := append([]byte(nil), v.hash...)
	iter := v.iterCount()
	v.mu.Unlock()
	if len(hash) != 32 || len(salt) == 0 {
		return false, nil
	}
	candidate := pbkdf2SHA256([]byte(secret), salt, iter, 32)
	return subtle.ConstantTimeCompare(candidate, hash) == 1, nil
}

func (v *PBKDF2Verifier) Clear() {
	v.mu.Lock()
	for i := range v.salt {
		v.salt[i] = 0
	}
	for i := range v.hash {
		v.hash[i] = 0
	}
	v.salt = nil
	v.hash = nil
	v.mu.Unlock()
}

type State struct {
	Locked            *ui.Signal[bool]
	Stage             *ui.Signal[Stage]
	PasswordInput     *ui.Signal[string]
	ConfirmInput      *ui.Signal[string]
	RevealPassword    *ui.Signal[bool]
	ErrorText         *ui.Signal[string]
	FailedAttempts    *ui.Signal[int]
	CooldownUntilUnix *ui.Signal[int64]
	ClockText         *ui.Signal[string]

	// Optional callbacks for host applications.
	Verifier   CredentialVerifier
	OnLocked   func()
	OnUnlocked func()

	mu           sync.Mutex
	unlockMu     sync.Mutex
	salt         []byte
	hash         []byte
	lastActivity time.Time
	nowFn        func() time.Time
}

// NewState initializes a lockscreen State ready to bind to an application window.
func NewState() *State {
	now := time.Now()
	return &State{
		Locked:            ui.NewSignal(false),
		Stage:             ui.NewSignal(StageLocked),
		PasswordInput:     ui.NewSignal(""),
		ConfirmInput:      ui.NewSignal(""),
		RevealPassword:    ui.NewSignal(false),
		ErrorText:         ui.NewSignal(""),
		FailedAttempts:    ui.NewSignal(0),
		CooldownUntilUnix: ui.NewSignal[int64](0),
		ClockText:         ui.NewSignal(now.Format("15:04:05")),
		lastActivity:      now,
		nowFn:             time.Now,
	}
}

func (st *State) now() time.Time {
	if st != nil && st.nowFn != nil {
		return st.nowFn()
	}
	return time.Now()
}

func (st *State) verifier() CredentialVerifier {
	if st.Verifier != nil {
		return st.Verifier
	}
	return nil
}

// Clear zeroes any stored credential material in memory.
func (st *State) Clear() {
	if st == nil {
		return
	}
	if v := st.verifier(); v != nil {
		v.Clear()
	}
	st.mu.Lock()
	for i := range st.salt {
		st.salt[i] = 0
	}
	for i := range st.hash {
		st.hash[i] = 0
	}
	st.salt = nil
	st.hash = nil
	st.mu.Unlock()
}

// HasPassword reports whether a lock password has been configured.
func (st *State) HasPassword() bool {
	if st == nil {
		return false
	}
	if v := st.verifier(); v != nil {
		return v.Configured()
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	return len(st.hash) == 32 && len(st.salt) > 0
}

// SetPassword stores a salted PBKDF2-HMAC-SHA256 digest of pw without altering whitespace.
func (st *State) SetPassword(pw string) error {
	if st == nil {
		return errors.New("lockscreen: nil state")
	}
	if len(pw) < 1 {
		return errors.New("lockscreen: password cannot be empty")
	}
	if v := st.verifier(); v != nil {
		return v.Set(pw)
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	digest := pbkdf2SHA256([]byte(pw), salt, 60_000, 32)
	st.mu.Lock()
	st.salt = salt
	st.hash = digest
	st.mu.Unlock()
	return nil
}

// VerifyPassword checks pw against the configured verifier or stored PBKDF2-HMAC-SHA256 digest.
func (st *State) VerifyPassword(pw string) bool {
	if st == nil {
		return false
	}
	if v := st.verifier(); v != nil {
		ok, err := v.Verify(pw)
		return err == nil && ok
	}
	st.mu.Lock()
	salt := append([]byte(nil), st.salt...)
	hash := append([]byte(nil), st.hash...)
	st.mu.Unlock()
	if len(hash) != 32 || len(salt) == 0 {
		return false
	}
	candidate := pbkdf2SHA256([]byte(pw), salt, 60_000, 32)
	return subtle.ConstantTimeCompare(candidate, hash) == 1
}

// Lock engages the privacy lock screen (entering StageSetup if no password is configured yet).
func (st *State) Lock() {
	if st == nil {
		return
	}
	st.PasswordInput.Set("")
	st.ConfirmInput.Set("")
	st.RevealPassword.Set(false)
	st.ErrorText.Set("")
	st.ClockText.Set(st.now().Format("15:04:05"))
	if st.HasPassword() {
		st.Stage.Set(StageLocked)
	} else {
		st.Stage.Set(StageSetup)
	}
	st.Locked.Set(true)
	if st.OnLocked != nil {
		st.OnLocked()
	}
}

// RemainingCooldownSeconds returns how many seconds remain in the brute-force backoff window.
func (st *State) RemainingCooldownSeconds() int {
	if st == nil {
		return 0
	}
	until := st.CooldownUntilUnix.Peek()
	if until <= 0 {
		return 0
	}
	rem := until - st.now().Unix()
	if rem <= 0 {
		return 0
	}
	return int(rem)
}

// SubmitSetup configures a first-time lock password from PasswordInput + ConfirmInput and engages StageLocked.
func (st *State) SubmitSetup() bool {
	pw := st.PasswordInput.Peek()
	confirm := st.ConfirmInput.Peek()
	if len(pw) < 4 {
		st.ErrorText.Set("Password must be at least 4 characters")
		return false
	}
	if pw != confirm {
		st.ErrorText.Set("Passwords do not match")
		return false
	}
	if err := st.SetPassword(pw); err != nil {
		st.ErrorText.Set(err.Error())
		return false
	}
	st.PasswordInput.Set("")
	st.ConfirmInput.Set("")
	st.ErrorText.Set("")
	st.Stage.Set(StageLocked)
	return true
}

// Unlock validates pw against the configured credential, enforcing exponential cooldown after 3 failures.
func (st *State) Unlock(pw string) bool {
	if st == nil {
		return false
	}
	st.unlockMu.Lock()
	defer st.unlockMu.Unlock()
	if rem := st.RemainingCooldownSeconds(); rem > 0 {
		st.ErrorText.Set(fmt.Sprintf("Too many attempts. Try again in %ds.", rem))
		return false
	}
	if st.VerifyPassword(pw) {
		st.FailedAttempts.Set(0)
		st.CooldownUntilUnix.Set(0)
		st.PasswordInput.Set("")
		st.RevealPassword.Set(false)
		st.ErrorText.Set("")
		st.Locked.Set(false)
		st.TouchActivity()
		if st.OnUnlocked != nil {
			st.OnUnlocked()
		}
		return true
	}

	attempts := st.FailedAttempts.Peek() + 1
	st.FailedAttempts.Set(attempts)
	st.PasswordInput.Set("")
	if attempts >= 3 {
		backoff := []int64{5, 15, 30, 60}
		idx := attempts - 3
		if idx >= len(backoff) {
			idx = len(backoff) - 1
		}
		sec := backoff[idx]
		st.CooldownUntilUnix.Set(st.now().Unix() + sec)
		st.ErrorText.Set(fmt.Sprintf("Invalid password. Locked for %ds.", sec))
	} else {
		st.ErrorText.Set("Invalid password")
	}
	return false
}

// TouchActivity records user interaction to reset idle-timeout tracking.
func (st *State) TouchActivity() {
	if st == nil {
		return
	}
	st.mu.Lock()
	st.lastActivity = st.now()
	st.mu.Unlock()
}

// CheckIdleTimeout engages Lock() if timeout > 0 and elapsed inactivity exceeds timeout.
func (st *State) CheckIdleTimeout(timeout time.Duration) bool {
	if st == nil || timeout <= 0 {
		return false
	}
	st.mu.Lock()
	if st.Locked.Peek() || st.now().Sub(st.lastActivity) < timeout {
		st.mu.Unlock()
		return false
	}
	st.lastActivity = st.now()
	st.mu.Unlock()
	st.Lock()
	return true
}

// Options customizes the visual appearance of Render.
type Options struct {
	Title    string
	Subtitle string
}

// Render mounts a full-window blackout privacy lock overlay whenever st.Locked is true.
func Render(st *State, opts Options) {
	if st == nil {
		return
	}
	title := strings.TrimSpace(opts.Title)
	if title == "" {
		title = "Workspace Locked"
	}
	subtitle := strings.TrimSpace(opts.Subtitle)
	if subtitle == "" {
		subtitle = "Enter your passphrase to resume."
	}

	dialogOpen := ui.NewSignal(st.Locked.Peek())
	ui.Effect(func() {
		locked := st.Locked.Get()
		if dialogOpen.Peek() != locked {
			dialogOpen.Set(locked)
		}
	})
	ui.Effect(func() {
		// Re-assert modal dialog whenever Escape/backdrop attempts to dismiss while still locked.
		if !dialogOpen.Get() && st.Locked.Peek() {
			dialogOpen.Set(true)
		}
	})

	ui.DialogBase(dialogOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(
			s.Position(s.Absolute),
			s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
			s.ZIndex(9500),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Background(s.Palette.Background),
		)
		panel.Role(ui.RoleDialog).Style(
			s.Width(360),
			s.Padding(22, 24),
			s.Gap(12),
			rad(8),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.BorderStrong),
			s.Align(s.Center),
		).Children(func() {
			ui.Dynamic(func() {
				ui.Text(st.ClockText.Get()).Style(
					s.Font("monospace"), s.FontSize(22), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent),
				)
			})
			ui.Text(title).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))

			ui.Dynamic(func() {
				stage := st.Stage.Get()
				if stage == StageSetup {
					ui.Text("Set a lock passphrase (min 4 characters).").Style(
						s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center),
					)
					renderPassInput(st.PasswordInput, st.RevealPassword, "New passphrase", "lock-setup-pw", func() {
						st.SubmitSetup()
					})
					renderPassInput(st.ConfirmInput, st.RevealPassword, "Confirm passphrase", "lock-setup-confirm", func() {
						st.SubmitSetup()
					})
					ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Justify(s.End)).Children(func() {
						ui.Button("Cancel").Style(
							s.Height(28), s.Padding(0, 12), rad(4), s.FontSize(11.5),
							s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
							s.TextColor(s.Palette.Text), s.Cursor(s.CursorPointer),
						).OnClick(func() { st.Locked.Set(false); st.TouchActivity() })
						ui.Button("Set & Lock").Style(
							s.Height(28), s.Padding(0, 14), rad(4), s.FontSize(11.5), s.FontWeight(s.Semibold),
							s.Background(s.Palette.Accent), s.TextColor(s.Hex("#FFFFFF")), s.Cursor(s.CursorPointer),
						).OnClick(func() { st.SubmitSetup() })
					})
				} else {
					ui.Text(subtitle).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center))
					renderPassInput(st.PasswordInput, st.RevealPassword, "Passphrase", "lock-unlock-pw", func() {
						st.Unlock(st.PasswordInput.Peek())
					})
					ui.Dynamic(func() {
						until := st.CooldownUntilUnix.Get()
						_ = st.ClockText.Get()
						rem := until - st.now().Unix()
						inCooldown := rem > 0
						lbl := "Unlock"
						if inCooldown {
							lbl = fmt.Sprintf("Locked (%ds)", rem)
						}
						btn := ui.Button(lbl).
							Disabled(inCooldown).
							Style(
								s.Width(s.Fill), s.Height(30), rad(4), s.FontSize(12), s.FontWeight(s.Semibold),
								s.Background(s.Palette.Accent), s.TextColor(s.Hex("#FFFFFF")),
							)
						if inCooldown {
							btn.Tooltip(fmt.Sprintf("Too many failed attempts; wait %ds before retrying", rem)).
								Style(s.Opacity(0.55), s.Cursor(s.CursorNotAllowed))
						} else {
							btn.Style(s.Cursor(s.CursorPointer)).
								OnClick(func() {
									st.Unlock(st.PasswordInput.Peek())
								})
						}
					})
				}
			})

			ui.Dynamic(func() {
				errMsg := st.ErrorText.Get()
				if errMsg != "" {
					ui.Text(errMsg).Style(s.FontSize(11), s.TextColor(s.Hex("#EF4444")), s.TextAlign(s.Center))
				}
			})
		})
	})
}

func renderPassInput(val *ui.Signal[string], reveal *ui.Signal[bool], placeholder, id string, onEnter func()) {
	ui.Row().Style(
		s.Width(s.Fill), s.Height(30), s.Padding(0, 6), s.Align(s.Center), s.Gap(4),
		rad(4), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
	).Children(func() {
		ui.Dynamic(func() {
			in := ui.TextInput(val).Placeholder(placeholder).Password(!reveal.Get())
			if onEnter != nil {
				in.OnSubmit(onEnter)
			}
			in.Style(
				s.Width(0), s.Grow(1), s.Height(26), s.FontSize(12), s.Background(s.Transparent), s.TextColor(s.Palette.Text),
			)
		})
		ui.Button(func() string {
			if reveal.Get() {
				return "Hide"
			}
			return "Show"
		}).KeepFocus().Style(
			s.Height(22), s.Padding(0, 6), rad(3), s.FontSize(10),
			s.Background(s.Palette.Surface), s.TextColor(s.Palette.TextMuted), s.Cursor(s.CursorPointer),
		).OnClick(func() {
			reveal.Set(!reveal.Peek())
		})
	})
}

// pbkdf2SHA256 implements RFC 2898 PBKDF2-HMAC-SHA256 using only the Go standard library.
func pbkdf2SHA256(password, salt []byte, iter, keyLen int) []byte {
	hashLen := sha256.Size
	numBlocks := (keyLen + hashLen - 1) / hashLen
	dk := make([]byte, 0, numBlocks*hashLen)
	var blockBuf [4]byte

	for block := 1; block <= numBlocks; block++ {
		mac := hmac.New(sha256.New, password)
		mac.Write(salt)
		binary.BigEndian.PutUint32(blockBuf[:], uint32(block))
		mac.Write(blockBuf[:])
		u := mac.Sum(nil)
		t := make([]byte, len(u))
		copy(t, u)

		for i := 1; i < iter; i++ {
			mac.Reset()
			mac.Write(u)
			u = mac.Sum(u[:0])
			for j := range t {
				t[j] ^= u[j]
			}
		}
		dk = append(dk, t...)
	}
	return dk[:keyLen]
}
