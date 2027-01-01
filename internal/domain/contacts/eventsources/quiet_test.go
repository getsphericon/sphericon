package eventsources_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Hushed's Server input delivered five days before Default. RudderStack is disconnected
// and Mobile never delivered.
func TestAConnectedEventSourceIsQuietFromADayToAWeekAfterItsLastDelivery(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	sources := testhelper.Module[*eventsources.Module](env)
	s := scoped.New(env.DB, fixtures.HushedID)
	views, err := sources.List(t.Context(), s)
	require.NoError(t, err)
	primary, found := lo.Find(views, func(row eventsources.InputView) bool {
		return row.InputID == fixtures.EventSourceHushedSegmentDefaultID
	})
	require.True(t, found)
	last := primary.LastDeliveredAt
	require.NotNil(t, last)

	for name, tc := range map[string]struct {
		age   time.Duration
		quiet []int64
	}{
		"just under a day": {24*time.Hour - time.Second, []int64{fixtures.EventSourceHushedSegmentServerID}},
		"a day":            {24 * time.Hour, []int64{fixtures.EventSourceHushedSegmentDefaultID, fixtures.EventSourceHushedSegmentServerID}},
		"a week":           {7 * 24 * time.Hour, []int64{fixtures.EventSourceHushedSegmentDefaultID}},
		"just over a week": {7*24*time.Hour + time.Second, []int64{}},
	} {
		t.Run(name, func(t *testing.T) {
			clock.Set(last.Add(tc.age))

			rows, err := sources.Quiet(t.Context(), s)

			require.NoError(t, err)
			ids := lo.Map(rows, func(row eventsources.InputView, _ int) int64 { return row.InputID })
			assert.Equal(t, tc.quiet, ids)
		})
	}
}

// Fixtures: both Event sources of Stark hold a Key and never delivered.
func TestAConnectedEventSourceThatNeverDeliveredIsNotQuiet(t *testing.T) {
	env := testhelper.Setup(t)

	rows, err := testhelper.Module[*eventsources.Module](env).Quiet(t.Context(), scoped.New(env.DB, fixtures.StarkID))

	require.NoError(t, err)
	assert.Empty(t, rows)
}
