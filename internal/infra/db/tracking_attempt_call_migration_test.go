package db_test

import (
	"testing"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Attempts that exist when the call column is added (migration tracking_attempt_call) get their call:
// identify where the action was "Identify" (unless an Event source's track of that name), group or
// alias where an Event source's payload type says so, event for the rest, and an Identify's
// action is emptied.
func TestTheTrackingAttemptCallBackfillFillsTheCallAndEmptiesAnIdentifysAction(t *testing.T) {
	sqlDB := testhelper.SchemaBefore(t, "tracking_attempt_call", "testdata/tracking_attempt_call")
	ctx := t.Context()

	_, err := db.Migrate(ctx, sqlDB)

	require.NoError(t, err)
	s := ent.NewClient(ent.Driver(entsql.OpenDB("postgres", sqlDB))).Scoped(1)
	want := map[int64][2]string{
		1: {"identify", ""},
		2: {"event", "page.view"},
		3: {"event", "Identify"},
		4: {"group", ""},
		5: {"alias", ""},
		6: {"identify", ""},
		7: {"event", "Page Viewed"},
		8: {"event", ""},
	}
	for id, w := range want {
		row, err := s.TrackingAttempt().Get(ctx, id)
		require.NoError(t, err)
		assert.Equal(t, w, [2]string{string(row.Call), row.Action}, "attempt %d", id)
	}
}
