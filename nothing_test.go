// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package nothing_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/scriptk1d/nothing"
	"github.com/scriptk1d/nothing/button"
	"github.com/scriptk1d/nothing/card"
	"github.com/scriptk1d/nothing/code"
	"github.com/scriptk1d/nothing/desktop"
	"github.com/scriptk1d/nothing/form"
	"github.com/scriptk1d/nothing/input"
	"github.com/scriptk1d/nothing/keymap"
	"github.com/scriptk1d/nothing/loading"
	"github.com/scriptk1d/nothing/palette"
	s "github.com/scriptk1d/nothing/style"
	"github.com/scriptk1d/nothing/theme"
	"github.com/scriptk1d/nothing/transfer"
	"github.com/scriptk1d/nothing/ui"
	"github.com/scriptk1d/nothing/window"
	"github.com/scriptk1d/nothing/zoom"
)

// AtomicPackages enumerates all 37 standalone atomic packages in nothing.
// None of these packages may import any other github.com/scriptk1d/nothing/* package.
var AtomicPackages = []string{
	"autostart",
	"badge",
	"button",
	"card",
	"chart",
	"code",
	"colorpicker",
	"conflict",
	"datetime",
	"desktop",
	"dialog",
	"explorer",
	"feedback",
	"form",
	"hexview",
	"icons",
	"input",
	"inspector",
	"kanban",
	"keymap",
	"layout",
	"loading",
	"lockscreen",
	"markdown",
	"palette",
	"panel",
	"style",
	"table",
	"theme",
	"topology",
	"transfer",
	"tree",
	"ui",
	"updater",
	"window",
	"workbench",
	"zoom",
}

func TestAtomicPackagesZeroSiblingCoupling(t *testing.T) {
	if len(AtomicPackages) != 37 {
		t.Fatalf("expected 37 atomic packages, got %d", len(AtomicPackages))
	}
	fset := token.NewFileSet()
	for _, pkgDir := range AtomicPackages {
		entries, err := os.ReadDir(pkgDir)
		if err != nil {
			t.Fatalf("failed to read atomic package dir %q: %v", pkgDir, err)
		}
		goFiles := 0
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
				continue
			}
			goFiles++
			fullPath := filepath.Join(pkgDir, entry.Name())
			f, err := parser.ParseFile(fset, fullPath, nil, parser.ImportsOnly)
			if err != nil {
				t.Fatalf("failed to parse imports of %s: %v", fullPath, err)
			}
			for _, imp := range f.Imports {
				impPath := strings.Trim(imp.Path.Value, `"`)
				if impPath == "github.com/scriptk1d/nothing" || strings.HasPrefix(impPath, "github.com/scriptk1d/nothing/") {
					t.Errorf("atomic package %q file %s must have zero sibling coupling, but imports %q",
						pkgDir, fullPath, impPath)
				}
			}
		}
		if goFiles == 0 {
			t.Fatalf("atomic package %q contains 0 Go files", pkgDir)
		}
	}
}

func TestNothingOnlyEndToEndInteroperability(t *testing.T) {
	// Verify downstream applications can build complete views, dialogs, editors,
	// diffs, command palettes, and window configs importing ONLY github.com/scriptk1d/nothing/*.
	tm := theme.NewManager("Catppuccin Mocha")
	zc := zoom.New(100)
	enabled := ui.NewSignal(true)
	buf := code.NewBuffer("{\"ok\": true}\n")
	buf.SetLanguage(code.LanguageFor("payload.json"))
	edSt := &code.State{Buffer: buf, Theme: &code.Theme{Transparent: true}}
	diffSt := &code.DiffState{
		Old:    code.NewBuffer("a\n"),
		New:    code.NewBuffer("b\n"),
		Layout: code.DiffSplit,
	}
	palCtrl := palette.NewController()
	pageOpts := zoom.BuildPageOptions(false)
	winOpts := desktop.WindowOptions{
		Title: "Nothing SDK Test",
		Width: 800,
		Page:  pageOpts,
	}
	if winOpts.Width != 800 {
		t.Fatalf("unexpected winOpts width: %d", winOpts.Width)
	}

	tester := ui.NewTester(func() {
		nothing.BindThemeAndZoom(tm, zc)
		palette.Mount(palCtrl, func() []palette.Entry {
			return []palette.Entry{
				{
					ID:       "toggle",
					Title:    "Toggle Switch",
					Shortcut: palette.Shortcut{Mods: ui.Cmd, Key: ui.KeyK},
					OnSelect: func() { enabled.Set(!enabled.Peek()) },
				},
			}
		}, nil)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
			card.Card(func() {
				input.Switch(enabled, "Enable Feature", nil)
				button.Primary("Flip", func() { enabled.Set(!enabled.Peek()) })
			})
			code.View(edSt).Style(s.Width(s.Fill), s.Height(80))
			code.DiffView(diffSt).Style(s.Width(s.Fill), s.Height(80))
		})
	}, 720, 480)
	defer tester.Close()

	if err := tester.Click("Flip"); err != nil {
		t.Fatalf("Flip button click failed: %v", err)
	}
	if enabled.Peek() {
		t.Fatal("expected enabled signal toggled to false")
	}
}

func TestFacadeConstructorsAndDecoupledPaletteAdapter(t *testing.T) {
	if nothing.Version != "v0.8.0" {
		t.Fatalf("expected nothing.Version v0.8.0, got %q", nothing.Version)
	}
	if len(loading.All()) != 12 {
		t.Fatalf("expected 12 loading animation specs, got %d", len(loading.All()))
	}

	tm := nothing.NewThemeManager("Nord")
	if tm.Name.Peek() != "Nord" {
		t.Fatalf("expected Nord theme, got %q", tm.Name.Peek())
	}
	tm.SetRadius(theme.RadiusSharp)
	if tm.Radius.Peek() != 0 || tm.RadiusMD() != 0 {
		t.Fatalf("expected 0px sharp radius tokens, got %.1f", tm.Radius.Peek())
	}

	entries := palette.ThemeEntries(tm, true)
	if len(entries) == 0 {
		t.Fatal("expected palette.ThemeEntries to accept *theme.Manager via structural typing")
	}
	for _, e := range entries {
		if e.ID == "theme:Dracula" && e.OnSelect != nil {
			e.OnSelect()
			break
		}
	}
	if tm.Name.Peek() != "Dracula" || tm.Radius.Peek() != 0 {
		t.Fatalf("expected theme switch to Dracula preserving 0px radius, got name=%q rad=%.1f",
			tm.Name.Peek(), tm.Radius.Peek())
	}

	ed := nothing.NewThemeEditorState()
	if ed.BuildSpec().Name == "" {
		t.Fatal("expected non-empty default theme editor spec name")
	}

	ce := nothing.NewCodeEditorState("package main\n")
	if ce.Text() != "package main\n" {
		t.Fatalf("expected initial code editor text, got %q", ce.Text())
	}

	zc := nothing.NewZoomController(125)
	if zc.Percent.Peek() != 125 {
		t.Fatalf("expected 125%% zoom, got %d", zc.Percent.Peek())
	}

	st := nothing.NewSplitTree("main")
	if st.ActivePaneID.Peek() != "main" {
		t.Fatalf("expected main active pane, got %q", st.ActivePaneID.Peek())
	}

	topo := nothing.NewTopologyState()
	if topo.ZoomPercent.Peek() != 100 {
		t.Fatalf("expected 100%% topology zoom, got %d", topo.ZoomPercent.Peek())
	}

	mds := nothing.NewMarkdownStudioState("# Title")
	if mds == nil || mds.Editor == nil {
		t.Fatal("expected initialized Markdown StudioState")
	}

	fs := nothing.NewFormState(form.SampleEndpointSchema())
	if !fs.ValidateAll() {
		t.Fatal("expected default sample endpoint schema to validate cleanly")
	}

	tq := nothing.NewTransferQueue(transfer.Job{ID: "j1", Title: "bundle.tar", BytesTotal: 100})
	if len(tq.Jobs.Peek()) != 1 {
		t.Fatalf("expected 1 transfer job, got %d", len(tq.Jobs.Peek()))
	}

	hv := nothing.NewHexViewState([]byte("HELLO"))
	if len(hv.Data.Peek()) != 5 {
		t.Fatalf("expected 5 hex bytes, got %d", len(hv.Data.Peek()))
	}

	km := nothing.NewKeymapRegistry([]keymap.ActionSpec{
		{ID: "open", DefaultBinding: "Ctrl+O"},
	})
	if km.Binding("open") != "Ctrl+O" {
		t.Fatalf("expected Ctrl+O, got %q", km.Binding("open"))
	}

	wm := nothing.NewWindowManager()
	wm.Open(window.SubWindowSpec{ID: "w1", Title: "Win"})
	if !wm.HasFloatingOrDetached() {
		t.Fatal("expected floating window registered")
	}

	pc := nothing.NewPaletteController()
	pc.Open()
	if !pc.IsOpen() {
		t.Fatal("expected palette open")
	}

	tmgr := nothing.NewToastManager(3)
	if tmgr == nil {
		t.Fatal("expected non-nil toast manager")
	}
}
