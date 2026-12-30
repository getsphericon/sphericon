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
		stood   time.Duration
		cluster int64
		want    warehousefeedstate.StartOverReason
		due     bool
	}{
		"loaded lately":                         {stood: 3 * time.Hour, cluster: 7},
		"stood still for less":                  {stood: 29 * day, cluster: 7},
		"a removal may be pruned any moment":    {stood: 30*day - time.Minute, cluster: 7, want: warehousefeedstate.StoodStill, due: true},
		"stood still for longer":                {stood: 31 * day, cluster: 7, want: warehousefeedstate.StoodStill, due: true},
		"another cluster":                       {stood: 3 * time.Hour, cluster: 8, want: warehousefeedstate.DatabaseMoved, due: true},
		"another cluster after a long standing": {stood: 31 * day, cluster: 8, want: warehousefeedstate.DatabaseMoved, due: true},
	} {
		t.Run(name, func(t *testing.T) {
			reason, due := feedstartover.Reason(
				feedstartover.Position{RemovedAt: now.Add(-tc.stood), Cluster: 7},
				feedstartover.Log{Now: now, Kept: 30 * day, Cluster: tc.cluster},
			)
			assert.Equal(t, tc.want, reason)
			assert.Equal(t, tc.due, due)
		})
	}
}
