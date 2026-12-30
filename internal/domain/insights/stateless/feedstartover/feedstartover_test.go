package feedstartover_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/insights/stateless/feedstartover"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

func TestReason(t *testing.T) {
	const day = 24 * time.Hour
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	for name, tc := range map[string]struct {
		stood time.Duration
		// was and is are the cluster of the position and that of the log.
		was, is int64
		counted uint64
		want    warehousefeedstate.StartOverReason
		due     bool
	}{
		"loaded lately":                      {stood: 3 * time.Hour, was: 7, is: 7, counted: 500},
		"nothing counted since":              {stood: 3 * time.Hour, was: 7, is: 7, counted: 400},
		"stood still for less":               {stood: 28 * day, was: 7, is: 7, counted: 500},
		"a removal may be pruned any moment": {stood: 30*day - time.Hour, was: 7, is: 7, counted: 500, want: warehousefeedstate.StoodStill, due: true},
		"stood still for longer":             {stood: 31 * day, was: 7, is: 7, counted: 500, want: warehousefeedstate.StoodStill, due: true},
		"another cluster, counted further":   {stood: 3 * time.Hour, was: 7, is: 8, counted: 500, want: warehousefeedstate.DatabaseMoved, due: true},
		"restored to an earlier point":       {stood: 3 * time.Hour, was: 7, is: 7, counted: 399, want: warehousefeedstate.DatabaseMoved, due: true},
		"the cluster is not known now":       {stood: 3 * time.Hour, was: 7, counted: 500},
		"the cluster was not known":          {stood: 3 * time.Hour, is: 8, counted: 500},
		"not known, and counted less":        {stood: 3 * time.Hour, counted: 399, want: warehousefeedstate.DatabaseMoved, due: true},
	} {
		t.Run(name, func(t *testing.T) {
			reason, due := feedstartover.Reason(
				feedstartover.Position{RemovalsReadAt: now.Add(-tc.stood), XID: 400, Cluster: tc.was},
				feedstartover.Log{Now: now, Kept: 30 * day, XID: tc.counted, Cluster: tc.is},
			)
			assert.Equal(t, tc.want, reason)
			assert.Equal(t, tc.due, due)
		})
	}
}
