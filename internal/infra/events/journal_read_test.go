package events_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func journalIDs(page events.JournalPage) []string {
	return lo.Map(page.Entries, func(entry events.JournalEntry, _ int) string { return entry.EventID })
}

func journalNames(page events.JournalPage) []string {
	return lo.Map(page.Entries, func(entry events.JournalEntry, _ int) string { return entry.Name })
}

func TestPublicationCanBeInspectedWithoutPayloadOrNewWork(t *testing.T) {
	at := time.Date(2026, 11, 8, 4, 0, 0, 0, time.UTC)
	observed := at.Add(-time.Minute)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return at }))
	err := env.Bus.Publish(t.Context(), &sendingevents.EmailEngagement{
		Action: systemevent.EmailOpened, WorkspaceID: fixtures.AcmeID,
		OutboundMessageID: fixtures.OutboundMessageTrackingSampleID, ContactID: fixtures.ContactAliceID,
		Email: fixtures.ContactAliceEmail, ObservedAt: observed,
	})
	require.NoError(t, err)
	kind := jobs.MessageObservationArgs{}.Kind()
	before := env.JobsOf(t, kind)
	page, err := env.Bus.WorkspaceJournal(t.Context(), fixtures.AcmeID, events.JournalQuery{Name: systemevent.EmailOpened})
	require.NoError(t, err)
	names := journalNames(page)
	require.Equal(t, []string{systemevent.EmailOpened}, names)
	entry := page.Entries[0]
	assert.NotEmpty(t, entry.EventID)
	assert.Equal(t, systemevent.EmailOpened, entry.Name)
	assert.Equal(t, 1, entry.Version)
	assert.WithinDuration(t, at, entry.RecordedAt, 0)
	assert.WithinDuration(t, observed, entry.OccurredAt, 0)
	assert.Equal(t, []string{kind}, entry.RetainedConsumers)
	assert.False(t, page.Truncated)
	after := env.JobsOf(t, kind)
	assert.Equal(t, before, after, "inspection queues no report work")
	encoded, err := json.Marshal(page)
	require.NoError(t, err)
	output := string(encoded)
	assert.NotContains(t, output, fixtures.ContactAliceEmail)
	assert.NotContains(t, output, "workspaceId")
	assert.NotContains(t, output, "outboundMessageId")
	assert.NotContains(t, output, "args")
}

func TestJournalInspectionKeepsWorkspaceAndInstanceHistorySeparate(t *testing.T) {
	env := testhelper.Setup(t)
	query := events.JournalQuery{Name: fixtures.JournalOldestName}
	globex, err := env.Bus.WorkspaceJournal(t.Context(), fixtures.GlobexID, query)
	require.NoError(t, err)
	other, err := env.Bus.WorkspaceJournal(t.Context(), fixtures.KramericaID, query)
	require.NoError(t, err)
	instance, err := env.Bus.InstanceJournal(t.Context(), events.JournalQuery{})
	require.NoError(t, err)
	globexIDs := journalIDs(globex)
	otherIDs := journalIDs(other)
	instanceIDs := journalIDs(instance)
	assert.Equal(t, []string{fixtures.JournalLatestTieEventID, fixtures.JournalEarlierTieEventID, fixtures.JournalMiddleEventID, fixtures.JournalOldestEventID}, globexIDs)
	assert.Equal(t, []string{fixtures.JournalOtherWorkspaceEventID}, otherIDs)
	require.Equal(t, []string{fixtures.JournalInstanceEventID}, instanceIDs)
	assert.Empty(t, instance.Entries[0].RetainedConsumers)
	missing, err := env.Bus.WorkspaceJournal(t.Context(), fixtures.KramericaID, events.JournalQuery{EventID: fixtures.JournalOldestEventID})
	require.NoError(t, err)
	assert.Empty(t, missing.Entries, "an event id cannot cross the selected scope")
}

func TestJournalInspectionCombinesExactFiltersWithRecordedTimeBounds(t *testing.T) {
	env := testhelper.Setup(t)
	globex := int64(fixtures.GlobexID)
	from := time.Date(2026, 11, 8, 4, 0, 0, 0, time.UTC)
	before := from.Add(2 * time.Minute)
	page, err := env.Bus.WorkspaceJournal(t.Context(), globex, events.JournalQuery{Name: fixtures.JournalOldestName, From: from, Before: before})
	require.NoError(t, err)
	pageIDs := journalIDs(page)
	require.Equal(t, []string{fixtures.JournalMiddleEventID, fixtures.JournalOldestEventID}, pageIDs)
	exact, err := env.Bus.WorkspaceJournal(t.Context(), globex, events.JournalQuery{EventID: fixtures.JournalMiddleEventID})
	require.NoError(t, err)
	assert.Equal(t, page.Entries[:1], exact.Entries)
	wrongName, err := env.Bus.WorkspaceJournal(t.Context(), globex, events.JournalQuery{Name: fixtures.JournalOtherTypeName, EventID: fixtures.JournalMiddleEventID})
	require.NoError(t, err)
	assert.Empty(t, wrongName.Entries, "filters combine rather than widening the selection")
	for _, bounds := range []events.JournalQuery{
		{Name: fixtures.JournalOldestName, Before: before},
		{Name: fixtures.JournalOldestName, From: from, Before: before},
	} {
		bounded, err := env.Bus.WorkspaceJournal(t.Context(), globex, bounds)
		require.NoError(t, err)
		assert.Equal(t, page.Entries, bounded.Entries)
	}
	later, err := env.Bus.WorkspaceJournal(t.Context(), globex, events.JournalQuery{Name: fixtures.JournalOldestName, From: before})
	require.NoError(t, err)
	laterIDs := journalIDs(later)
	require.Equal(t, []string{fixtures.JournalLatestTieEventID, fixtures.JournalEarlierTieEventID}, laterIDs)
}

func TestJournalInspectionBoundsOutputAndSortsRetainedConsumerNames(t *testing.T) {
	env := testhelper.Setup(t)
	globex := int64(fixtures.GlobexID)
	bounded, err := env.Bus.WorkspaceJournal(t.Context(), globex, events.JournalQuery{Name: fixtures.JournalOldestName, Limit: 1})
	require.NoError(t, err)
	boundedIDs := journalIDs(bounded)
	require.Equal(t, []string{fixtures.JournalLatestTieEventID}, boundedIDs)
	assert.True(t, bounded.Truncated)
	entry := bounded.Entries[0]
	assert.Equal(t, fixtures.JournalLatestTieEventID, entry.EventID)
	assert.Equal(t, 2, entry.Version)
	assert.Equal(t, []string{"a_retired_report", "z_retired_report"}, entry.RetainedConsumers)
	for _, limit := range []int{0, 4, events.MaxJournalLimit} {
		full, err := env.Bus.WorkspaceJournal(t.Context(), globex, events.JournalQuery{Name: fixtures.JournalOldestName, Limit: limit})
		require.NoError(t, err)
		fullIDs := journalIDs(full)
		require.Equal(t, []string{fixtures.JournalLatestTieEventID, fixtures.JournalEarlierTieEventID, fixtures.JournalMiddleEventID, fixtures.JournalOldestEventID}, fullIDs)
		assert.False(t, full.Truncated)
		assert.Equal(t, entry, full.Entries[0])
	}
}

func TestJournalInspectionRefusesInvalidBounds(t *testing.T) {
	env := testhelper.Setup(t)
	at := time.Date(2026, 11, 8, 4, 0, 0, 0, time.UTC)
	later := at.Add(time.Minute)
	const limit, interval = "journal limit must be between", "journal recorded-time interval must be nonempty"
	for _, c := range []struct {
		query events.JournalQuery
		want  string
	}{
		{events.JournalQuery{Limit: -1}, limit},
		{events.JournalQuery{Limit: events.MaxJournalLimit + 1}, limit},
		{events.JournalQuery{From: at, Before: at}, interval},
		{events.JournalQuery{From: later, Before: at}, interval},
	} {
		_, err := env.Bus.InstanceJournal(t.Context(), c.query)
		require.ErrorContains(t, err, c.want)
	}
}

// An internal fact without an Event row dates its publication by its observation too: an unsubscribe
// counted on a message is journaled as occurring when it was observed, not when it was published.
func TestAnUnsubscribeIsJournaledAtItsObservation(t *testing.T) {
	at := time.Date(2026, 11, 8, 4, 0, 0, 0, time.UTC)
	observed := at.Add(-time.Minute)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return at }))
	require.NoError(t, env.Bus.Publish(t.Context(), &contactevents.MessageUnsubscribed{
		WorkspaceID: fixtures.AcmeID, OutboundMessageID: fixtures.OutboundMessageTrackingSampleID, ObservedAt: observed,
	}))

	page, err := env.Bus.WorkspaceJournal(t.Context(), fixtures.AcmeID, events.JournalQuery{Name: contactevents.NameMessageUnsubscribed})
	require.NoError(t, err)
	names := journalNames(page)
	require.Equal(t, []string{contactevents.NameMessageUnsubscribed}, names)
	assert.WithinDuration(t, observed, page.Entries[0].OccurredAt, 0)
	assert.WithinDuration(t, at, page.Entries[0].RecordedAt, 0)
}
