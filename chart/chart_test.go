// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package chart

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestMinMaxAndHeadlessChartsRender(t *testing.T) {
	lo, hi := MinMax([]float64{12, 4, 28, 19})
	if lo != 4 || hi != 28 {
		t.Fatalf("expected (4, 28), got (%v, %v)", lo, hi)
	}
	loFlat, hiFlat := MinMax([]float64{5, 5})
	if hiFlat <= loFlat {
		t.Fatal("expected non-zero span for flat series")
	}

	img := ui.Render(func() {
		ui.Column().Children(func() {
			Sparkline([]float64{10, 18, 14, 26, 31, 29, 38}, s.Hex("#34d399"), SparklineOptions{
				Width: 160, Height: 36, Smooth: true, FillArea: true,
			})
			LineChart([]string{"00:00", "06:00", "12:00", "18:00"}, []Series{
				{Name: "Ingress", Values: []float64{120, 190, 240, 210}, Color: s.Hex("#3b82f6")},
				{Name: "Egress", Values: []float64{80, 130, 175, 160}, Color: s.Hex("#a78bfa")},
			}, LineChartOptions{Height: 150, Smooth: true, AreaFill: true})
			BarChart([]BarItem{
				{Label: "Mon", Value: 42, Color: s.Hex("#3b82f6")},
				{Label: "Tue", Value: 68, Color: s.Hex("#22d3ee")},
				{Label: "Wed", Value: 54, Color: s.Hex("#34d399")},
			}, BarChartOptions{Height: 120})
			Gauge(72, 0, 100, GaugeOptions{Label: "CPU Load"})
			Heatmap([]string{"R1", "R2"}, []string{"C1", "C2", "C3"}, [][]float64{{10, 40, 80}, {30, 90, 50}}, HeatmapOptions{ShowValues: true})
			DonutChart([]DonutSlice{
				{Label: "Compute", Value: 55, Color: s.Hex("#3b82f6")},
				{Label: "Storage", Value: 30, Color: s.Hex("#a78bfa")},
				{Label: "Network", Value: 15, Color: s.Hex("#34d399")},
			}, DonutChartOptions{Diameter: 120})
		})
	}, 560, 620, 1.0)
	if img == nil || img.Bounds().Dx() != 560 {
		t.Fatal("chart headless render failed")
	}
}

func TestRadarAndStackedBarChartsRender(t *testing.T) {
	img := ui.Render(func() {
		ui.Column().Children(func() {
			RadarChart([]string{"CPU", "Mem", "Net", "Disk", "Latency"}, []RadarSeries{
				{Name: "Region A", Values: []float64{82, 65, 91, 58, 88}},
				{Name: "Region B", Values: []float64{70, 78, 74, 84, 72}},
			}, RadarOptions{Size: 180, ShowLegend: true, ShowDots: true})
			StackedBarChart([]string{"Q1", "Q2", "Q3", "Q4"}, []StackedSeries{
				{Name: "Core", Values: []float64{30, 42, 48, 55}},
				{Name: "Edge", Values: []float64{18, 22, 29, 34}},
			}, StackedBarOptions{Height: 140, ShowLegend: true})
		})
	}, 520, 480, 1.0)
	if img == nil || img.Bounds().Dx() != 520 {
		t.Fatal("RadarChart/StackedBarChart render failed")
	}
}
