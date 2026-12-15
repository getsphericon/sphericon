package commandline_test

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/commandline"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func eventHistory(env *testhelper.TestEnv) commandline.EventHistory {
	return commandline.EventHistory{Workspaces: testhelper.Module[*workspaces.Module](env), Bus: env.Bus}
}

// unsubscribeReplay asks for the Broadcast unsubscribe consumer's jobs of the minute from at.
func unsubscribeReplay(at time.Time) events.ReplayRequest {
	return events.ReplayRequest{Consumer: jobs.BroadcastUnsubscribeEventArgs{}.Kind(), From: at, Before: at.Add(time.Minute)}
}

func listed(t *testing.T, out *bytes.Buffer) events.JournalPage {
	t.Helper()
	var page events.JournalPage
	require.NoError(t, json.Unmarshal(out.Bytes(), &page))
	return page
}

func TestListEventsReadsTheWorkspaceAnOperatorNamesByItsID(t *testing.T) {
	env := testhelper.Setup(t)
	var out bytes.Buffer

	err := eventHistory(env).List(t.Context(), &out, commandline.JournalOf{WorkspaceID: fixtures.KramericaID}, events.JournalQuery{Name: fixtures.JournalOldestName})

	require.NoError(t, err)
	page := listed(t, &out)
	eventIDs := lo.Map(page.Entries, func(e events.JournalEntry, _ int) string { return e.EventID })
	assert.Equal(t, []string{fixtures.JournalOtherWorkspaceEventID}, eventIDs)
}

func TestListEventsOfTheInstanceReadsOnlyItsOwnFacts(t *testing.T) {
	env := testhelper.Setup(t)
	var out bytes.Buffer

	err := eventHistory(env).List(t.Context(), &out, commandline.JournalOf{Instance: true}, events.JournalQuery{})

	require.NoError(t, err)
	page := listed(t, &out)
	eventIDs := lo.Map(page.Entries, func(e events.JournalEntry, _ int) string { return e.EventID })
	assert.Equal(t, []string{fixtures.JournalInstanceEventID}, eventIDs)
}

func TestListEventsRefusesAnUnknownWorkspaceInsteadOfReadingTheInstance(t *testing.T) {
	env := testhelper.Setup(t)
	var out bytes.Buffer

	unknown := eventHistory(env).List(t.Context(), &out, commandline.JournalOf{WorkspaceID: 999999}, events.JournalQuery{})
	empty := eventHistory(env).List(t.Context(), &out, commandline.JournalOf{}, events.JournalQuery{})

	require.ErrorIs(t, unknown, workspaces.ErrNotFound)
	require.ErrorIs(t, empty, workspaces.ErrNotFound)
	assert.Empty(t, out.String())
}

func TestReplayEventsReportsWhatItMatchedAndQueued(t *testing.T) {
	at := time.Date(2026, 11, 8, 2, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return at }))
	require.NoError(t, env.Bus.Publish(t.Context(), &contactevents.MessageUnsubscribed{WorkspaceID: fixtures.AcmeID, OutboundMessageID: fixtures.OutboundMessageTrackingSampleID, ObservedAt: at}))
	var out bytes.Buffer

	err := eventHistory(env).Replay(t.Context(), &out, fixtures.AcmeID, unsubscribeReplay(at))

	require.NoError(t, err)
	assert.Equal(t, "matched 1; enqueued 1\n", out.String())
}

func TestReplayEventsOfAnUnknownWorkspaceIsUnavailable(t *testing.T) {
	at := time.Date(2026, 11, 8, 2, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t)
	var out bytes.Buffer

	err := eventHistory(env).Replay(t.Context(), &out, 999999, unsubscribeReplay(at))

	require.ErrorIs(t, err, events.ErrReplayWorkspaceUnavailable)
	require.ErrorContains(t, err, "workspace 999999")
	assert.Empty(t, out.String())
}

func TestReplayEventsOfAWorkspaceInItsDeletionWindowIsUnavailable(t *testing.T) {
	at := time.Date(2026, 11, 8, 2, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t)
	var out bytes.Buffer

	err := eventHistory(env).Replay(t.Context(), &out, fixtures.BluthID, unsubscribeReplay(at))

	require.ErrorIs(t, err, events.ErrReplayWorkspaceUnavailable)
	require.ErrorContains(t, err, "workspace "+testhelper.ID(fixtures.BluthID))
	assert.Empty(t, out.String())
}
