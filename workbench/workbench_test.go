// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package workbench

import (
	"context"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

type sampleCap interface {
	Ping() string
}

type sampleCapImpl struct{ val string }

func (s sampleCapImpl) Ping() string { return s.val }

type demoMod struct {
	id         string
	blockClose bool
}

func (m demoMod) ID() string { return m.id }

func (m demoMod) Register(k *Kernel) error {
	Provide[sampleCap](k, sampleCapImpl{val: "pong:" + m.id})
	k.RegisterPanel(PanelSpec{
		ID:            "explorer",
		ModuleID:      m.id,
		FallbackTitle: "Explorer",
		Slot:          SlotLeft,
		DefaultOpen:   true,
		Render: func(k *Kernel) {
			ui.Text("Left Panel Content")
		},
	})
	k.RegisterLauncher(LauncherSpec{
		ID:            "launch-doc",
		ModuleID:      m.id,
		FallbackTitle: "New Document",
		OnLaunch: func(k *Kernel) {
			k.OpenTab(&TabSpec{
				ID:       "doc-1",
				ModuleID: m.id,
				Title:    ui.NewSignal("Untitled.md"),
				Closable: true,
				Render: func(k *Kernel) {
					ui.Text("Document Editor Active")
				},
			})
		},
	})
	k.RegisterLifecycle(LifecycleSpec{
		ModuleID: m.id,
		BeforeClose: func(k *Kernel) (bool, string) {
			if m.blockClose {
				return false, "unsaved document"
			}
			return true, ""
		},
	})
	return nil
}

func TestKernelCapabilitiesStoreTasksCloseGuardAndShellRender(t *testing.T) {
	k, err := NewKernel(AppSpec{
		ID:       "demo-shell",
		Title:    "Modular Studio",
		StoreDir: t.TempDir(),
		Modules:  []Module{demoMod{id: "core", blockClose: true}},
	})
	if err != nil {
		t.Fatalf("NewKernel failed: %v", err)
	}

	// Type-safe capability resolution
	capImpl, ok := Use[sampleCap](k)
	if !ok || capImpl.Ping() != "pong:core" {
		t.Fatalf("expected capability pong:core, got ok=%v", ok)
	}

	// Scoped JSON persistence
	type pref struct{ Theme string }
	if err := k.Store.SaveJSON("core", "prefs", pref{Theme: "Nord"}); err != nil {
		t.Fatalf("SaveJSON failed: %v", err)
	}
	var loaded pref
	if err := k.Store.LoadJSON("core", "prefs", &loaded); err != nil || loaded.Theme != "Nord" {
		t.Fatalf("LoadJSON failed: err=%v loaded=%+v", err, loaded)
	}

	// Close guard blocks when BeforeClose returns false
	if k.RequestClose() {
		t.Fatal("expected RequestClose to be blocked by BeforeClose guard")
	}
	if !k.CloseGuardOpen.Peek() || k.CloseGuardReason.Peek() != "unsaved document" {
		t.Fatalf("unexpected close guard state: open=%v reason=%q", k.CloseGuardOpen.Peek(), k.CloseGuardReason.Peek())
	}

	// Background task execution
	doneCh := make(chan struct{})
	k.RunTask(context.Background(), "core", "Indexing", func(ctx context.Context, report func(int, string)) error {
		report(50, "halfway")
		close(doneCh)
		return nil
	})
	select {
	case <-doneCh:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for background task")
	}

	// Headless GPU Shell render and launcher click
	tester := ui.NewTester(func() {
		RenderShell(k, ShellOptions{Height: 360})
	}, 840, 400)
	defer tester.Close()

	if !tester.HasText("Left Panel Content") || !tester.HasText("New Document") {
		t.Fatal("expected left panel and launcher button in RenderShell")
	}
	if err := tester.Click("New Document"); err != nil {
		t.Fatalf("click launcher failed: %v", err)
	}
	tester.Frame()
	if !tester.HasText("Document Editor Active") || !tester.HasText("Untitled.md") {
		t.Fatal("expected clicking launcher to open center tab")
	}
	k.Shutdown(context.Background())
}
