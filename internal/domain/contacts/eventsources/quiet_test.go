package eventsources_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Fixtures: both Event sources of Hushed last delivered at one moment, and the RudderStack one was
// disconnected since, so it is quiet at no age.
func TestAConnectedEventSourceIsQuietFromADayToAWeekAfterItsLastDelivery(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	sources := testhelper.Module[*eventsources.Module](env)
	s := env.DB.Scoped(fixtures.HushedID)
	last := env.Unscoped.EventSource.GetX(t.Context(), fixtures.EventSourceHushedSegmentID).LastDeliveredAt
	require.NotNil(t, last)

	for name, tc := range map[string]struct {
		age   time.Duration
		quiet []int64
	}{
		"just under a day": {24*time.Hour - time.Second, []int64{}},
		"a day":            {24 * time.Hour, []int64{fixtures.EventSourceHushedSegmentID}},
		"a week":           {7 * 24 * time.Hour, []int64{fixtures.EventSourceHushedSegmentID}},
		"just over a week": {7*24*time.Hour + time.Second, []int64{}},
	} {
		t.Run(name, func(t *testing.T) {
			clock.Set(last.Add(tc.age))

			rows, err := sources.Quiet(t.Context(), s)

			require.NoError(t, err)
			ids := lo.Map(rows, func(row *ent.EventSource, _ int) int64 { return row.ID })
			assert.Equal(t, tc.quiet, ids)
		})
	}
}

// Fixtures: both Event sources of Stark hold a Key and never delivered.
func TestAConnectedEventSourceThatNeverDeliveredIsNotQuiet(t *testing.T) {
	env := testhelper.Setup(t)

	rows, err := testhelper.Module[*eventsources.Module](env).Quiet(t.Context(), env.DB.Scoped(fixtures.StarkID))

	require.NoError(t, err)
	assert.Empty(t, rows)
}
