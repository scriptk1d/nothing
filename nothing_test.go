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
	"github.com/scriptk1d/nothing/form"
	"github.com/scriptk1d/nothing/keymap"
	"github.com/scriptk1d/nothing/loading"
	"github.com/scriptk1d/nothing/palette"
	"github.com/scriptk1d/nothing/transfer"
)

// AtomicPackages enumerates all 29 standalone atomic packages in nothing.
// None of these packages may import any other github.com/scriptk1d/nothing/* package.
var AtomicPackages = []string{
	"badge",
	"button",
	"card",
	"chart",
	"code",
	"colorpicker",
	"datetime",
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
	"markdown",
	"palette",
	"panel",
	"table",
	"theme",
	"topology",
	"transfer",
	"tree",
	"window",
	"zoom",
}

func TestAtomicPackagesZeroSiblingCoupling(t *testing.T) {
	if len(AtomicPackages) != 29 {
		t.Fatalf("expected 29 atomic packages, got %d", len(AtomicPackages))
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

func TestFacadeConstructorsAndDecoupledPaletteAdapter(t *testing.T) {
	if nothing.Version != "v0.5.0" {
		t.Fatalf("expected nothing.Version v0.5.0, got %q", nothing.Version)
	}
	if len(loading.All()) != 12 {
		t.Fatalf("expected 12 loading animation specs, got %d", len(loading.All()))
	}

	tm := nothing.NewThemeManager("Nord")
	if tm.Name.Peek() != "Nord" {
		t.Fatalf("expected Nord theme, got %q", tm.Name.Peek())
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
	if tm.Name.Peek() != "Dracula" {
		t.Fatalf("expected theme switch to Dracula via palette entry, got %q", tm.Name.Peek())
	}

	ed := nothing.NewThemeEditorState()
	if ed.BuildSpec().Name == "" {
		t.Fatal("expected non-empty default theme editor spec name")
	}

	zc := nothing.NewZoomController(125)
	if zc.Percent.Peek() != 125 {
		t.Fatalf("expected 125%% zoom, got %d", zc.Percent.Peek())
	}

	st := nothing.NewSplitTree("main")
	if st.ActivePaneID.Peek() != "main" {
		t.Fatalf("expected main active pane, got %q", st.ActivePaneID.Peek())
	}

	ts := nothing.NewTopologyState()
	if ts.ZoomPercent.Peek() != 100 {
		t.Fatalf("expected initial topology zoom 100, got %d", ts.ZoomPercent.Peek())
	}

	ms := nothing.NewMarkdownStudioState("# Hello v0.4\n\n- [ ] Ship")
	if !strings.Contains(ms.Text(), "Hello v0.4") {
		t.Fatalf("expected markdown studio text, got %q", ms.Text())
	}

	exp := nothing.NewExplorerState("main", nil, "/workspace")
	if exp.CurrentDir.Peek() != "/workspace" {
		t.Fatalf("expected explorer dir /workspace, got %q", exp.CurrentDir.Peek())
	}

	fs := nothing.NewFormState(form.SampleEndpointSchema())
	if !fs.ValidateAll() {
		t.Fatal("expected sample form schema defaults to validate")
	}

	tq := nothing.NewTransferQueue()
	if id := tq.Enqueue(transfer.Job{Title: "sync"}); id == "" {
		t.Fatal("expected non-empty transfer job ID")
	}

	hv := nothing.NewHexViewState([]byte{0xde, 0xad, 0xbe, 0xef})
	if len(hv.Data.Peek()) != 4 {
		t.Fatal("expected 4 bytes in HexViewState")
	}

	km := nothing.NewKeymapRegistry([]keymap.ActionSpec{
		{ID: "palette", Label: "Command Palette", DefaultBinding: "Ctrl+K"},
	})
	if km.Binding("palette") != "Ctrl+K" {
		t.Fatalf("expected Ctrl+K binding, got %q", km.Binding("palette"))
	}

	pal := nothing.NewPaletteController()
	if pal.IsOpen() {
		t.Fatal("expected command palette closed initially")
	}
}
