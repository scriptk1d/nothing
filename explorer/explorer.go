// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package explorer provides a zero-coupled virtualized file browser, dual-pane commander
// workspace, and file/folder picker supporting pluggable backends (in-memory VFS and
// local OS filesystem) for MyGo desktop applications.
package explorer

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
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

var (
	svgFolder = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><path d="M2 4.5A1.5 1.5 0 0 1 3.5 3h3l1.5 1.8h4.5A1.5 1.5 0 0 1 14 6.3v5.7a1.5 1.5 0 0 1-1.5 1.5h-9A1.5 1.5 0 0 1 2 12z"/></svg>`))
	svgFile = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><path d="M4 2h5.5L13 5.5V13a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V3a1 1 0 0 1 1-1z"/><path d="M9 2v4h4"/></svg>`))
	svgArrowLeft = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M10 3.5L5.5 8 10 12.5"/></svg>`))
	svgArrowRight = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M6 3.5L10.5 8 6 12.5"/></svg>`))
	svgArrowUp = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M8 12.5v-9M4 7.5L8 3.5l4 4"/></svg>`))
)

// ViewMode controls whether directory entries render as a detailed table list or icon grid.
type ViewMode string

const (
	ModeList ViewMode = "list"
	ModeGrid ViewMode = "grid"
)

// Entry represents a single file or directory item returned by a Provider.
type Entry struct {
	Name        string
	Path        string
	IsDir       bool
	Size        int64
	ModTime     time.Time
	Permissions string
	Kind        string
}

// Provider abstracts a browsable file system (local disk, S3, SFTP, archive, or in-memory VFS).
type Provider interface {
	List(dir string) ([]Entry, error)
	Mkdir(dir, name string) error
	Delete(targetPath string) error
	Copy(srcPath, dstDir string) error
}

// ContextProvider is an optional extended filesystem interface for context-aware async backends
// (SFTP, cloud object stores, archives, or cancellable OS scans).
type ContextProvider interface {
	Provider
	ListContext(ctx context.Context, dir string) ([]Entry, error)
	Rename(oldPath, newPath string) error
}

// MemoryProvider is a thread-safe in-memory virtual filesystem ideal for previews, sandboxes, and tests.
type MemoryProvider struct {
	mu      sync.RWMutex
	entries map[string]Entry
}

// NewMemoryProvider creates an empty MemoryProvider rooted at "/".
func NewMemoryProvider() *MemoryProvider {
	mp := &MemoryProvider{
		entries: make(map[string]Entry),
	}
	mp.entries["/"] = Entry{
		Name:        "/",
		Path:        "/",
		IsDir:       true,
		ModTime:     time.Now(),
		Permissions: "drwxr-xr-x",
		Kind:        "Folder",
	}
	return mp
}

// Put registers or updates a virtual file or directory inside MemoryProvider, automatically creating parent dirs.
func (m *MemoryProvider) Put(fullPath string, isDir bool, size int64, modTime time.Time, perms string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	clean := cleanVPath(fullPath)
	if modTime.IsZero() {
		modTime = time.Date(2026, 12, 28, 8, 0, 0, 0, time.UTC)
	}
	if perms == "" {
		if isDir {
			perms = "drwxr-xr-x"
		} else {
			perms = "-rw-r--r--"
		}
	}
	cur := path.Dir(clean)
	for cur != "." && cur != "/" {
		if _, ok := m.entries[cur]; !ok {
			m.entries[cur] = Entry{
				Name:        path.Base(cur),
				Path:        cur,
				IsDir:       true,
				ModTime:     modTime,
				Permissions: "drwxr-xr-x",
				Kind:        "Folder",
			}
		}
		cur = path.Dir(cur)
	}
	kind := classifyFileKind(path.Base(clean), isDir)
	m.entries[clean] = Entry{
		Name:        path.Base(clean),
		Path:        clean,
		IsDir:       isDir,
		Size:        size,
		ModTime:     modTime,
		Permissions: perms,
		Kind:        kind,
	}
}

func (m *MemoryProvider) List(dir string) ([]Entry, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	clean := cleanVPath(dir)
	dirEnt, ok := m.entries[clean]
	if !ok || !dirEnt.IsDir {
		return nil, fmt.Errorf("directory not found: %s", clean)
	}
	var out []Entry
	for p, e := range m.entries {
		if p == "/" || p == clean {
			continue
		}
		if path.Dir(p) == clean {
			out = append(out, e)
		}
	}
	return out, nil
}

func (m *MemoryProvider) Mkdir(dir, name string) error {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" || strings.Contains(trimmed, "/") {
		return errors.New("invalid folder name")
	}
	target := cleanVPath(path.Join(cleanVPath(dir), trimmed))
	m.Put(target, true, 0, time.Now(), "drwxr-xr-x")
	return nil
}

func (m *MemoryProvider) Delete(targetPath string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	clean := cleanVPath(targetPath)
	if clean == "/" {
		return errors.New("cannot delete root directory")
	}
	if _, ok := m.entries[clean]; !ok {
		return errors.New("entry not found")
	}
	prefix := clean + "/"
	for k := range m.entries {
		if k == clean || strings.HasPrefix(k, prefix) {
			delete(m.entries, k)
		}
	}
	return nil
}

func (m *MemoryProvider) Copy(srcPath, dstDir string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	srcClean := cleanVPath(srcPath)
	dstCleanDir := cleanVPath(dstDir)
	srcEnt, ok := m.entries[srcClean]
	if !ok {
		return errors.New("source not found")
	}
	if d, okD := m.entries[dstCleanDir]; !okD || !d.IsDir {
		return errors.New("destination directory not found")
	}
	if srcEnt.IsDir && (dstCleanDir == srcClean || strings.HasPrefix(dstCleanDir, srcClean+"/")) {
		return errors.New("cannot copy directory into itself or a descendant")
	}
	dstTarget := cleanVPath(path.Join(dstCleanDir, srcEnt.Name))
	if dstTarget == srcClean {
		return nil
	}
	cp := srcEnt
	cp.Path = dstTarget
	var copiedChildren []Entry
	if srcEnt.IsDir {
		prefix := srcClean + "/"
		for k, child := range m.entries {
			if strings.HasPrefix(k, prefix) {
				rel := strings.TrimPrefix(k, prefix)
				cCopy := child
				cCopy.Path = cleanVPath(path.Join(dstTarget, rel))
				copiedChildren = append(copiedChildren, cCopy)
			}
		}
	}
	m.entries[dstTarget] = cp
	for _, cCopy := range copiedChildren {
		m.entries[cCopy.Path] = cCopy
	}
	return nil
}

// OSProvider adapts the local operating system filesystem to Provider (read + mkdir).
type OSProvider struct {
	AllowMutations bool
}

func (p OSProvider) List(dir string) ([]Entry, error) {
	clean := filepath.Clean(dir)
	list, err := os.ReadDir(clean)
	if err != nil {
		return nil, err
	}
	out := make([]Entry, 0, len(list))
	for _, de := range list {
		info, err := de.Info()
		if err != nil {
			continue
		}
		full := filepath.ToSlash(filepath.Join(clean, de.Name()))
		out = append(out, Entry{
			Name:        de.Name(),
			Path:        full,
			IsDir:       de.IsDir(),
			Size:        info.Size(),
			ModTime:     info.ModTime(),
			Permissions: info.Mode().String(),
			Kind:        classifyFileKind(de.Name(), de.IsDir()),
		})
	}
	return out, nil
}

func (p OSProvider) Mkdir(dir, name string) error {
	if !p.AllowMutations {
		return errors.New("mutations disabled on OSProvider")
	}
	return os.MkdirAll(filepath.Join(dir, filepath.Base(name)), 0o755)
}

func (p OSProvider) Delete(targetPath string) error {
	if !p.AllowMutations {
		return errors.New("mutations disabled on OSProvider")
	}
	return os.Remove(targetPath)
}

func (p OSProvider) Copy(_, _ string) error {
	return errors.New("cross-path OS copy not enabled by default")
}

// PathSegment represents one clickable directory crumb in a path bar.
type PathSegment struct {
	Label string
	Path  string
}

// SplitPathSegments decomposes a slash-separated virtual path into clickable breadcrumb segments.
func SplitPathSegments(dir string) []PathSegment {
	clean := cleanVPath(dir)
	segs := []PathSegment{{Label: "/", Path: "/"}}
	if clean == "/" {
		return segs
	}
	parts := strings.Split(strings.TrimPrefix(clean, "/"), "/")
	acc := ""
	for _, p := range parts {
		if p == "" {
			continue
		}
		acc += "/" + p
		segs = append(segs, PathSegment{Label: p, Path: acc})
	}
	return segs
}

// FormatSize formats a byte count into a compact human-readable string (`0 B`, `4.2 KB`, `18.5 MB`, `2.1 GB`).
func FormatSize(bytes int64) string {
	if bytes < 1024 {
		return fmt.Sprintf("%d B", bytes)
	}
	const unit = 1024.0
	if bytes < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(bytes)/unit)
	}
	if bytes < 1024*1024*1024 {
		return fmt.Sprintf("%.1f MB", float64(bytes)/(unit*unit))
	}
	return fmt.Sprintf("%.2f GB", float64(bytes)/(unit*unit*unit))
}

func cleanVPath(p string) string {
	trimmed := strings.TrimSpace(strings.ReplaceAll(p, "\\", "/"))
	if trimmed == "" {
		return "/"
	}
	if !strings.HasPrefix(trimmed, "/") {
		trimmed = "/" + trimmed
	}
	return path.Clean(trimmed)
}

func classifyFileKind(name string, isDir bool) string {
	if isDir {
		return "Folder"
	}
	ext := strings.ToLower(path.Ext(name))
	switch ext {
	case ".go", ".rs", ".py", ".ts", ".js", ".c", ".h":
		return "Source"
	case ".md", ".txt", ".rst":
		return "Document"
	case ".json", ".toml", ".yaml", ".yml", ".xml":
		return "Config"
	case ".png", ".jpg", ".jpeg", ".svg", ".webp":
		return "Image"
	case ".tar", ".gz", ".zip", ".zst":
		return "Archive"
	case ".bin", ".exe", ".wasm", ".pcap":
		return "Binary"
	default:
		if strings.HasPrefix(name, ".") {
			return "Dotfile"
		}
		return "File"
	}
}

type draggedEntryPayload struct {
	PaneID string
	Path   string
	Name   string
}

// State holds reactive navigation, filter, sort, and selection signals for one Explorer pane.
type State struct {
	ID            string
	Provider      Provider
	CurrentDir    *ui.Signal[string]
	SelectedPath  *ui.Signal[string]
	SearchQuery   *ui.Signal[string]
	Mode          *ui.Signal[ViewMode]
	SortBy        *ui.Signal[string] // "name", "size", "modified", "kind"
	SortDesc      *ui.Signal[bool]
	ShowHidden    *ui.Signal[bool]
	NewFolderOpen *ui.Signal[bool]
	NewFolderName *ui.Signal[string]
	StatusMsg     *ui.Signal[string]
	Revision      *ui.Signal[uint64]

	history       []string
	historyIdx    int
	lastClickPath string
	lastClickAt   time.Time
}

// NewState creates a new Explorer State backed by provider starting at initialDir.
func NewState(id string, provider Provider, initialDir string) *State {
	if provider == nil {
		provider = SampleMemoryProvider()
	}
	start := cleanVPath(initialDir)
	return &State{
		ID:            id,
		Provider:      provider,
		CurrentDir:    ui.NewSignal(start),
		SelectedPath:  ui.NewSignal(""),
		SearchQuery:   ui.NewSignal(""),
		Mode:          ui.NewSignal(ModeList),
		SortBy:        ui.NewSignal("name"),
		SortDesc:      ui.NewSignal(false),
		ShowHidden:    ui.NewSignal(false),
		NewFolderOpen: ui.NewSignal(false),
		NewFolderName: ui.NewSignal(""),
		StatusMsg:     ui.NewSignal(""),
		Revision:      ui.NewSignal(uint64(1)),
		history:       []string{start},
		historyIdx:    0,
	}
}

func (st *State) bump() {
	if st != nil {
		st.Revision.Set(st.Revision.Peek() + 1)
	}
}

// Navigate enters dir and appends it to the Back/Forward history stack.
func (st *State) Navigate(dir string) {
	if st == nil {
		return
	}
	target := cleanVPath(dir)
	if target == st.CurrentDir.Peek() {
		return
	}
	if st.historyIdx+1 < len(st.history) {
		st.history = st.history[:st.historyIdx+1]
	}
	st.history = append(st.history, target)
	st.historyIdx = len(st.history) - 1
	st.CurrentDir.Set(target)
	st.SelectedPath.Set("")
	st.bump()
}

// CanGoBack reports whether Back history is available.
func (st *State) CanGoBack() bool {
	return st != nil && st.historyIdx > 0
}

// CanGoForward reports whether Forward history is available.
func (st *State) CanGoForward() bool {
	return st != nil && st.historyIdx+1 < len(st.history)
}

// GoBack navigates to the previous directory in history.
func (st *State) GoBack() bool {
	if !st.CanGoBack() {
		return false
	}
	st.historyIdx--
	st.CurrentDir.Set(st.history[st.historyIdx])
	st.SelectedPath.Set("")
	st.bump()
	return true
}

// GoForward navigates to the next directory in history.
func (st *State) GoForward() bool {
	if !st.CanGoForward() {
		return false
	}
	st.historyIdx++
	st.CurrentDir.Set(st.history[st.historyIdx])
	st.SelectedPath.Set("")
	st.bump()
	return true
}

// CanGoUp reports whether a parent directory exists above CurrentDir.
func (st *State) CanGoUp() bool {
	return st != nil && st.CurrentDir.Peek() != "/"
}

// ClearSelection clears SelectedPath cleanly (UI1-4).
func (st *State) ClearSelection() {
	if st != nil && st.SelectedPath != nil {
		st.SelectedPath.Set("")
	}
}

// GoUp navigates to the parent directory when not at "/".
func (st *State) GoUp() bool {
	if st == nil {
		return false
	}
	cur := st.CurrentDir.Peek()
	if cur == "/" {
		return false
	}
	st.Navigate(path.Dir(cur))
	return true
}

// CreateFolder creates a subfolder inside CurrentDir via Provider.Mkdir.
func (st *State) CreateFolder(name string) error {
	if st == nil || st.Provider == nil {
		return errors.New("nil explorer state")
	}
	if err := st.Provider.Mkdir(st.CurrentDir.Peek(), name); err != nil {
		st.StatusMsg.Set("Error: " + err.Error())
		return err
	}
	st.NewFolderName.Set("")
	st.NewFolderOpen.Set(false)
	st.StatusMsg.Set("Created folder " + strings.TrimSpace(name))
	st.bump()
	return nil
}

// DeleteSelected deletes SelectedPath via Provider.Delete.
func (st *State) DeleteSelected() error {
	if st == nil || st.Provider == nil {
		return errors.New("nil explorer state")
	}
	sel := st.SelectedPath.Peek()
	if sel == "" {
		return errors.New("no item selected")
	}
	if err := st.Provider.Delete(sel); err != nil {
		st.StatusMsg.Set("Error: " + err.Error())
		return err
	}
	st.SelectedPath.Set("")
	st.StatusMsg.Set("Deleted " + path.Base(sel))
	st.bump()
	return nil
}

// VisibleEntries lists, filters, and sorts entries in CurrentDir (directories always sorted first).
func (st *State) VisibleEntries() ([]Entry, error) {
	if st == nil || st.Provider == nil {
		return nil, nil
	}
	raw, err := st.Provider.List(st.CurrentDir.Peek())
	if err != nil {
		return nil, err
	}
	showHidden := st.ShowHidden.Peek()
	q := strings.ToLower(strings.TrimSpace(st.SearchQuery.Peek()))
	filtered := make([]Entry, 0, len(raw))
	for _, e := range raw {
		if !showHidden && strings.HasPrefix(e.Name, ".") {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(e.Name+" "+e.Kind), q) {
			continue
		}
		filtered = append(filtered, e)
	}
	sortCol := st.SortBy.Peek()
	desc := st.SortDesc.Peek()
	sort.SliceStable(filtered, func(i, j int) bool {
		a, b := filtered[i], filtered[j]
		if a.IsDir != b.IsDir {
			return a.IsDir
		}
		var cmp int
		switch sortCol {
		case "size":
			switch {
			case a.Size < b.Size:
				cmp = -1
			case a.Size > b.Size:
				cmp = 1
			}
		case "perms":
			cmp = strings.Compare(a.Permissions, b.Permissions)
		case "modified":
			switch {
			case a.ModTime.Before(b.ModTime):
				cmp = -1
			case a.ModTime.After(b.ModTime):
				cmp = 1
			}
		case "kind":
			cmp = strings.Compare(strings.ToLower(a.Kind), strings.ToLower(b.Kind))
		}
		if cmp == 0 {
			cmp = strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
		}
		if desc {
			return cmp > 0
		}
		return cmp < 0
	})
	return filtered, nil
}

// Options customizes a single Explorer pane rendered via Render.
type Options struct {
	Title      string
	OnOpenFile func(entry Entry)
	OnSelect   func(entry Entry)
	OnDropFrom func(srcPaneID, srcPath, dstDir string)
	// OnDeleteRequest optionally intercepts Delete clicks so hosts can show a confirmation dialog or undo toast (UI2-1/UI2-4).
	OnDeleteRequest func(entry Entry)
}

type gridRowChunk struct {
	Index int
	Items []Entry
}

func expTextField(sig *ui.Signal[string], placeholder string, onSubmit, onEscape func(), boxAttrs ...s.Attr) {
	var inp *ui.TextInputElement
	row := ui.Row().
		OnClick(func() {
			if inp != nil {
				inp.Focus()
			}
		}).
		Style(
			s.Height(22),
			s.Padding(0, 6),
			rad(4),
			s.Align(s.Center),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Hover(s.BorderColor(s.Palette.BorderStrong)),
			s.FocusWithin(s.BorderColor(s.Palette.Accent)),
			s.Cursor(s.CursorText),
		)
	if len(boxAttrs) > 0 {
		row.Style(boxAttrs...)
	}
	row.Children(func() {
		inp = ui.TextInputBase(sig).Placeholder(placeholder)
		if onSubmit != nil {
			inp.OnSubmit(onSubmit)
		}
		if onEscape != nil {
			inp.OnTextKey(func(tk ui.TextKey) bool {
				if tk.Key == ui.KeyEscape && tk.Mods == 0 {
					onEscape()
					return true
				}
				return false
			})
		}
		inp.Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.MinHeight(0),
			s.FontSize(10.5),
			s.TextColor(s.Palette.Text),
			s.Overflow(s.Clip),
		)
		inp.FocusRing(false)
	})
}

// Render mounts a single-pane interactive File Explorer backed by ui.List virtualization
// for both List and Grid modes, supporting 10,000+ file directories smoothly.
func Render(st *State, opts Options) ui.Element {
	if st == nil {
		st = NewState("primary", SampleMemoryProvider(), "/workspace")
	}

	type entriesSnapshot struct {
		list []Entry
		err  error
	}
	entriesMemo := ui.NewMemoFunc(func() entriesSnapshot {
		_ = st.Revision.Get()
		_ = st.CurrentDir.Get()
		_ = st.SearchQuery.Get()
		_ = st.ShowHidden.Get()
		_ = st.SortBy.Get()
		_ = st.SortDesc.Get()
		items, err := st.VisibleEntries()
		return entriesSnapshot{list: items, err: err}
	}, nil)

	gridColsSig := ui.NewSignal(4)

	paneBox := ui.Column().
		Label("explorer-pane:"+st.ID).
		OnDrop(func(d draggedEntryPayload, _ ui.Point) {
			if d.Path == "" || d.PaneID == st.ID {
				return
			}
			if opts.OnDropFrom != nil {
				opts.OnDropFrom(d.PaneID, d.Path, st.CurrentDir.Peek())
			} else if err := st.Provider.Copy(d.Path, st.CurrentDir.Peek()); err == nil {
				st.StatusMsg.Set("Copied " + d.Name + " -> " + st.CurrentDir.Peek())
				st.bump()
			}
		}).
		Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Grow(1),
			s.MinWidth(0),
			s.MinHeight(0),
			rad(8),
			s.Overflow(s.Clip),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
		)

	activateEntry := func(e Entry) {
		if e.IsDir {
			st.Navigate(e.Path)
		} else if opts.OnOpenFile != nil {
			opts.OnOpenFile(e)
		}
	}

	paneBox.Children(func() {
		// Row 1: Pane Title + Back/Forward/Up + Filter + List/Grid + Hidden + New Folder
		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(32),
			s.Padding(0, 8),
			s.Gap(5),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Background(s.Palette.Background),
			s.Shrink(0),
		).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(3), s.MinWidth(0)).Children(func() {
				if opts.Title != "" {
					ui.Text(opts.Title).Style(
						s.FontSize(10.5), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent),
						s.Padding(0, 4, 0, 2), s.SingleLine(true), s.Shrink(0),
					)
				}
				ui.Dynamic(func() {
					_ = st.Revision.Get()
					_ = st.CurrentDir.Get()
					expIconBtnState(svgArrowLeft, st.ID+"-back", st.CanGoBack(), "No previous directory", func() { st.GoBack() })
					expIconBtnState(svgArrowRight, st.ID+"-forward", st.CanGoForward(), "No forward history", func() { st.GoForward() })
					expIconBtnState(svgArrowUp, st.ID+"-up", st.CanGoUp(), "Already at root directory", func() { st.GoUp() })
				})
			})

			ui.Row().Style(s.Align(s.Center), s.Gap(4), s.Shrink(0)).Children(func() {
				expTextField(st.SearchQuery, "Filter...", nil, func() {
					st.SearchQuery.Set("")
				}, s.Width(98))
				ui.Dynamic(func() {
					mode := st.Mode.Get()
					expPillBtn("List", st.ID+"-mode-list", mode == ModeList, func() { st.Mode.Set(ModeList) })
					expPillBtn("Grid", st.ID+"-mode-grid", mode == ModeGrid, func() { st.Mode.Set(ModeGrid) })
				})
				ui.Dynamic(func() {
					hid := st.ShowHidden.Get()
					expPillBtn(".*", st.ID+"-hidden", hid, func() {
						st.ShowHidden.Set(!st.ShowHidden.Peek())
						st.bump()
					})
				})
				expPillBtn("+ Folder", st.ID+"-new-folder", false, func() {
					st.NewFolderOpen.Set(!st.NewFolderOpen.Peek())
				})
			})
		})

		// Row 2: Dedicated full-width clickable path breadcrumb bar
		ui.Dynamic(func() {
			_ = st.Revision.Get()
			segs := SplitPathSegments(st.CurrentDir.Get())
			ui.Row().Style(
				s.Width(s.Fill),
				s.Height(24),
				s.Padding(0, 8),
				s.Align(s.Center),
				s.Gap(2),
				s.Background(s.Palette.Background),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(s.Palette.Border),
				s.Overflow(s.Clip),
				s.Shrink(0),
			).Children(func() {
				ui.Icon(svgFolder).Style(s.Width(11), s.Height(11), s.TextColor(s.Palette.Accent), s.Shrink(0))
				for idx, seg := range segs {
					sg := seg
					if idx > 0 {
						ui.Text("/").Style(s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.TextMuted))
					}
					lbl := sg.Label
					if idx == 0 {
						lbl = "root"
					}
					ui.ButtonBase().
						Label(st.ID+"-crumb:"+sg.Path).
						OnClick(func() { st.Navigate(sg.Path) }).
						Style(
							s.Padding(1, 4), rad(3),
							s.Hover(s.Background(s.Palette.SurfaceHover)),
							s.Cursor(s.CursorPointer),
						).
						Children(func() {
							col := s.Palette.TextMuted
							fw := s.Regular
							if idx == len(segs)-1 {
								col = s.Palette.Text
								fw = s.Semibold
							}
							ui.Text(lbl).Style(s.Font("monospace"), s.FontSize(10), s.FontWeight(fw), s.TextColor(col), s.SingleLine(true))
						})
				}
			})
		})

		// Optional inline New Folder bar
		ui.Show(st.NewFolderOpen.Get, func() {
			ui.Row().Style(
				s.Width(s.Fill), s.Height(32), s.Padding(0, 8), s.Gap(6), s.Align(s.Center),
				s.Background(s.Palette.SurfaceHover),
				s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
				s.Shrink(0),
			).Children(func() {
				ui.Text("New Folder:").Style(s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
				expTextField(
					st.NewFolderName,
					"folder-name",
					func() { _ = st.CreateFolder(st.NewFolderName.Peek()) },
					func() { st.NewFolderOpen.Set(false) },
					s.Grow(1), s.Height(23), s.Background(s.Palette.Background),
				)
				expPillBtn("Create", st.ID+"-create-folder-confirm", true, func() {
					_ = st.CreateFolder(st.NewFolderName.Peek())
				})
				expPillBtn("Cancel", st.ID+"-create-folder-cancel", false, func() {
					st.NewFolderOpen.Set(false)
				})
			})
		})

		// Main directory entries viewport (Virtualized List or Virtualized Grid)
		ui.Column().Style(s.Width(s.Fill), s.Height(0), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Show(func() bool { return st.Mode.Get() == ModeList }, func() {
				// Stably mounted Sortable Table Header
				ui.Row().Style(
					s.Width(s.Fill), s.Height(26), s.Padding(0, 10), s.Gap(8), s.Align(s.Center),
					s.Background(s.Palette.Background.Alpha(0.6)),
					s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
					s.Shrink(0),
				).Children(func() {
					sortHdr := func(title, col string, width float32, grow bool) {
						b := ui.ButtonBase().
							Label(st.ID+"-sort:"+col).
							OnClick(func() {
								if st.SortBy.Peek() == col {
									st.SortDesc.Set(!st.SortDesc.Peek())
								} else {
									st.SortBy.Set(col)
									st.SortDesc.Set(false)
								}
							}).
							Style(s.Align(s.Center), s.Cursor(s.CursorPointer))
						if grow {
							b.Style(s.Grow(1), s.MinWidth(0))
						} else {
							b.Style(s.Width(width), s.Shrink(0))
						}
						b.Children(func() {
							ui.Text(func() string {
								arrow := ""
								if st.SortBy.Get() == col {
									if st.SortDesc.Get() {
										arrow = " v"
									} else {
										arrow = " ^"
									}
								}
								return title + arrow
							}).Style(
								s.FontSize(10),
								s.FontWeight(s.Bold),
								s.Dynamic(func() s.Attr {
									if st.SortBy.Get() == col {
										return s.TextColor(s.Palette.Accent)
									}
									return s.TextColor(s.Palette.TextMuted)
								}),
								s.SingleLine(true),
							)
						})
					}
					sortHdr("Name", "name", 0, true)
					sortHdr("Kind", "kind", 68, false)
					sortHdr("Size", "size", 68, false)
					sortHdr("Perms", "perms", 78, false)
				})
			})

			ui.Dynamic(func() {
				snap := entriesMemo.Get()
				if snap.err != nil {
					ui.Text("Error: "+snap.err.Error()).Style(s.FontSize(11), s.TextColor(s.Hex("#f43f5e")), s.Padding(12))
					return
				}
				if len(snap.list) == 0 {
					ui.Text("Empty folder.").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Padding(14))
					return
				}
			})

			ui.Show(func() bool {
				snap := entriesMemo.Get()
				return snap.err == nil && len(snap.list) > 0 && st.Mode.Get() == ModeList
			}, func() {
				ui.List(
					func() []Entry { return entriesMemo.Get().list },
					func(e Entry) string { return e.Path },
					func(e Entry, r ui.ListRow) {
						ri := r.Index()
						ic := svgFile
						icCol := s.Palette.TextMuted
						if e.IsDir {
							ic = svgFolder
							icCol = s.Palette.Accent
						}
						szTxt := FormatSize(e.Size)
						if e.IsDir {
							szTxt = "--"
						}
						ui.Row().
							Label(st.ID+"-item:"+e.Name).
							Drag(draggedEntryPayload{PaneID: st.ID, Path: e.Path, Name: e.Name}).
							OnClick(func() {
								now := time.Now()
								dbl := st.lastClickPath == e.Path && now.Sub(st.lastClickAt) <= 450*time.Millisecond
								st.lastClickPath = e.Path
								st.lastClickAt = now
								st.SelectedPath.Set(e.Path)
								if opts.OnSelect != nil {
									opts.OnSelect(e)
								}
								if dbl {
									st.lastClickPath = ""
									activateEntry(e)
								}
							}).
							Style(
								s.Width(s.Fill), s.Height(28), s.Padding(0, 10), s.Gap(8),
								s.Align(s.Center),
								s.Dynamic(func() s.Attr {
									if st.SelectedPath.Get() == e.Path {
										return s.Background(s.Palette.Accent.Alpha(0.16))
									}
									if ri%2 == 1 {
										return s.Background(s.Palette.Background.Alpha(0.35))
									}
									return s.Background(s.Color{})
								}),
								s.Hover(s.Background(s.Palette.SurfaceHover)),
								s.Cursor(s.CursorPointer),
							).
							Children(func() {
								ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(7)).Children(func() {
									ui.Icon(ic).Style(s.Width(13), s.Height(13), s.TextColor(icCol), s.Shrink(0))
									fw := s.Regular
									if e.IsDir {
										fw = s.Semibold
									}
									ui.Text(e.Name).Style(s.FontSize(11), s.FontWeight(fw), s.TextColor(s.Palette.Text), s.SingleLine(true), s.Overflow(s.Clip))
								})
								ui.Text(e.Kind).Style(s.Width(68), s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Shrink(0))
								ui.Text(szTxt).Style(s.Width(68), s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Shrink(0))
								ui.Text(e.Permissions).Style(s.Width(78), s.Font("monospace"), s.FontSize(9.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Shrink(0))
							})
					},
				).
					RowHeight(28).
					Style(s.Width(s.Fill), s.Height(0), s.Grow(1), s.MinHeight(0))
			})

			ui.Show(func() bool {
				snap := entriesMemo.Get()
				return snap.err == nil && len(snap.list) > 0 && st.Mode.Get() == ModeGrid
			}, func() {
				gridList := ui.List(
					func() []gridRowChunk {
						items := entriesMemo.Get().list
						cols := max(1, gridColsSig.Get())
						rows := make([]gridRowChunk, 0, (len(items)+cols-1)/cols)
						for i := 0; i < len(items); i += cols {
							end := min(len(items), i+cols)
							rows = append(rows, gridRowChunk{Index: len(rows), Items: items[i:end]})
						}
						return rows
					},
					func(c gridRowChunk) int { return c.Index },
					func(c gridRowChunk, _ ui.ListRow) {
						ui.Row().Style(s.Width(s.Fill), s.Height(78), s.Padding(4, 10), s.Gap(8), s.Align(s.Center)).Children(func() {
							for _, item := range c.Items {
								e := item
								ic := svgFile
								icCol := s.Palette.TextMuted
								if e.IsDir {
									ic = svgFolder
									icCol = s.Palette.Accent
								}
								ui.Column().
									Label(st.ID+"-item:"+e.Name).
									Drag(draggedEntryPayload{PaneID: st.ID, Path: e.Path, Name: e.Name}).
									OnClick(func() {
										now := time.Now()
										dbl := st.lastClickPath == e.Path && now.Sub(st.lastClickAt) <= 450*time.Millisecond
										st.lastClickPath = e.Path
										st.lastClickAt = now
										st.SelectedPath.Set(e.Path)
										if opts.OnSelect != nil {
											opts.OnSelect(e)
										}
										if dbl {
											st.lastClickPath = ""
											activateEntry(e)
										}
									}).
									Style(
										s.Width(96), s.Height(68), s.Padding(7, 6), s.Gap(3), rad(6),
										s.Align(s.Center), s.Justify(s.Center), s.BorderWidth(1),
										s.Dynamic(func() s.Attr {
											if st.SelectedPath.Get() == e.Path {
												return s.Of(s.Background(s.Palette.Accent.Alpha(0.15)), s.BorderColor(s.Palette.Accent))
											}
											return s.Of(s.Background(s.Palette.Background), s.BorderColor(s.Palette.Border))
										}),
										s.Hover(s.BorderColor(s.Palette.Accent)),
										s.Cursor(s.CursorPointer),
										s.Shrink(0),
									).
									Children(func() {
										ui.Icon(ic).Style(s.Width(20), s.Height(20), s.TextColor(icCol))
										ui.Text(e.Name).Style(
											s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text),
											s.SingleLine(true), s.Overflow(s.Clip), s.TextAlign(s.Center), s.Width(s.Fill),
										)
										szTxt := FormatSize(e.Size)
										if e.IsDir {
											szTxt = "Folder"
										}
										ui.Text(szTxt).Style(s.Font("monospace"), s.FontSize(9), s.TextColor(s.Palette.TextMuted))
									})
							}
						})
					},
				).
					RowHeight(78).
					OnWidth(func(w float32) {
						cols := max(1, int((w-20)/104))
						if cols != gridColsSig.Peek() {
							gridColsSig.Set(cols)
						}
					}).
					Style(s.Width(s.Fill), s.Height(0), s.Grow(1), s.MinHeight(0))
				_ = gridList
			})
		})

		// Footer status bar
		ui.Row().Style(
			s.Width(s.Fill), s.Height(25), s.Padding(0, 10),
			s.Align(s.Center), s.Justify(s.SpaceBetween),
			s.Background(s.Palette.Background),
			s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border),
			s.Shrink(0),
		).Children(func() {
			ui.Text(func() string {
				list := entriesMemo.Get().list
				msg := fmt.Sprintf("%d items", len(list))
				if status := st.StatusMsg.Get(); status != "" {
					msg += " · " + status
				}
				return msg
			}).Style(s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))

			confirmDelPath := ui.NewSignal("")
			ui.Dynamic(func() {
				sel := st.SelectedPath.Get()
				if sel == "" {
					return
				}
				visList := entriesMemo.Get().list
				var selEntry Entry
				found := false
				for _, e := range visList {
					if e.Path == sel {
						selEntry = e
						found = true
						break
					}
				}
				if !found {
					ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
						ui.Text("Selection hidden by filter").Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
						expPillBtn("Clear", st.ID+"-clear-selected", false, func() {
							confirmDelPath.Set("")
							st.ClearSelection()
						})
					})
					return
				}
				ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
					if confirmDelPath.Get() == sel {
						ui.Text("Delete "+selEntry.Name+"?").Style(s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(s.Hex("#ef4444")))
						expPillBtn("Cancel", st.ID+"-delete-cancel", false, func() {
							confirmDelPath.Set("")
						})
						expPillBtn("Confirm Delete", st.ID+"-delete-confirm", true, func() {
							confirmDelPath.Set("")
							_ = st.DeleteSelected()
						})
						return
					}
					expPillBtn("Open", st.ID+"-open-selected", true, func() {
						activateEntry(selEntry)
					})
					expPillBtn("Delete", st.ID+"-delete-selected", false, func() {
						if opts.OnDeleteRequest != nil {
							opts.OnDeleteRequest(selEntry)
						} else {
							confirmDelPath.Set(sel)
						}
					})
				})
			})
		})
	})

	return paneBox
}

// DualPaneOptions configures a Commander-style dual-pane file workspace.
type DualPaneOptions struct {
	LeftTitle  string
	RightTitle string
	OnTransfer func(srcPath, dstDir string)
	OnOpenFile func(entry Entry)
}

// RenderDualPane mounts two synchronized side-by-side Explorer panes supporting
// drag-and-drop and 1-click directional file transfer (`Copy ->` / `<- Copy`).
func RenderDualPane(left, right *State, opts DualPaneOptions) ui.Element {
	if left == nil {
		mp := SampleMemoryProvider()
		left = NewState("left", mp, "/workspace/src")
		right = NewState("right", mp, "/releases/v0.4.0")
	}
	leftTitle := opts.LeftTitle
	if leftTitle == "" {
		leftTitle = "LOCAL"
	}
	rightTitle := opts.RightTitle
	if rightTitle == "" {
		rightTitle = "STAGING"
	}

	transfer := func(from, to *State) {
		sel := from.SelectedPath.Peek()
		if sel == "" {
			from.StatusMsg.Set("Select an item to copy")
			return
		}
		if err := to.Provider.Copy(sel, to.CurrentDir.Peek()); err == nil {
			to.StatusMsg.Set("Received " + path.Base(sel))
			to.bump()
			if opts.OnTransfer != nil {
				opts.OnTransfer(sel, to.CurrentDir.Peek())
			}
		} else {
			from.StatusMsg.Set("Copy failed: " + err.Error())
		}
	}

	return ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(0), s.Grow(1), s.Gap(8), s.MinHeight(0)).Children(func() {
			Render(left, Options{
				Title:      leftTitle,
				OnOpenFile: opts.OnOpenFile,
				OnDropFrom: func(_, srcPath, dstDir string) {
					if err := left.Provider.Copy(srcPath, dstDir); err == nil {
						left.StatusMsg.Set("Copied " + path.Base(srcPath))
						left.bump()
						if opts.OnTransfer != nil {
							opts.OnTransfer(srcPath, dstDir)
						}
					}
				},
			})

			ui.Column().Style(
				s.Width(68), s.Shrink(0), s.Height(s.Fill),
				s.Justify(s.Center), s.Align(s.Center), s.Gap(6),
			).Children(func() {
				expPillBtn("Copy ->", "dual-copy-right", true, func() { transfer(left, right) })
				expPillBtn("<- Copy", "dual-copy-left", false, func() { transfer(right, left) })
			})

			Render(right, Options{
				Title:      rightTitle,
				OnOpenFile: opts.OnOpenFile,
				OnDropFrom: func(_, srcPath, dstDir string) {
					if err := right.Provider.Copy(srcPath, dstDir); err == nil {
						right.StatusMsg.Set("Copied " + path.Base(srcPath))
						right.bump()
						if opts.OnTransfer != nil {
							opts.OnTransfer(srcPath, dstDir)
						}
					}
				},
			})
		})
	})
}

func expIconBtnState(ic *ui.SVG, label string, enabled bool, disabledReason string, onClick func()) {
	btn := ui.ButtonBase().
		Label(label).
		Disabled(!enabled).
		Style(
			s.Width(24), s.Height(24), rad(4),
			s.Align(s.Center), s.Justify(s.Center),
			s.TextColor(s.Palette.TextMuted),
			s.Shrink(0),
		)
	if enabled {
		btn.OnClick(onClick).
			Style(s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)), s.Cursor(s.CursorPointer))
	} else {
		btn.Style(s.Opacity(0.42), s.Cursor(s.CursorNotAllowed))
		if disabledReason != "" {
			btn.Tooltip(disabledReason)
		}
	}
	btn.Children(func() {
		ui.Icon(ic).Style(s.Width(11), s.Height(11))
	})
}

func expPillBtn(text, label string, active bool, onClick func()) {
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
			s.Height(22), s.Padding(0, 7), rad(4),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(bg), s.BorderWidth(1), s.BorderColor(bd),
			s.Hover(s.BorderColor(s.Palette.Accent), s.TextColor(s.Palette.Text)),
			s.Cursor(s.CursorPointer), s.Shrink(0),
		).
		Children(func() {
			ui.Text(text).Style(s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(fg), s.SingleLine(true))
		})
}

// SampleMemoryProvider builds a realistic multi-folder virtual filesystem for demos and tests.
func SampleMemoryProvider() *MemoryProvider {
	mp := NewMemoryProvider()
	base := time.Date(2026, 12, 28, 8, 15, 0, 0, time.UTC)
	mp.Put("/workspace/src/main.go", false, 19840, base, "-rw-r--r--")
	mp.Put("/workspace/src/router.go", false, 14210, base.Add(-15*time.Minute), "-rw-r--r--")
	mp.Put("/workspace/src/topology.svg", false, 28450, base.Add(-30*time.Minute), "-rw-r--r--")
	mp.Put("/workspace/src/config.toml", false, 3120, base.Add(-2*time.Hour), "-rw-r--r--")
	mp.Put("/workspace/src/.env.example", false, 640, base.Add(-4*time.Hour), "-rw-------")
	mp.Put("/workspace/src/docs", true, 0, base, "drwxr-xr-x")
	mp.Put("/workspace/src/docs/architecture.md", false, 12480, base, "-rw-r--r--")
	mp.Put("/workspace/src/docs/changelog.md", false, 8920, base, "-rw-r--r--")
	mp.Put("/releases/v0.4.0/nothing-linux-amd64.tar.gz", false, 18452000, base, "-rw-r--r--")
	mp.Put("/releases/v0.4.0/nothing-darwin-arm64.tar.gz", false, 17890000, base, "-rw-r--r--")
	mp.Put("/releases/v0.4.0/nothing-windows-amd64.zip", false, 19120000, base, "-rw-r--r--")
	mp.Put("/releases/v0.4.0/checksums.txt", false, 1024, base, "-rw-r--r--")
	return mp
}
