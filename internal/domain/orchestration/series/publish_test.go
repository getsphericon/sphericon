package series_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/series"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/seriesdef"
)

// definitionOf is the definition the version holds, as an editor that read it sends it back.
func definitionOf(v *ent.BroadcastSeriesVersion) series.Definition {
	from := lo.TernaryF(v.FromEmail == nil, func() *string { return nil }, func() *string { return new(v.FromEmail.String()) })
	return series.Definition{
		Content: broadcasts.EmailContentInput{
			Subject: &v.Content.Subject, PreviewText: v.Content.PreviewText, Style: v.Content.Style, Doc: v.Content.Doc,
			FromName: v.Content.FromName, FromEmail: from,
		},
		Schedule: v.Schedule, FeedURL: v.FeedURL, MaxItems: v.MaxItems,
		TopicID: v.TopicID, SegmentID: v.SegmentID, IntegrationID: v.IntegrationID,
	}
}

// edit saves the series' definition as change makes it, and is the draft's revision.
func (w world) edit(t *testing.T, id int64, change func(*series.Definition)) int64 {
	t.Helper()
	read, err := w.series.Get(t.Context(), w.almanac(), series.Address{ID: id})
	require.NoError(t, err)
	version := read.Series.DraftVersion()
	if version == nil {
		version = read.Series.LiveVersion()
	}
	definition := definitionOf(version)
	change(&definition)
	// test writes: an edit is what a Publish under test makes live
	saved, err := w.series.Update(t.Context(), w.almanac(), series.Address{ID: id}, series.UpdateInput{Revision: &read.Series.Revision, Definition: &definition})
	require.NoError(t, err)
	return saved.Series.Revision
}

// publish publishes the series on the revision.
func (w world) publish(t *testing.T, id, revision int64) series.View {
	t.Helper()
	// test writes: the Publish is the operation under test
	view, err := w.series.Publish(t.Context(), w.almanac(), series.Address{ID: id}, revision)
	require.NoError(t, err)
	return view
}

// The first Publish marks what the feed holds as seen, so the first issue holds only what appeared after
// it, and only an occurrence after the Publish is one.
func TestTheFirstIssueHoldsOnlyWhatAppearedAfterTheFirstPublish(t *testing.T) {
	w := newWorld(t, firstMonday.Add(time.Minute))
	w.blog.Post("before one", "before two")
	published := w.publish(t, fixtures.SeriesAlmanacDraftID, 1)
	w.blog.Post("after")

	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacDraftID, firstMonday.Add(2*time.Minute))
	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacDraftID, secondMonday)

	assert.Equal(t, definitionstate.ActivityStateActive, published.Series.ActivityState)
	carried := w.carried(t, fixtures.SeriesAlmanacDraftID)
	assert.Equal(t, [][]string{{"after"}}, carried)
	skips := w.skips(t, fixtures.SeriesAlmanacDraftID)
	assert.Equal(t, []seriesdef.SkipReason{""}, skips, "the occurrence before the Publish is none")
}

// An item that waits for the next issue is still in it after the series is edited and published again on
// the same feed, and after it was off for a while.
func TestAWaitingItemOutlivesAnotherPublish(t *testing.T) {
	w := newWorld(t, firstMonday.Add(-time.Hour))
	w.blog.Post("waiting")
	revision := w.edit(t, fixtures.SeriesAlmanacWeeklyID, func(d *series.Definition) { d.MaxItems = 9 })
	w.publish(t, fixtures.SeriesAlmanacWeeklyID, revision)
	// test writes: the time the series is off is part of the case
	off, err := w.series.Deactivate(t.Context(), w.almanac(), series.Address{ID: fixtures.SeriesAlmanacWeeklyID})
	require.NoError(t, err)
	w.publish(t, fixtures.SeriesAlmanacWeeklyID, off.Series.Revision)

	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacWeeklyID, firstMonday)

	carried := w.carried(t, fixtures.SeriesAlmanacWeeklyID)
	assert.Equal(t, [][]string{{"waiting"}}, carried)
}

// A Publish that names another feed marks what that one holds.
func TestAPublishOfAnotherFeedMarksWhatItHolds(t *testing.T) {
	w := newWorld(t, firstMonday.Add(-time.Hour))
	w.blog.Post("old news")
	revision := w.edit(t, fixtures.SeriesAlmanacWeeklyID, func(d *series.Definition) { d.FeedURL = new("https://blog.example.com/news.json") })
	w.publish(t, fixtures.SeriesAlmanacWeeklyID, revision)

	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacWeeklyID, firstMonday)

	skips := w.skips(t, fixtures.SeriesAlmanacWeeklyID)
	assert.Equal(t, []seriesdef.SkipReason{seriesdef.SkipNoNewItems}, skips)
}

// An issue reaches the version of the Segment its series was published with, and publishing again is what
// adopts a newer one.
func TestEditingTheSegmentReachesAnIssueOnlyAfterAnotherPublish(t *testing.T) {
	w := newWorld(t, firstMonday.Add(-time.Hour))
	w.blog.Post("first")
	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacWeeklyID, firstMonday)
	w.finish(t, fixtures.SeriesAlmanacWeeklyID)
	before := w.recipients(t, fixtures.SeriesAlmanacWeeklyID)
	revision := w.edit(t, fixtures.SeriesAlmanacWeeklyID, func(*series.Definition) {})
	w.publish(t, fixtures.SeriesAlmanacWeeklyID, revision)
	w.blog.Post("second")
	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacWeeklyID, secondMonday)
	w.finish(t, fixtures.SeriesAlmanacWeeklyID)

	after := w.recipients(t, fixtures.SeriesAlmanacWeeklyID)
	assert.Equal(t, []string{fixtures.ContactAlmanacAdaEmail}, before, "Ben left Broadcasts, Cleo left the Topic, and Dee is not in the pinned version")
	assert.Equal(t, []string{fixtures.ContactAlmanacDeeEmail}, after, "the latest version is Dee alone")
}

// A stopped series that is published again goes on with the Segment version it pinned, and its review
// counts that one; a draft's counts the latest, which its Publish pins.
func TestTheReviewCountsTheVersionThePublishSendsTo(t *testing.T) {
	w := newWorld(t, firstMonday.Add(-time.Hour))
	on := series.Address{ID: fixtures.SeriesAlmanacWeeklyID}
	// test writes: a series reviewed with no draft is a stopped one
	_, err := w.series.Deactivate(t.Context(), w.almanac(), on)
	require.NoError(t, err)

	stopped, err := w.series.Review(t.Context(), w.almanac(), on)
	require.NoError(t, err)
	w.edit(t, fixtures.SeriesAlmanacWeeklyID, func(*series.Definition) {})
	draft, err := w.series.Review(t.Context(), w.almanac(), on)
	require.NoError(t, err)

	assert.Equal(t, int64(1), stopped.SegmentVersion)
	assert.Equal(t, int64(2), draft.SegmentVersion)
}

// A version goes on with the Segment it pinned after that is archived (ADR 0316): a stopped series starts
// again, and an edit that names the Segment anew is refused.
func TestAStoppedSeriesStartsAgainWithItsArchivedSegment(t *testing.T) {
	w := newWorld(t, firstMonday.Add(-time.Hour))

	started := w.publish(t, fixtures.SeriesAlmanacStoppedID, 1)

	assert.Equal(t, definitionstate.ActivityStateActive, started.Series.ActivityState)
	revision := w.edit(t, fixtures.SeriesAlmanacStoppedID, func(d *series.Definition) { d.MaxItems = 9 })
	_, err := w.series.Publish(t.Context(), w.almanac(), series.Address{ID: fixtures.SeriesAlmanacStoppedID}, revision)
	require.ErrorIs(t, err, broadcasts.ErrSegmentArchived)
}

// A series with no Topic asks the opt-outs of every Broadcast.
func TestAnIssueOfNoTopicReachesEveryoneWhoKeepsBroadcasts(t *testing.T) {
	w := newWorld(t, firstMonday.Add(-time.Hour))
	w.blog.Post("new")
	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacEditedID, firstMonday)
	w.finish(t, fixtures.SeriesAlmanacEditedID)

	reached := w.recipients(t, fixtures.SeriesAlmanacEditedID)
	assert.Equal(t, []string{fixtures.ContactAlmanacAdaEmail, fixtures.ContactAlmanacCleoEmail, fixtures.ContactAlmanacDeeEmail}, reached)
}

// Publish refuses what an issue would be refused for, on the field the definition has it at.
func TestPublishRefusesADefinitionNoIssueCouldBeMadeOf(t *testing.T) {
	cases := []struct {
		name   string
		change func(*series.Definition)
		down   bool
		field  string
	}{
		{"no audience", func(d *series.Definition) { d.SegmentID = nil }, false, validation.Nested(fieldname.Definition, fieldname.SegmentID)},
		{"no feed", func(d *series.Definition) { d.FeedURL = nil }, false, validation.Nested(fieldname.Definition, fieldname.FeedURL)},
		{"a feed that cannot be read", func(d *series.Definition) { d.MaxItems = 3 }, true, validation.Nested(fieldname.Definition, fieldname.FeedURL)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t, firstMonday)
			w.blog.SetDown(c.down)
			revision := w.edit(t, fixtures.SeriesAlmanacDraftID, c.change)

			_, err := w.series.Publish(t.Context(), w.almanac(), series.Address{ID: fixtures.SeriesAlmanacDraftID}, revision)

			var refused *validation.RefusalError
			require.ErrorAs(t, err, &refused)
			assert.Equal(t, c.field, refused.Field())
			stored := w.Unscoped.BroadcastSeries.GetX(t.Context(), fixtures.SeriesAlmanacDraftID)
			assert.Equal(t, definitionstate.ActivityStateInactive, stored.ActivityState)
		})
	}
}

// A definition that no occurrence or no reader could follow is refused as it is written.
func TestADefinitionIsRefusedWhereItCannotBeFollowed(t *testing.T) {
	field := func(path ...string) string {
		return lo.Reduce(path, func(at, name string, _ int) string { return validation.Nested(at, name) }, fieldname.Definition)
	}
	cases := []struct {
		name   string
		change func(*series.Definition)
		field  string
	}{
		{"a feed over http", func(d *series.Definition) { d.FeedURL = new("http://blog.example.com/feed.xml") }, field(fieldname.FeedURL)},
		{"a feed with a password", func(d *series.Definition) { d.FeedURL = new("https://ann:secret@blog.example.com/feed.xml") }, field(fieldname.FeedURL)},
		{"no weekday", func(d *series.Definition) { d.Schedule.Weekdays = nil }, field(fieldname.Schedule, fieldname.Weekdays)},
		{"a day no month has", func(d *series.Definition) {
			d.Schedule = seriesdef.Schedule{Recurrence: seriesdef.Monthly, LocalTime: "09:00", DayOfMonth: 32}
		}, field(fieldname.Schedule, fieldname.DayOfMonth)},
		{"no item", func(d *series.Definition) { d.MaxItems = 0 }, field(fieldname.MaxItems)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t, firstMonday)
			definition := definitionOf(w.Unscoped.BroadcastSeriesVersion.GetX(t.Context(), fixtures.SeriesAlmanacWeeklyVersionID))
			c.change(&definition)

			_, err := w.series.Update(t.Context(), w.almanac(), series.Address{ID: fixtures.SeriesAlmanacWeeklyID}, series.UpdateInput{Definition: &definition})

			var refused *validation.RefusalError
			require.ErrorAs(t, err, &refused)
			assert.Equal(t, c.field, refused.Field())
		})
	}
}

// A series is archived only once nothing of it is sending, and off from then on.
func TestASeriesIsNotArchivedWhileItsIssueIsSending(t *testing.T) {
	w := newWorld(t, firstMonday)
	busy, err := w.series.Archive(t.Context(), w.almanac(), series.Address{ID: fixtures.SeriesAlmanacBusyID})
	var used *liveuse.Error
	require.ErrorAs(t, err, &used)
	assert.Empty(t, busy)
	assert.Equal(t, []int64{fixtures.BroadcastAlmanacIssueID}, lo.Map(used.Users, func(u liveuse.User, _ int) int64 { return u.ID }))

	free, err := w.series.Archive(t.Context(), w.almanac(), series.Address{ID: fixtures.SeriesAlmanacWeeklyID})

	require.NoError(t, err)
	assert.Equal(t, definitionstate.ActivityStateInactive, free.Series.ActivityState)
	assert.NotNil(t, free.Series.ArchivedAt)
}

// A series is read and acted on at its own Channel's address alone (ADR 0210).
func TestASeriesIsNotFoundOnAnotherChannel(t *testing.T) {
	w := newWorld(t, firstMonday)

	_, err := w.series.Get(t.Context(), w.almanac(), series.Address{ID: fixtures.SeriesAlmanacWeeklyID, Channel: channels.SMS})

	require.ErrorIs(t, err, series.ErrNotFound)
}
