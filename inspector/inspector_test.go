// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package inspector

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestComputeLineDiffAndHeadlessRender(t *testing.T) {
	oldCfg := "host = 127.0.0.1\nport = 8080\ntls = false"
	newCfg := "host = 0.0.0.0\nport = 8080\ntls = true\nworkers = 8"

	diff := ComputeLineDiff(oldCfg, newCfg)
	added, deleted := DiffStats(diff)
	if added != 3 || deleted != 2 {
		t.Fatalf("expected +3 / -2 diff stats, got +%d / -%d (%+v)", added, deleted, diff)
	}

	rawJSON := `{"cluster":"ap-sg","nodes":[{"id":"n1","healthy":true}],"replicas":4}`

	img := ui.Render(func() {
		ui.Column().Children(func() {
			DiffViewer(oldCfg, newCfg, DiffOptions{Title: "server.toml", SplitView: true})
			JSONTree(rawJSON, JSONTreeOptions{Title: "state.json"})
			PropertyGrid([]PropertyGroup{
				{
					ID: "meta", Title: "Runtime",
					Rows: []PropertyRow{
						{Key: "Compiler", Value: "go1.27 (CGO_ENABLED=0)", Monospace: true},
						{Key: "Architecture", Value: "23 Atomic Packages"},
					},
				},
			})
		})
	}, 580, 640, 1.0)
	if img == nil || img.Bounds().Dx() != 580 {
		t.Fatal("inspector headless render failed")
	}
}
