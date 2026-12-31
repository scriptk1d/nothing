// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package transfer

import "testing"

func TestHCISummaryPhaseBreakdown(t *testing.T) {
	sum := ComputeSummary([]Job{
		{ID: "1", Status: StatusQueued},
		{ID: "2", Status: StatusRunning, SpeedBPS: 1000},
		{ID: "3", Status: StatusPaused},
		{ID: "4", Status: StatusCompleted},
		{ID: "5", Status: StatusFailed},
		{ID: "6", Status: StatusCanceled},
	})
	if sum.Active != 3 || sum.Queued != 1 || sum.Paused != 1 || sum.Completed != 1 || sum.Failed != 1 || sum.Canceled != 1 {
		t.Fatalf("unexpected phase summary: %+v", sum)
	}
}
