package splitsettings_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/splitsettings"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/vocabulary/winnermetric"
)

func settings(share int, metric winnermetric.Metric, hours int) splitsettings.Settings {
	return splitsettings.Settings{TestShare: &share, WinnerMetric: &metric, TestDuration: &hours}
}

func TestASplitTestTakesTheDefaultsItsWriterLeavesOut(t *testing.T) {
	revenue := winnermetric.RevenuePerRecipient
	tests := []struct {
		name     string
		set      splitsettings.Settings
		variants int
		want     splitsettings.Settings
	}{
		{"nothing set", splitsettings.Settings{}, 2, settings(20, winnermetric.ClickRate, 4)},
		{"picked by revenue", splitsettings.Settings{WinnerMetric: &revenue}, 2, settings(20, revenue, 24)},
		{"all set", settings(35, revenue, 48), 8, settings(35, revenue, 48)},
		{"one Variant is no Split test", splitsettings.Settings{}, 1, splitsettings.Settings{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.set.Filled(tt.variants))
		})
	}
}

func TestAnEditOfTheSettings(t *testing.T) {
	stored := settings(30, winnermetric.ClickRate, 10)
	toRevenue := patch.Set(winnermetric.RevenuePerRecipient)
	tests := []struct {
		name   string
		stored splitsettings.Settings
		edit   splitsettings.Patch
		want   splitsettings.Settings
	}{
		{"an empty edit keeps all", stored, splitsettings.Patch{}, stored},
		{"a new metric takes its own default duration", stored, splitsettings.Patch{WinnerMetric: toRevenue}, settings(30, winnermetric.RevenuePerRecipient, 24)},
		{"a new metric with a duration takes that one", stored, splitsettings.Patch{WinnerMetric: toRevenue, TestDuration: patch.Set(6)}, settings(30, winnermetric.RevenuePerRecipient, 6)},
		{"the metric it has keeps the duration", stored, splitsettings.Patch{WinnerMetric: patch.Set(winnermetric.ClickRate)}, stored},
		{"clearing the default metric changes none", stored, splitsettings.Patch{WinnerMetric: patch.Clear[winnermetric.Metric]()}, stored},
		{"clearing revenue goes back to clicks", settings(30, winnermetric.RevenuePerRecipient, 24), splitsettings.Patch{WinnerMetric: patch.Clear[winnermetric.Metric]()}, settings(30, winnermetric.ClickRate, 4)},
		{"a cleared duration takes the default", stored, splitsettings.Patch{TestDuration: patch.Clear[int]()}, settings(30, winnermetric.ClickRate, 4)},
		{"a new share changes only itself", stored, splitsettings.Patch{TestShare: patch.Set(50)}, settings(50, winnermetric.ClickRate, 10)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.edit.Over(tt.stored).Filled(2))
		})
	}
}
