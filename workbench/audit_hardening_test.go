// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package workbench

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"
)

type memStoreBackend struct {
	mu   sync.Mutex
	data map[string][]byte
}

func (m *memStoreBackend) Save(ns, key string, data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.data == nil {
		m.data = make(map[string][]byte)
	}
	m.data[ns+"/"+key] = append([]byte(nil), data...)
	return nil
}

func (m *memStoreBackend) Load(ns, key string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.data[ns+"/"+key]
	if !ok {
		return nil, os.ErrNotExist
	}
	return append([]byte(nil), b...), nil
}

func TestWorkbenchCustomStoreBackendAndRunTaskPanicRecovery(t *testing.T) {
	store := NewScopedStoreWithBackend(&memStoreBackend{})
	type sample struct {
		Theme string `json:"theme"`
	}
	if err := store.SaveJSON("settings", "ui", sample{Theme: "dark"}); err != nil {
		t.Fatalf("SaveJSON failed: %v", err)
	}
	var got sample
	if err := store.LoadJSON("settings", "ui", &got); err != nil || got.Theme != "dark" {
		t.Fatalf("LoadJSON failed: err=%v got=%+v", err, got)
	}
	var missing sample
	if err := store.LoadJSON("settings", "missing", &missing); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected ErrNotExist, got %v", err)
	}

	k, err := NewKernel(AppSpec{ID: "demo", Title: "Demo", StoreDir: t.TempDir()})
	if err != nil {
		t.Fatalf("NewKernel failed: %v", err)
	}
	id := k.RunTask(context.Background(), "core", "panic test", func(ctx context.Context, report func(int, string)) error {
		panic("boom")
	})
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		for _, tsk := range k.Tasks.Peek() {
			if tsk.ID == id && tsk.Status == TaskFailed {
				if tsk.ErrText == "" {
					t.Fatal("expected panic detail on failed task")
				}
				return
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("timed out waiting for recovered panic task to reach TaskFailed")
}
