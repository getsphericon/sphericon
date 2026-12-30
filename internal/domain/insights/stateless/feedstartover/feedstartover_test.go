package feedstartover_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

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

// Whatever the position and the log, a table goes on only while the log still has every removal after its position,
// and has it from the same history: its server counted that far, no two known clusters differ, and the time it stood
// is within what is kept. A table that goes on would have gone on at any moment before, too.
func TestATableGoesOnOnlyFromAPositionTheLogStillHas(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
		const kept = 30 * 24 * time.Hour
		stood := time.Duration(rapid.Int64Range(0, int64(2*kept)).Draw(rt, "stood"))
		at := feedstartover.Position{
			RemovalsReadAt: now.Add(-stood), XID: rapid.Uint64().Draw(rt, "position"), Cluster: rapid.Int64Range(0, 3).Draw(rt, "was"),
		}
		log := feedstartover.Log{Now: now, Kept: kept, XID: rapid.Uint64().Draw(rt, "counted"), Cluster: rapid.Int64Range(0, 3).Draw(rt, "is")}
		reason, due := feedstartover.Reason(at, log)
		log.Now = at.RemovalsReadAt.Add(time.Duration(rapid.Int64Range(0, int64(stood)).Draw(rt, "stood before")))
		_, dueBefore := feedstartover.Reason(at, log)

		sameHistory := at.XID <= log.XID && (at.Cluster == log.Cluster || at.Cluster == 0 || log.Cluster == 0)
		assert.True(rt, due || (sameHistory && stood < kept))
		assert.True(rt, due || !dueBefore)
		assert.Equal(rt, due, reason != "", "a table is loaded anew for a reason, and only then")
	})
}

func TestTold(t *testing.T) {
	for name, tc := range map[string]struct {
		standing   *warehousefeedstate.StartOverReason
		next, want warehousefeedstate.StartOverReason
	}{
		"the first reason":                   {next: warehousefeedstate.ByHand, want: warehousefeedstate.ByHand},
		"a later one":                        {standing: lo.ToPtr(warehousefeedstate.StoodStill), next: warehousefeedstate.ByHand, want: warehousefeedstate.ByHand},
		"by hand while the table is missing": {standing: lo.ToPtr(warehousefeedstate.TableMissing), next: warehousefeedstate.ByHand, want: warehousefeedstate.TableMissing},
		"too late while it is missing":       {standing: lo.ToPtr(warehousefeedstate.TableMissing), next: warehousefeedstate.StoodStill, want: warehousefeedstate.TableMissing},
		"the table goes missing":             {standing: lo.ToPtr(warehousefeedstate.ByHand), next: warehousefeedstate.TableMissing, want: warehousefeedstate.TableMissing},
	} {
		assert.Equal(t, tc.want, feedstartover.Told(tc.standing, tc.next), name)
	}
}

func TestAtOnce(t *testing.T) {
	read := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	before := read.Add(-time.Minute)
	for name, tc := range map[string]struct {
		table feedstartover.Dropped
		want  bool
	}{
		"up to date":                           {table: feedstartover.Dropped{Following: true, LastLoadedAt: &read, RemovalsReadAt: read}, want: true},
		"during its first load":                {table: feedstartover.Dropped{RemovalsReadAt: read}, want: true},
		"right after a load anew":              {table: feedstartover.Dropped{Following: true, LastLoadedAt: &before, RemovalsReadAt: read}},
		"after one that cut the first short":   {table: feedstartover.Dropped{Following: true, RemovalsReadAt: read}},
		"after one, with a load asked for now": {table: feedstartover.Dropped{Following: true, Asked: true, LastLoadedAt: &before, RemovalsReadAt: read}, want: true},
	} {
		assert.Equal(t, tc.want, feedstartover.AtOnce(tc.table), name)
	}
}
