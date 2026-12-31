// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package workbench provides a 100% pure-Go (CGO_ENABLED=0), zero-sibling-dependency
// modular desktop application shell and type-safe capability kernel for MyGo.
// Feature modules register panels, center tabs, launchers, commands, status items,
// settings sections, CLI hooks, and typed capabilities without importing sibling modules.
package workbench

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"hash/fnv"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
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

// ErrCapabilityUnavailable is returned when an optional cross-module capability is not mounted.
var ErrCapabilityUnavailable = errors.New("workbench: requested capability is not mounted")

// Module is the sole contract every pluggable feature package implements to join a Kernel.
type Module interface {
	ID() string
	Register(k *Kernel) error
}

// AppSpec declaratively describes a modular desktop application assembled from independent Modules.
type AppSpec struct {
	ID            string
	Title         string
	Version       string
	StoreDir      string
	DefaultLocale string
	Modules       []Module
}

// SlotKind identifies a dockable region around the center workspace.
type SlotKind string

const (
	SlotLeft   SlotKind = "left"
	SlotRight  SlotKind = "right"
	SlotBottom SlotKind = "bottom"
)

// PanelSpec mounts a dockable side or bottom panel into a Kernel slot.
type PanelSpec struct {
	ID            string
	ModuleID      string
	TitleKey      string
	FallbackTitle string
	Slot          SlotKind
	DefaultOpen   bool
	Order         int
	BadgeText     func(k *Kernel) string
	Render        func(k *Kernel)
}

// TabSpec mounts a primary document or studio tab in the center workspace.
type TabSpec struct {
	ID         string
	Kind       string
	ModuleID   string
	Title      *ui.Signal[string]
	Badge      string
	AccentHex  string
	Closable   bool
	OnActivate func()
	OnClose    func() bool
	Render     func(k *Kernel)
}

// LauncherSpec registers a unified entry point into the main workspace.
type LauncherSpec struct {
	ID            string
	ModuleID      string
	TitleKey      string
	FallbackTitle string
	DescKey       string
	FallbackDesc  string
	Badge         string
	AccentHex     string
	Order         int
	OnLaunch      func(k *Kernel)
}

// CommandSpec registers an action for command palettes and shortcut dispatchers.
type CommandSpec struct {
	ID            string
	ModuleID      string
	TitleKey      string
	FallbackTitle string
	ShortcutLabel string
	Run           func(k *Kernel)
}

// StatusItemSpec contributes a reactive telemetry item to the bottom status bar.
type StatusItemSpec struct {
	ID         string
	ModuleID   string
	AlignRight bool
	Order      int
	Text       func(k *Kernel) string
	OnClick    func(k *Kernel)
}

// SettingsSectionSpec contributes a module-scoped page to the unified settings view.
type SettingsSectionSpec struct {
	ID            string
	ModuleID      string
	TitleKey      string
	FallbackTitle string
	Order         int
	Render        func(k *Kernel)
}

// CLIHookSpec allows modules to register optional CLI flags and headless daemon handlers.
type CLIHookSpec struct {
	ModuleID      string
	RegisterFlags func(fs *flag.FlagSet)
	TryHandle     func(ctx context.Context) (handled bool, exitCode int, err error)
}

// LifecycleSpec hooks into startup, graceful window close checks, and shutdown cleanup.
type LifecycleSpec struct {
	ModuleID    string
	OnStart     func(k *Kernel)
	BeforeClose func(k *Kernel) (allow bool, reason string)
	OnShutdown  func(ctx context.Context, k *Kernel)
}

// TaskStatus describes the execution state of a managed background job.
type TaskStatus string

const (
	TaskQueued    TaskStatus = "queued"
	TaskRunning   TaskStatus = "running"
	TaskCompleted TaskStatus = "completed"
	TaskFailed    TaskStatus = "failed"
	TaskCanceled  TaskStatus = "canceled"
)

// TaskInfo snapshots a background task managed by Kernel.
type TaskInfo struct {
	ID          string
	ModuleID    string
	Title       string
	Detail      string
	ProgressPct int
	Status      TaskStatus
	ErrText     string
}

// StoreBackend abstracts raw persistence for ScopedStore (local disk, SQLite, encrypted store, or in-memory).
type StoreBackend interface {
	Save(namespace, key string, data []byte) error
	Load(namespace, key string) ([]byte, error)
}

// ScopedStore provides per-module namespaced JSON persistence via disk or a custom StoreBackend.
type ScopedStore struct {
	baseDir string
	backend StoreBackend
	mu      sync.Mutex
}

// NewScopedStore initializes a ScopedStore rooted at baseDir on local disk.
func NewScopedStore(baseDir string) *ScopedStore {
	return &ScopedStore{baseDir: strings.TrimSpace(baseDir)}
}

// NewScopedStoreWithBackend initializes a ScopedStore backed by a custom StoreBackend implementation.
func NewScopedStoreWithBackend(backend StoreBackend) *ScopedStore {
	return &ScopedStore{backend: backend}
}

func sanitizeKey(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "default"
	}
	var b strings.Builder
	hasUnsafe := false
	for _, r := range strings.ToLower(trimmed) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
			hasUnsafe = true
		}
	}
	if b.Len() == 0 {
		return "default"
	}
	if hasUnsafe || strings.ToLower(trimmed) != trimmed {
		h := fnv.New32a()
		_, _ = h.Write([]byte(trimmed))
		return fmt.Sprintf("%s_%08x", b.String(), h.Sum32())
	}
	return b.String()
}

// SaveJSON writes val atomically as indented JSON under <baseDir>/<namespace>/<key>.json (or custom StoreBackend).
func (st *ScopedStore) SaveJSON(namespace, key string, val any) error {
	if st == nil {
		return nil
	}
	raw, err := json.MarshalIndent(val, "", "  ")
	if err != nil {
		return err
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.backend != nil {
		return st.backend.Save(namespace, key, raw)
	}
	if st.baseDir == "" {
		return nil
	}
	dir := filepath.Join(st.baseDir, sanitizeKey(namespace))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	target := filepath.Join(dir, sanitizeKey(key)+".json")
	tmp, err := os.CreateTemp(dir, ".tmp-*.json")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	_ = tmp.Sync()
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	_ = os.Chmod(tmpName, 0o600)
	if err := os.Rename(tmpName, target); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}

// LoadJSON reads JSON from <baseDir>/<namespace>/<key>.json (or custom StoreBackend) into dst.
func (st *ScopedStore) LoadJSON(namespace, key string, dst any) error {
	if st == nil {
		return os.ErrNotExist
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	var (
		raw []byte
		err error
	)
	if st.backend != nil {
		raw, err = st.backend.Load(namespace, key)
	} else {
		if st.baseDir == "" {
			return os.ErrNotExist
		}
		raw, err = os.ReadFile(filepath.Join(st.baseDir, sanitizeKey(namespace), sanitizeKey(key)+".json"))
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, dst)
}

// Kernel orchestrates mounted modules, dockable slots, workspace tabs, capabilities,
// scoped storage, background tasks, and graceful shutdown guards.
type Kernel struct {
	Spec  AppSpec
	Store *ScopedStore

	Locale             *ui.Signal[string]
	Tabs               *ui.Signal[[]*TabSpec]
	ActiveTabID        *ui.Signal[string]
	SplitTabID         *ui.Signal[string]
	LeftOpen           *ui.Signal[bool]
	RightOpen          *ui.Signal[bool]
	BottomOpen         *ui.Signal[bool]
	ActiveLeftPanel    *ui.Signal[string]
	ActiveRightPanel   *ui.Signal[string]
	ActiveBottomPanel  *ui.Signal[string]
	CloseGuardOpen     *ui.Signal[bool]
	CloseGuardReason   *ui.Signal[string]
	StatusBanner       *ui.Signal[string]
	Tasks              *ui.Signal[[]TaskInfo]
	CapabilityRevision *ui.Signal[int]

	mu               sync.RWMutex
	uiCtx            *ui.Context
	moduleOrder      []string
	modulesByID      map[string]Module
	panels           []PanelSpec
	launchers        []LauncherSpec
	commands         []CommandSpec
	statusItems      []StatusItemSpec
	settingsSections []SettingsSectionSpec
	cliHooks         []CLIHookSpec
	lifecycles       []LifecycleSpec
	i18n             map[string]map[string]string

	capMu sync.RWMutex
	caps  map[reflect.Type][]any

	taskMu       sync.Mutex
	taskCancels  map[string]context.CancelFunc
	taskWG       sync.WaitGroup
	shuttingDown bool
	capRev       atomic.Int64
	seq          atomic.Uint64
	shutOnce     sync.Once
}

// NewKernel constructs a Kernel and registers all modules declared in spec.
func NewKernel(spec AppSpec) (*Kernel, error) {
	if strings.TrimSpace(spec.ID) == "" {
		spec.ID = "workbench-app"
	}
	if strings.TrimSpace(spec.Title) == "" {
		spec.Title = spec.ID
	}
	if strings.TrimSpace(spec.DefaultLocale) == "" {
		spec.DefaultLocale = "en"
	}

	k := &Kernel{
		Spec:               spec,
		Store:              NewScopedStore(spec.StoreDir),
		Locale:             ui.NewSignal(spec.DefaultLocale),
		Tabs:               ui.NewSignalFunc([]*TabSpec{}, slices.Equal[[]*TabSpec]),
		ActiveTabID:        ui.NewSignal(""),
		SplitTabID:         ui.NewSignal(""),
		LeftOpen:           ui.NewSignal(false),
		RightOpen:          ui.NewSignal(false),
		BottomOpen:         ui.NewSignal(false),
		ActiveLeftPanel:    ui.NewSignal(""),
		ActiveRightPanel:   ui.NewSignal(""),
		ActiveBottomPanel:  ui.NewSignal(""),
		CloseGuardOpen:     ui.NewSignal(false),
		CloseGuardReason:   ui.NewSignal(""),
		StatusBanner:       ui.NewSignal("Ready"),
		Tasks:              ui.NewSignalFunc([]TaskInfo{}, slices.Equal[[]TaskInfo]),
		CapabilityRevision: ui.NewSignal(0),
		modulesByID:        make(map[string]Module),
		i18n:               make(map[string]map[string]string),
		caps:               make(map[reflect.Type][]any),
		taskCancels:        make(map[string]context.CancelFunc),
	}

	for _, mod := range spec.Modules {
		if mod == nil {
			continue
		}
		id := strings.TrimSpace(mod.ID())
		if id == "" {
			return nil, fmt.Errorf("workbench: module %T returned empty ID", mod)
		}
		if _, dup := k.modulesByID[id]; dup {
			return nil, fmt.Errorf("workbench: duplicate module ID %q", id)
		}
		k.modulesByID[id] = mod
		k.moduleOrder = append(k.moduleOrder, id)
		if err := mod.Register(k); err != nil {
			return nil, fmt.Errorf("workbench: register module %q: %w", id, err)
		}
	}

	k.finalizeDefaults()
	return k, nil
}

func (k *Kernel) finalizeDefaults() {
	sort.SliceStable(k.panels, func(i, j int) bool { return k.panels[i].Order < k.panels[j].Order })
	sort.SliceStable(k.launchers, func(i, j int) bool { return k.launchers[i].Order < k.launchers[j].Order })
	sort.SliceStable(k.statusItems, func(i, j int) bool { return k.statusItems[i].Order < k.statusItems[j].Order })
	sort.SliceStable(k.settingsSections, func(i, j int) bool { return k.settingsSections[i].Order < k.settingsSections[j].Order })

	for _, p := range k.panels {
		switch p.Slot {
		case SlotLeft:
			if k.ActiveLeftPanel.Peek() == "" {
				k.ActiveLeftPanel.Set(p.ID)
			}
			if p.DefaultOpen {
				k.LeftOpen.Set(true)
			}
		case SlotRight:
			if k.ActiveRightPanel.Peek() == "" {
				k.ActiveRightPanel.Set(p.ID)
			}
			if p.DefaultOpen {
				k.RightOpen.Set(true)
			}
		case SlotBottom:
			if k.ActiveBottomPanel.Peek() == "" {
				k.ActiveBottomPanel.Set(p.ID)
			}
			if p.DefaultOpen {
				k.BottomOpen.Set(true)
			}
		}
	}
}

func (k *Kernel) postUI(fn func()) {
	k.mu.RLock()
	ctx := k.uiCtx
	k.mu.RUnlock()
	if ctx != nil {
		ctx.Post(fn)
	} else {
		fn()
	}
}

// Provide registers an implementation of capability interface T on Kernel.
func Provide[T any](k *Kernel, impl T) {
	if k == nil {
		return
	}
	key := reflect.TypeFor[T]()
	k.capMu.Lock()
	k.caps[key] = append(k.caps[key], impl)
	k.capMu.Unlock()
	rev := int(k.capRev.Add(1))
	k.postUI(func() { k.CapabilityRevision.Set(rev) })
}

// Use retrieves the first registered implementation of capability interface T.
func Use[T any](k *Kernel) (T, bool) {
	var zero T
	if k == nil {
		return zero, false
	}
	key := reflect.TypeFor[T]()
	k.capMu.RLock()
	list := k.caps[key]
	k.capMu.RUnlock()
	for _, item := range list {
		if typed, ok := item.(T); ok {
			return typed, true
		}
	}
	return zero, false
}

// UseAll retrieves all registered implementations of capability interface T in registration order.
func UseAll[T any](k *Kernel) []T {
	if k == nil {
		return nil
	}
	key := reflect.TypeFor[T]()
	k.capMu.RLock()
	list := append([]any(nil), k.caps[key]...)
	k.capMu.RUnlock()
	out := make([]T, 0, len(list))
	for _, item := range list {
		if typed, ok := item.(T); ok {
			out = append(out, typed)
		}
	}
	return out
}

// HasCapability reports whether at least one module provides capability T.
func HasCapability[T any](k *Kernel) bool {
	_, ok := Use[T](k)
	return ok
}

// RegisterPanel registers a dockable panel in SlotLeft, SlotRight, or SlotBottom.
func (k *Kernel) RegisterPanel(p PanelSpec) {
	k.mu.Lock()
	k.panels = append(k.panels, p)
	k.mu.Unlock()
}

// RegisterLauncher registers a launcher entry in the shell welcome/header grid.
func (k *Kernel) RegisterLauncher(l LauncherSpec) {
	k.mu.Lock()
	k.launchers = append(k.launchers, l)
	k.mu.Unlock()
}

// RegisterCommand registers a command palette / shortcut action.
func (k *Kernel) RegisterCommand(c CommandSpec) {
	k.mu.Lock()
	k.commands = append(k.commands, c)
	k.mu.Unlock()
}

// RegisterStatusItem registers a status bar telemetry item.
func (k *Kernel) RegisterStatusItem(item StatusItemSpec) {
	k.mu.Lock()
	k.statusItems = append(k.statusItems, item)
	k.mu.Unlock()
}

// RegisterSettingsSection registers a module settings section.
func (k *Kernel) RegisterSettingsSection(sec SettingsSectionSpec) {
	k.mu.Lock()
	k.settingsSections = append(k.settingsSections, sec)
	k.mu.Unlock()
}

// RegisterCLIHook registers optional CLI flags and headless entrypoint handling.
func (k *Kernel) RegisterCLIHook(h CLIHookSpec) {
	k.mu.Lock()
	k.cliHooks = append(k.cliHooks, h)
	k.mu.Unlock()
}

// RegisterLifecycle registers startup, close-guard, and shutdown callbacks.
func (k *Kernel) RegisterLifecycle(l LifecycleSpec) {
	k.mu.Lock()
	k.lifecycles = append(k.lifecycles, l)
	k.mu.Unlock()
}

// RegisterTranslations merges locale key-value pairs into Kernel's i18n catalog.
func (k *Kernel) RegisterTranslations(locale string, entries map[string]string) {
	loc := strings.ToLower(strings.TrimSpace(locale))
	if loc == "" {
		loc = "en"
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.i18n[loc] == nil {
		k.i18n[loc] = make(map[string]string, len(entries))
	}
	for key, val := range entries {
		k.i18n[loc][key] = val
	}
}

// T resolves a localized string for key under the active Locale, falling back to fallback.
func (k *Kernel) T(key, fallback string) string {
	loc := strings.ToLower(strings.TrimSpace(k.Locale.Peek()))
	k.mu.RLock()
	defer k.mu.RUnlock()
	if m := k.i18n[loc]; m != nil {
		if v, ok := m[key]; ok && v != "" {
			return v
		}
	}
	if m := k.i18n["en"]; m != nil {
		if v, ok := m[key]; ok && v != "" {
			return v
		}
	}
	return fallback
}

// OpenTab appends or activates tab in the center workspace.
func (k *Kernel) OpenTab(tab *TabSpec) {
	if tab == nil {
		return
	}
	if tab.ID == "" {
		tab.ID = fmt.Sprintf("tab-%d", k.seq.Add(1))
	}
	if tab.Title == nil {
		tab.Title = ui.NewSignal(tab.ID)
	}
	cur := append([]*TabSpec(nil), k.Tabs.Peek()...)
	for _, existing := range cur {
		if existing.ID == tab.ID {
			k.ActivateTab(tab.ID)
			return
		}
	}
	cur = append(cur, tab)
	k.Tabs.Set(cur)
	k.ActivateTab(tab.ID)
}

// ActivateTab focuses the center workspace tab with id.
func (k *Kernel) ActivateTab(id string) {
	k.ActiveTabID.Set(id)
	for _, tab := range k.Tabs.Peek() {
		if tab.ID == id && tab.OnActivate != nil {
			tab.OnActivate()
			break
		}
	}
}

// CloseTab removes tab id from the center workspace if OnClose allows it.
func (k *Kernel) CloseTab(id string) bool {
	cur := k.Tabs.Peek()
	idx := -1
	for i, tab := range cur {
		if tab.ID == id {
			if tab.OnClose != nil && !tab.OnClose() {
				return false
			}
			idx = i
			break
		}
	}
	if idx < 0 {
		return false
	}
	next := make([]*TabSpec, 0, len(cur)-1)
	next = append(next, cur[:idx]...)
	next = append(next, cur[idx+1:]...)
	k.Tabs.Set(next)
	if k.SplitTabID.Peek() == id {
		k.SplitTabID.Set("")
	}
	if k.ActiveTabID.Peek() == id {
		if len(next) > 0 {
			pick := idx
			if pick >= len(next) {
				pick = len(next) - 1
			}
			k.ActiveTabID.Set(next[pick].ID)
		} else {
			k.ActiveTabID.Set("")
		}
	}
	return true
}

// ToggleSlot toggles visibility of SlotLeft, SlotRight, or SlotBottom.
func (k *Kernel) ToggleSlot(slot SlotKind) {
	switch slot {
	case SlotLeft:
		k.LeftOpen.Set(!k.LeftOpen.Peek())
	case SlotRight:
		k.RightOpen.Set(!k.RightOpen.Peek())
	case SlotBottom:
		k.BottomOpen.Set(!k.BottomOpen.Peek())
	}
}

// RunTask executes a tracked background job with reactive progress updates in k.Tasks.
// CancelTask cancels a specific running background task by ID.
func (k *Kernel) CancelTask(id string) {
	k.taskMu.Lock()
	cancel := k.taskCancels[id]
	k.taskMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (k *Kernel) RunTask(parent context.Context, moduleID, title string, fn func(ctx context.Context, report func(pct int, detail string)) error) string {
	if parent == nil {
		parent = context.Background()
	}
	k.taskMu.Lock()
	if k.shuttingDown {
		k.taskMu.Unlock()
		return ""
	}
	ctx, cancel := context.WithCancel(parent)
	id := fmt.Sprintf("task-%d", k.seq.Add(1))
	k.taskCancels[id] = cancel
	k.taskWG.Add(1)
	k.taskMu.Unlock()

	k.upsertTask(TaskInfo{ID: id, ModuleID: moduleID, Title: title, Status: TaskRunning})

	go func() {
		defer func() {
			if rec := recover(); rec != nil {
				k.upsertTask(TaskInfo{ID: id, ModuleID: moduleID, Title: title, Status: TaskFailed, ErrText: fmt.Sprintf("panic: %v", rec)})
			}
			k.taskMu.Lock()
			delete(k.taskCancels, id)
			k.taskMu.Unlock()
			k.taskWG.Done()
		}()
		var lastPct int
		var lastDetail string
		err := fn(ctx, func(pct int, detail string) {
			lastPct = pct
			lastDetail = detail
			k.upsertTask(TaskInfo{ID: id, ModuleID: moduleID, Title: title, ProgressPct: pct, Detail: detail, Status: TaskRunning})
		})
		switch {
		case errors.Is(err, context.Canceled):
			k.upsertTask(TaskInfo{ID: id, ModuleID: moduleID, Title: title, ProgressPct: lastPct, Detail: lastDetail, Status: TaskCanceled})
		case err != nil:
			k.upsertTask(TaskInfo{ID: id, ModuleID: moduleID, Title: title, ProgressPct: lastPct, Detail: lastDetail, Status: TaskFailed, ErrText: err.Error()})
		default:
			k.upsertTask(TaskInfo{ID: id, ModuleID: moduleID, Title: title, ProgressPct: 100, Detail: lastDetail, Status: TaskCompleted})
		}
	}()
	return id
}

func (k *Kernel) upsertTask(info TaskInfo) {
	k.postUI(func() {
		cur := append([]TaskInfo(nil), k.Tasks.Peek()...)
		found := false
		for i := range cur {
			if cur[i].ID == info.ID {
				cur[i] = info
				found = true
				break
			}
		}
		if !found {
			cur = append(cur, info)
		}
		k.Tasks.Set(cur)
	})
}

// Start invokes all registered LifecycleSpec.OnStart hooks.
func (k *Kernel) Start() {
	k.mu.RLock()
	hooks := append([]LifecycleSpec(nil), k.lifecycles...)
	k.mu.RUnlock()
	for _, h := range hooks {
		if h.OnStart != nil {
			h.OnStart(k)
		}
	}
}

// RequestClose checks all LifecycleSpec.BeforeClose guards. If any module blocks closing,
// CloseGuardOpen and CloseGuardReason are populated and false is returned.
func (k *Kernel) RequestClose() bool {
	k.mu.RLock()
	hooks := append([]LifecycleSpec(nil), k.lifecycles...)
	k.mu.RUnlock()
	for _, h := range hooks {
		if h.BeforeClose != nil {
			if allow, reason := h.BeforeClose(k); !allow {
				k.CloseGuardReason.Set(reason)
				k.CloseGuardOpen.Set(true)
				return false
			}
		}
	}
	return true
}

// Shutdown cancels all running background tasks and runs all OnShutdown hooks once.
func (k *Kernel) Shutdown(ctx context.Context) {
	if ctx == nil {
		ctx = context.Background()
	}
	k.shutOnce.Do(func() {
		k.taskMu.Lock()
		k.shuttingDown = true
		for _, cancel := range k.taskCancels {
			cancel()
		}
		k.taskCancels = make(map[string]context.CancelFunc)
		k.taskMu.Unlock()

		done := make(chan struct{})
		go func() {
			k.taskWG.Wait()
			close(done)
		}()
		select {
		case <-done:
		case <-ctx.Done():
		}

		k.mu.RLock()
		hooks := append([]LifecycleSpec(nil), k.lifecycles...)
		k.mu.RUnlock()
		for _, h := range hooks {
			if h.OnShutdown != nil {
				h.OnShutdown(ctx, k)
			}
		}
	})
}

// ShellOptions configures RenderShell dimensions and styling.
type ShellOptions struct {
	Height      float32
	FillHeight  bool
	LeftWidth   float32
	RightWidth  float32
	BottomH     float32
	HideTopBar  bool
	HideStatus  bool
	WelcomeText string
}

// RenderShell renders a complete 5-zone modular desktop workbench shell driven strictly by k.
func RenderShell(k *Kernel, opts ShellOptions) {
	if k == nil {
		return
	}
	if cur := ui.Current(); cur != nil {
		k.mu.Lock()
		k.uiCtx = cur
		k.mu.Unlock()
	}

	leftW := opts.LeftWidth
	if leftW <= 0 {
		leftW = 210
	}
	rightW := opts.RightWidth
	if rightW <= 0 {
		rightW = 220
	}
	bottomH := opts.BottomH
	if bottomH <= 0 {
		bottomH = 120
	}

	root := ui.Column().Style(
		s.Width(s.Fill),
		rad(6),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Overflow(s.Clip),
	)
	if opts.FillHeight {
		root.Style(s.Height(0), s.Grow(1), s.MinHeight(0))
	} else if opts.Height > 0 {
		root.Style(s.Height(opts.Height))
	} else {
		root.Style(s.Height(360))
	}

	root.Children(func() {
		// Top tab & slot toggle bar
		if !opts.HideTopBar {
			ui.Row().Style(
				s.Width(s.Fill), s.Height(32), s.Padding(0, 8), s.Align(s.Center),
				s.Justify(s.SpaceBetween), s.Gap(6),
				s.Background(s.Palette.Surface),
				s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border), s.Shrink(0),
			).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(4), s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Text(k.Spec.Title).Style(
						s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true), s.Padding(0, 6, 0, 0),
					)
					ui.Dynamic(func() {
						tabs := k.Tabs.Get()
						activeID := k.ActiveTabID.Get()
						for _, tab := range tabs {
							tItem := tab
							active := tItem.ID == activeID
							bg := s.Transparent
							fg := s.Palette.TextMuted
							bc := s.Transparent
							if active {
								bg = s.Palette.Background
								fg = s.Palette.Text
								bc = s.Palette.BorderStrong
							}
							ui.Row().Style(
								s.Height(24), s.Padding(0, 8), s.Align(s.Center), s.Gap(5), rad(4),
								s.Background(bg), s.BorderWidth(1), s.BorderColor(bc), s.Cursor(s.CursorPointer),
							).OnClick(func() { k.ActivateTab(tItem.ID) }).Children(func() {
								ui.Text(tItem.Title.Get()).Style(s.FontSize(11), s.TextColor(fg), s.SingleLine(true))
								if tItem.Closable {
									ui.Button("x").Style(
										s.Width(14), s.Height(14), s.FontSize(9.5), s.TextColor(s.Palette.TextMuted),
										s.Background(s.Transparent), s.Cursor(s.CursorPointer),
									).OnClick(func() { k.CloseTab(tItem.ID) })
								}
							})
						}
					})
				})

				// Slot toggle buttons
				ui.Row().Style(s.Align(s.Center), s.Gap(4), s.Shrink(0)).Children(func() {
					renderSlotToggle(k, "Left", SlotLeft, k.LeftOpen)
					renderSlotToggle(k, "Bottom", SlotBottom, k.BottomOpen)
					renderSlotToggle(k, "Right", SlotRight, k.RightOpen)
				})
			})
		}

		// Close guard warning banner when a module blocks window close (UI5-5)
		ui.Show(k.CloseGuardOpen.Get, func() {
			ui.Row().Style(
				s.Width(s.Fill), s.Padding(6, 10), s.Gap(8),
				s.Align(s.Center), s.Justify(s.SpaceBetween),
				s.Background(s.Hex("#f59e0b").Alpha(0.14)),
				s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Hex("#f59e0b").Alpha(0.45)),
				s.Shrink(0),
			).Children(func() {
				ui.Text(func() string {
					reason := k.CloseGuardReason.Get()
					if reason == "" {
						reason = "Unsaved changes or active background tasks prevent closing."
					}
					return reason
				}).Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text), s.Grow(1))
				ui.Button("Dismiss").Style(
					s.Height(24), s.Padding(0, 8), rad(4), s.FontSize(10.5),
					s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
					s.TextColor(s.Palette.Text), s.Cursor(s.CursorPointer),
				).OnClick(func() {
					k.CloseGuardOpen.Set(false)
				})
			})
		})

		// Middle 3-column workspace (Left Dock | Center + Bottom | Right Dock)
		ui.Row().Style(s.Width(s.Fill), s.Height(0), s.Grow(1), s.MinHeight(0)).Children(func() {
			// Left dock
			ui.Show(k.LeftOpen.Get, func() {
				renderDockSlot(k, SlotLeft, k.ActiveLeftPanel, leftW, 0)
			})

			// Center + Bottom
			ui.Column().Style(s.Width(0), s.Grow(1), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
				// Center tab viewport
				ui.Box().Style(s.Width(s.Fill), s.Height(0), s.Grow(1), s.MinHeight(0), s.Padding(10)).Children(func() {
					ui.Dynamic(func() {
						activeID := k.ActiveTabID.Get()
						tabs := k.Tabs.Get()
						for _, tab := range tabs {
							if tab.ID == activeID && tab.Render != nil {
								tab.Render(k)
								return
							}
						}
						// Welcome launchers view when no tab is open
						ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
							welcome := opts.WelcomeText
							if welcome == "" {
								welcome = "Select a module launcher to open a workspace tab."
							}
							ui.Text(welcome).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
							ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Wrap(true)).Children(func() {
								k.mu.RLock()
								launchers := append([]LauncherSpec(nil), k.launchers...)
								k.mu.RUnlock()
								for _, l := range launchers {
									lItem := l
									ui.Button(k.T(lItem.TitleKey, lItem.FallbackTitle)).Style(
										s.Height(28), s.Padding(0, 12), rad(4), s.FontSize(11.5), s.FontWeight(s.Medium),
										s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
										s.TextColor(s.Palette.Text), s.Cursor(s.CursorPointer),
									).OnClick(func() {
										if lItem.OnLaunch != nil {
											lItem.OnLaunch(k)
										}
									})
								}
							})
						})
					})
				})

				// Bottom dock
				ui.Show(k.BottomOpen.Get, func() {
					renderDockSlot(k, SlotBottom, k.ActiveBottomPanel, 0, bottomH)
				})
			})

			// Right dock
			ui.Show(k.RightOpen.Get, func() {
				renderDockSlot(k, SlotRight, k.ActiveRightPanel, rightW, 0)
			})
		})

		// Bottom status bar
		if !opts.HideStatus {
			ui.Row().Style(
				s.Width(s.Fill), s.Height(24), s.Padding(0, 10), s.Align(s.Center),
				s.Justify(s.SpaceBetween), s.Gap(8),
				s.Background(s.Palette.Surface),
				s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border), s.Shrink(0),
			).Children(func() {
				ui.Dynamic(func() {
					ui.Text(k.StatusBanner.Get()).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
				})
				ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
					ui.Dynamic(func() {
						tasks := k.Tasks.Get()
						var activeTask *TaskInfo
						running, failed := 0, 0
						for i := range tasks {
							switch tasks[i].Status {
							case TaskRunning, TaskQueued:
								running++
								if activeTask == nil {
									activeTask = &tasks[i]
								}
							case TaskFailed:
								failed++
							}
						}
						if running > 0 {
							lbl := fmt.Sprintf("%d running", running)
							if activeTask != nil && activeTask.ProgressPct > 0 {
								lbl = fmt.Sprintf("%s (%d%%)", activeTask.Title, activeTask.ProgressPct)
							}
							ui.Text(lbl).Style(s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.Accent))
							if activeTask != nil {
								tid := activeTask.ID
								ui.Button("Cancel").Style(
									s.Height(18), s.Padding(0, 6), rad(3), s.FontSize(9.5),
									s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
									s.TextColor(s.Palette.TextMuted), s.Cursor(s.CursorPointer),
								).OnClick(func() { k.CancelTask(tid) })
							}
						}
						if failed > 0 {
							ui.Text(fmt.Sprintf("%d failed", failed)).Style(
								s.Font("monospace"), s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(s.Hex("#ef4444")),
							)
						}
					})
					for _, item := range k.statusItems {
						sItem := item
						if sItem.Text != nil {
							ui.Dynamic(func() {
								el := ui.Text(sItem.Text(k)).Style(s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.TextMuted))
								if sItem.OnClick != nil {
									el.Style(s.Cursor(s.CursorPointer)).OnClick(func() { sItem.OnClick(k) })
								}
							})
						}
					}
				})
			})
		}
	})
}

func renderSlotToggle(k *Kernel, label string, slot SlotKind, openSig *ui.Signal[bool]) {
	ui.Dynamic(func() {
		on := openSig.Get()
		bg := s.Palette.Background
		fg := s.Palette.TextMuted
		bc := s.Palette.Border
		if on {
			bg = s.Palette.Accent.Alpha(0.16)
			fg = s.Palette.Accent
			bc = s.Palette.Accent
		}
		ui.Button(label).Style(
			s.Height(20), s.Padding(0, 7), rad(3), s.FontSize(10), s.FontWeight(s.Medium),
			s.Background(bg), s.BorderWidth(1), s.BorderColor(bc), s.TextColor(fg), s.Cursor(s.CursorPointer),
		).OnClick(func() { k.ToggleSlot(slot) })
	})
}

func renderDockSlot(k *Kernel, slot SlotKind, activeSig *ui.Signal[string], w, h float32) {
	var panels []PanelSpec
	k.mu.RLock()
	allPanels := append([]PanelSpec(nil), k.panels...)
	k.mu.RUnlock()
	for _, p := range allPanels {
		if p.Slot == slot {
			panels = append(panels, p)
		}
	}
	col := ui.Column().Style(
		s.Background(s.Palette.Surface),
		s.BorderColor(s.Palette.Border),
		s.Shrink(0),
	)
	switch slot {
	case SlotLeft:
		col.Style(s.Width(w), s.Height(s.Fill), s.BorderWidth(0, 1, 0, 0))
	case SlotRight:
		col.Style(s.Width(w), s.Height(s.Fill), s.BorderWidth(0, 0, 0, 1))
	case SlotBottom:
		col.Style(s.Width(s.Fill), s.Height(h), s.BorderWidth(1, 0, 0, 0))
	}
	col.Children(func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Height(26), s.Padding(0, 8), s.Align(s.Center), s.Gap(6),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border), s.Shrink(0),
		).Children(func() {
			for _, p := range panels {
				pItem := p
				ui.Dynamic(func() {
					active := activeSig.Get() == pItem.ID
					fg := s.Palette.TextMuted
					if active {
						fg = s.Palette.Accent
					}
					ui.Button(k.T(pItem.TitleKey, pItem.FallbackTitle)).Style(
						s.Height(20), s.Padding(0, 6), rad(3), s.FontSize(10.5), s.FontWeight(s.Semibold),
						s.Background(s.Transparent), s.TextColor(fg), s.Cursor(s.CursorPointer),
					).OnClick(func() { activeSig.Set(pItem.ID) })
				})
			}
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(0), s.Grow(1), s.MinHeight(0), s.Padding(8)).Children(func() {
			ui.Dynamic(func() {
				act := activeSig.Get()
				for _, p := range panels {
					if p.ID == act && p.Render != nil {
						p.Render(k)
						return
					}
				}
			})
		})
	})
}
