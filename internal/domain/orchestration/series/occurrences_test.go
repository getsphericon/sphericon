package series_test

import (
	"context"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastseriesoccurrence"
	"github.com/getsphericon/sphericon/ent/broadcastseriesseenitem"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/series"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/feeditem"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/seriesdef"
)

// The fixture series of Almanac send on Mondays at 09:00 in New York, and stand an hour before the first of
// these: the clocks go back between the two.
var (
	firstMonday  = time.Date(2026, time.October, 26, 13, 0, 0, 0, time.UTC)
	secondMonday = time.Date(2026, time.November, 2, 14, 0, 0, 0, time.UTC)
)

// world is an Instance whose every feed is the blog's, on a clock the test sets.
type world struct {
	*testhelper.TestEnv

	blog   *testhelper.Blog
	clock  *testhelper.Clock
	series *series.Module
}

func newWorld(t *testing.T, at time.Time, options ...testhelper.Option) world {
	t.Helper()
	w := world{blog: testhelper.NewBlog(t), clock: testhelper.NewClock(at)}
	w.TestEnv = testhelper.Setup(t, append(options, testhelper.WithClock(w.clock.Now), testhelper.WithWebhookReceiver(w.blog.URL))...)
	w.series = testhelper.Module[*series.Module](w.TestEnv)
	return w
}

func (w world) almanac() *scoped.Scoped { return scoped.New(w.DB, fixtures.AlmanacID) }

// decideAt decides the occurrences of the series up to the moment.
func (w world) decideAt(t *testing.T, workspaceID, id int64, at time.Time) {
	t.Helper()
	w.clock.Set(at)
	// test writes: the decision is the operation under test
	require.NoError(t, w.series.DecideOccurrences(t.Context(), scoped.New(w.DB, workspaceID), id))
}

// occurrences are the series' occurrences since the first Monday, the earliest first, each with its issue.
func (w world) occurrences(t *testing.T, id int64) []*ent.BroadcastSeriesOccurrence {
	t.Helper()
	return w.Unscoped.BroadcastSeriesOccurrence.Query().
		Where(broadcastseriesoccurrence.BroadcastSeriesID(id), broadcastseriesoccurrence.OccursAtGTE(firstMonday)).
		WithBroadcast().
		Order(ent.Asc(broadcastseriesoccurrence.FieldOccursAt)).
		AllX(t.Context())
}

// carried are the ids of the feed's items in each issue of the series, in order.
func (w world) carried(t *testing.T, id int64) [][]string {
	t.Helper()
	issued := lo.Filter(w.occurrences(t, id), func(o *ent.BroadcastSeriesOccurrence, _ int) bool { return o.Edges.Broadcast != nil })
	return lo.Map(issued, func(o *ent.BroadcastSeriesOccurrence, _ int) []string {
		return lo.Map(o.Edges.Broadcast.Digest.Items, func(i feeditem.Item, _ int) string { return i.ID })
	})
}

// skips is why each occurrence of the series sent nothing, "" for one that made an issue.
func (w world) skips(t *testing.T, id int64) []seriesdef.SkipReason {
	t.Helper()
	return lo.Map(w.occurrences(t, id), func(o *ent.BroadcastSeriesOccurrence, _ int) seriesdef.SkipReason { return lo.FromPtr(o.SkipReason) })
}

// An issue is made at each occurrence, at the time of day of the Workspace time zone on both sides of a
// change of the clocks, and ticks that come round again make none.
func TestAnIssueIsMadeAtEachOccurrenceAcrossAChangeOfTheClocks(t *testing.T) {
	w := newWorld(t, firstMonday)
	w.blog.Post("first")
	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacWeeklyID, firstMonday.Add(-time.Minute))
	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacWeeklyID, firstMonday.Add(time.Minute))
	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacWeeklyID, firstMonday.Add(2*time.Minute))
	w.finish(t, fixtures.SeriesAlmanacWeeklyID)
	w.blog.Post("second")
	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacWeeklyID, secondMonday.Add(-time.Minute))
	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacWeeklyID, secondMonday)

	found := w.occurrences(t, fixtures.SeriesAlmanacWeeklyID)
	moments := lo.Map(found, func(o *ent.BroadcastSeriesOccurrence, _ int) time.Time { return o.OccursAt.UTC() })
	assert.Equal(t, []time.Time{firstMonday, secondMonday}, moments)
	carried := w.carried(t, fixtures.SeriesAlmanacWeeklyID)
	assert.Equal(t, [][]string{{"first"}, {"second"}}, carried)
	names := lo.Map(found, func(o *ent.BroadcastSeriesOccurrence, _ int) string { return o.Edges.Broadcast.Name })
	assert.Equal(t, []string{"Blog digest (2026-10-26)", "Blog digest (2026-11-02)"}, names)
}

// finish delivers the issue that is sending, so the next occurrence may make its own.
func (w world) finish(t *testing.T, id int64) {
	t.Helper()
	w.DeliverQueuedBroadcasts(t)
	issue := w.latestIssue(t, id)
	require.Equal(t, sendstate.Sent, issue.SendState)
}

// latestIssue is the series' last issue.
func (w world) latestIssue(t *testing.T, id int64) *ent.Broadcast {
	t.Helper()
	found := w.occurrences(t, id)
	require.NotEmpty(t, found)
	issue := found[len(found)-1].Edges.Broadcast
	require.NotNil(t, issue)
	return issue
}

// recipients are the addresses the series' last issue was sent to, in order.
func (w world) recipients(t *testing.T, id int64) []string {
	t.Helper()
	messages := w.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.BroadcastID(w.latestIssue(t, id).ID)).
		Order(ent.Asc(outboundmessage.FieldDestination)).
		AllX(t.Context())
	return lo.Map(messages, func(m *ent.OutboundMessage, _ int) string { return m.Destination })
}

// An issue takes the newest of the new items, up to the limit of the series, and every new item is seen
// once it is made: one over the limit is in no issue.
func TestAnIssueTakesTheNewestNewItemsAndSeesThemAll(t *testing.T) {
	w := newWorld(t, firstMonday)
	w.blog.Post("one", "two", "three")
	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacWeeklyID, firstMonday)
	w.finish(t, fixtures.SeriesAlmanacWeeklyID)
	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacWeeklyID, secondMonday)

	carried := w.carried(t, fixtures.SeriesAlmanacWeeklyID)
	assert.Equal(t, [][]string{{"three", "two"}}, carried)
	skips := w.skips(t, fixtures.SeriesAlmanacWeeklyID)
	assert.Equal(t, []seriesdef.SkipReason{"", seriesdef.SkipNoNewItems}, skips)
}

// Each reason sends nothing, is kept, and marks no item of the feed as seen.
func TestAnOccurrenceIsSkippedForItsReason(t *testing.T) {
	post := func(b *testhelper.Blog) { b.Post("new") }
	cases := []struct {
		name              string
		workspace, series int64
		at                time.Time
		blog              func(*testhelper.Blog)
		want              seriesdef.SkipReason
	}{
		{"no new item", fixtures.AlmanacID, fixtures.SeriesAlmanacWeeklyID, firstMonday, func(*testhelper.Blog) {}, seriesdef.SkipNoNewItems},
		{"a feed that does not answer", fixtures.AlmanacID, fixtures.SeriesAlmanacWeeklyID, firstMonday, func(b *testhelper.Blog) { b.SetDown(true) }, seriesdef.SkipFeedUnreadable},
		{"the previous issue sending", fixtures.AlmanacID, fixtures.SeriesAlmanacBusyID, firstMonday, post, seriesdef.SkipPreviousSending},
		{"more than an hour late", fixtures.AlmanacID, fixtures.SeriesAlmanacWeeklyID, firstMonday.Add(time.Hour + time.Second), post, seriesdef.SkipLate},
		{"a Workspace on Hold", fixtures.FrozenID, fixtures.SeriesFrozenID, time.Date(2026, time.November, 2, 9, 0, 0, 0, time.UTC), post, seriesdef.SkipHeld},
		{"a text over its Channel's limit", fixtures.TextScheduledID, fixtures.SeriesTextScheduledID, time.Date(2026, time.November, 2, 9, 0, 0, 0, time.UTC), func(b *testhelper.Blog) {
			for range 20 {
				b.Publish(testhelper.BlogPost{ID: lo.RandomString(8, lo.LettersCharset), Title: lo.RandomString(300, lo.LettersCharset), Link: "https://blog.example.com/long"})
			}
		}, seriesdef.SkipTooLong},
		{"a Workspace that lost its postal address", fixtures.PostlessID, fixtures.SeriesPostlessID, time.Date(2026, time.November, 2, 9, 0, 0, 0, time.UTC), post, seriesdef.SkipNotSendable},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t, c.at)
			c.blog(w.blog)

			w.decideAt(t, c.workspace, c.series, c.at)

			skips := w.skips(t, c.series)
			require.Equal(t, []seriesdef.SkipReason{c.want}, skips)
			carried := w.carried(t, c.series)
			assert.Empty(t, carried)
			seen := w.Unscoped.BroadcastSeriesSeenItem.Query().Where(broadcastseriesseenitem.BroadcastSeriesID(c.series)).AllX(t.Context())
			assert.Equal(t, []int64{c.series}, lo.Map(seen, func(i *ent.BroadcastSeriesSeenItem, _ int) int64 { return i.ID }), "only the fixture's item is seen")
		})
	}
}

// The app that comes an hour late still sends.
func TestAnOccurrenceAnHourLateIsSent(t *testing.T) {
	w := newWorld(t, firstMonday)
	w.blog.Post("new")

	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacWeeklyID, firstMonday.Add(time.Hour))

	carried := w.carried(t, fixtures.SeriesAlmanacWeeklyID)
	assert.Equal(t, [][]string{{"new"}}, carried)
}

// An item that an occurrence did not send waits for the next one.
func TestASkippedOccurrenceLeavesItsItemsForTheNext(t *testing.T) {
	w := newWorld(t, firstMonday)
	w.blog.Post("waiting")
	w.blog.SetDown(true)
	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacWeeklyID, firstMonday)
	w.blog.SetDown(false)

	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacWeeklyID, secondMonday)

	skips := w.skips(t, fixtures.SeriesAlmanacWeeklyID)
	assert.Equal(t, []seriesdef.SkipReason{seriesdef.SkipFeedUnreadable, ""}, skips)
	carried := w.carried(t, fixtures.SeriesAlmanacWeeklyID)
	assert.Equal(t, [][]string{{"waiting"}}, carried)
}

// A feed that cannot be read is an item of Needs attention from the occurrence that met it, and leaves it
// when the hourly read between occurrences finds it again.
func TestAnUnreadableFeedNeedsAttentionUntilItReads(t *testing.T) {
	w := newWorld(t, firstMonday)
	ctx := t.Context()
	w.blog.SetDown(true)
	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacWeeklyID, firstMonday)
	failing, err := w.series.UnreadableFeeds(ctx, w.almanac())
	require.NoError(t, err)
	w.blog.SetDown(false)
	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacWeeklyID, firstMonday.Add(59*time.Minute))
	early, err := w.series.UnreadableFeeds(ctx, w.almanac())
	require.NoError(t, err)

	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacWeeklyID, firstMonday.Add(time.Hour))

	back, err := w.series.UnreadableFeeds(ctx, w.almanac())
	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.SeriesAlmanacUnreadableID, fixtures.SeriesAlmanacWeeklyID}, seriesIDs(failing))
	assert.Equal(t, firstMonday, failing[1].Since.UTC())
	assert.Equal(t, []int64{fixtures.SeriesAlmanacUnreadableID, fixtures.SeriesAlmanacWeeklyID}, seriesIDs(early), "it is not read again within the hour")
	assert.Equal(t, []int64{fixtures.SeriesAlmanacUnreadableID}, seriesIDs(back))
}

func seriesIDs(feeds []series.UnreadableFeed) []int64 {
	return lo.Map(feeds, func(f series.UnreadableFeed, _ int) int64 { return f.Series.ID })
}

// A series that is off makes no issue, whatever its schedule says.
func TestAStoppedSeriesMakesNoIssue(t *testing.T) {
	w := newWorld(t, firstMonday)
	w.blog.Post("new")

	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacStoppedID, firstMonday)

	decided := w.occurrences(t, fixtures.SeriesAlmanacStoppedID)
	assert.Empty(t, decided)
}

// An occurrence is skipped while its Integration is held, and while there is none to send through.
func TestAnOccurrenceIsSkippedForWhatItsIntegrationLacks(t *testing.T) {
	cases := []struct {
		name string
		lack func(*ent.IntegrationUpdateOne) *ent.IntegrationUpdateOne
		want seriesdef.SkipReason
	}{
		{"its account", func(u *ent.IntegrationUpdateOne) *ent.IntegrationUpdateOne { return u.ClearConnectionID() }, seriesdef.SkipHeld},
		{"its use", func(u *ent.IntegrationUpdateOne) *ent.IntegrationUpdateOne { return u.SetEnabled(false) }, seriesdef.SkipNotSendable},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t, firstMonday)
			w.blog.Post("new")
			// test writes: what the one Integration lacks is the case
			c.lack(w.Unscoped.Integration.UpdateOneID(fixtures.IntegrationAlmanacDefaultID)).ExecX(t.Context())

			w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacWeeklyID, firstMonday)

			skips := w.skips(t, fixtures.SeriesAlmanacWeeklyID)
			assert.Equal(t, []seriesdef.SkipReason{c.want}, skips)
		})
	}
}

// A Hold placed while the feed is read stops the issue as one placed before it does.
func TestAHoldPlacedWhileTheFeedIsReadSkipsTheOccurrence(t *testing.T) {
	w := newWorld(t, firstMonday)
	w.blog.Post("new")
	w.blog.WhileRead(func() {
		// test writes: the suspension between the read of the feed and the issue is the case
		err := w.Unscoped.Workspace.UpdateOneID(fixtures.AlmanacID).SetSuspendedAt(firstMonday).Exec(t.Context())
		assert.NoError(t, err)
	})

	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacWeeklyID, firstMonday)

	skips := w.skips(t, fixtures.SeriesAlmanacWeeklyID)
	assert.Equal(t, []seriesdef.SkipReason{seriesdef.SkipHeld}, skips)
}

// A series stopped while its feed is read makes no issue of what was read.
func TestAStopOvertakesTheOccurrenceThatReadsTheFeed(t *testing.T) {
	w := newWorld(t, firstMonday)
	w.blog.Post("new")
	w.blog.WhileRead(func() {
		_, err := w.series.Deactivate(t.Context(), w.almanac(), series.Address{ID: fixtures.SeriesAlmanacWeeklyID})
		assert.NoError(t, err)
	})

	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacWeeklyID, firstMonday)

	decided := w.occurrences(t, fixtures.SeriesAlmanacWeeklyID)
	assert.Empty(t, decided)
}

// A Publish during the read leaves the occurrence to the next tick, which sends what is live by then.
func TestAPublishOvertakesTheOccurrenceThatReadsTheFeed(t *testing.T) {
	w := newWorld(t, firstMonday)
	w.blog.Post("one", "two")
	w.blog.WhileRead(func() {
		_, err := w.series.Publish(t.Context(), w.almanac(), series.Address{ID: fixtures.SeriesAlmanacEditedID}, 1)
		assert.NoError(t, err)
	})
	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacEditedID, firstMonday)
	overtaken := w.occurrences(t, fixtures.SeriesAlmanacEditedID)

	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacEditedID, firstMonday.Add(time.Minute))

	assert.Empty(t, overtaken)
	carried := w.carried(t, fixtures.SeriesAlmanacEditedID)
	assert.Equal(t, [][]string{{"two"}}, carried, "the draft carries one item")
}

// What the hourly read finds of the old feed says nothing of the one a Publish named meanwhile.
func TestTheReadOfAnOldFeedSaysNothingOfTheNewOne(t *testing.T) {
	w := newWorld(t, firstMonday.Add(-30*time.Minute))
	revision := w.edit(t, fixtures.SeriesAlmanacUnreadableID, func(d *series.Definition) { d.FeedURL = new("https://blog.example.com/news.json") })
	w.blog.SetDown(true)
	w.blog.WhileRead(func() {
		w.blog.SetDown(false)
		_, err := w.series.Publish(t.Context(), w.almanac(), series.Address{ID: fixtures.SeriesAlmanacUnreadableID}, revision)
		assert.NoError(t, err)
	})

	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacUnreadableID, firstMonday.Add(-30*time.Minute))

	failing, err := w.series.UnreadableFeeds(t.Context(), w.almanac())
	require.NoError(t, err)
	assert.Empty(t, seriesIDs(failing))
}

// publishAgain stops the series and publishes its live version again.
func (w world) publishAgain(ctx context.Context, on series.Address) error {
	// test writes: the stop that overtakes the read of the feed is what the callers check
	stopped, err := w.series.Deactivate(ctx, w.almanac(), on)
	if err != nil {
		return err
	}
	// test writes: so is the Publish after it
	_, err = w.series.Publish(ctx, w.almanac(), on, stopped.Series.Revision)
	return err
}

// A series stopped and published again while its feed was read starts afresh: what the read found of the
// feed is not put back on it.
func TestTheReadOfAFeedSaysNothingOfASeriesPublishedAgain(t *testing.T) {
	now := firstMonday.Add(-30 * time.Minute)
	w := newWorld(t, now)
	on := series.Address{ID: fixtures.SeriesAlmanacUnreadableID}
	w.blog.SetDown(true)
	w.blog.WhileRead(func() {
		w.blog.SetDown(false)
		err := w.publishAgain(t.Context(), on)
		assert.NoError(t, err)
	})

	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacUnreadableID, now)

	failing, err := w.series.UnreadableFeeds(t.Context(), w.almanac())
	require.NoError(t, err)
	assert.Empty(t, seriesIDs(failing))
}

// The occurrences follow the Workspace time zone as it is now: none is made up for at the old one.
func TestTheOccurrencesFollowAChangeOfTheWorkspaceTimeZone(t *testing.T) {
	w := newWorld(t, firstMonday.Add(-time.Minute))
	w.blog.Post("new")
	// test writes: the change of the time zone is what the occurrences follow
	_, err := testhelper.Module[*workspaces.Module](w.TestEnv).SetTimezone(t.Context(), w.almanac(), nil, "America/Los_Angeles")
	require.NoError(t, err)
	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacWeeklyID, firstMonday)

	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacWeeklyID, firstMonday.Add(3*time.Hour))

	found := w.occurrences(t, fixtures.SeriesAlmanacWeeklyID)
	moments := lo.Map(found, func(o *ent.BroadcastSeriesOccurrence, _ int) time.Time { return o.OccursAt.UTC() })
	assert.Equal(t, []time.Time{firstMonday.Add(3 * time.Hour)}, moments, "09:00 in the new zone")
}
