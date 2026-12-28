// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package transfer

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestQueueLifecycleSummaryAndInteractiveControls(t *testing.T) {
	q := SampleQueue()
	if got := FormatRate(5 * 1024 * 1024); got != "5.0 MB/s" {
		t.Fatalf("unexpected FormatRate: %q", got)
	}
	if got := FormatETA(125); got != "2m 05s" {
		t.Fatalf("unexpected FormatETA: %q", got)
	}

	tester := ui.NewTester(func() {
		Render(q, Options{})
	}, 920, 620)
	defer tester.Close()

	// Pause running xfer-1 via real button click, then Resume it
	if err := tester.Click("xfer-pause:xfer-1"); err != nil {
		t.Fatalf("click xfer-pause:xfer-1: %v", err)
	}
	if q.Jobs.Peek()[0].Status != StatusPaused {
		t.Fatalf("expected xfer-1 paused, got %s", q.Jobs.Peek()[0].Status)
	}
	if err := tester.Click("xfer-resume:xfer-1"); err != nil {
		t.Fatalf("click xfer-resume:xfer-1: %v", err)
	}
	if q.Jobs.Peek()[0].Status != StatusRunning {
		t.Fatalf("expected xfer-1 running after resume, got %s", q.Jobs.Peek()[0].Status)
	}

	// Retry failed xfer-4 and clear completed xfer-3
	if err := tester.Click("xfer-retry:xfer-4"); err != nil {
		t.Fatalf("click xfer-retry:xfer-4: %v", err)
	}
	if q.Jobs.Peek()[3].Status != StatusRunning {
		t.Fatalf("expected xfer-4 running after retry, got %s", q.Jobs.Peek()[3].Status)
	}
	if err := tester.Click("xfer-clear-done"); err != nil {
		t.Fatalf("click xfer-clear-done: %v", err)
	}
	if sum := ComputeSummary(q.Jobs.Peek()); sum.Completed != 0 || sum.Total != 3 {
		t.Fatalf("expected completed job cleared (3 remaining), got %+v", sum)
	}
}
