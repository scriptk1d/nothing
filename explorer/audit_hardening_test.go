// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package explorer

import (
	"testing"
	"time"
)

func TestMemoryProviderSelfCopyRejectedAndPermsSort(t *testing.T) {
	p := NewMemoryProvider()
	if err := p.Mkdir("/", "a"); err != nil {
		t.Fatalf("Mkdir /a failed: %v", err)
	}
	if err := p.Mkdir("/a", "sub"); err != nil {
		t.Fatalf("Mkdir /a/sub failed: %v", err)
	}
	if err := p.Copy("/a", "/a/sub/a"); err == nil {
		t.Fatal("expected copying directory into its own descendant to fail")
	}

	p2 := NewMemoryProvider()
	p2.Put("/b.txt", false, 10, time.Now(), "-rwxr-xr-x")
	p2.Put("/a.txt", false, 10, time.Now(), "-rw-r--r--")
	st := NewState("pane1", p2, "/")
	st.SortBy.Set("perms")
	st.SortDesc.Set(false)
	vis, err := st.VisibleEntries()
	if err != nil {
		t.Fatalf("VisibleEntries failed: %v", err)
	}
	if len(vis) != 2 || vis[0].Name != "a.txt" || vis[1].Name != "b.txt" {
		t.Fatalf("expected perms ascending sort [a.txt, b.txt], got %+v", vis)
	}
}
