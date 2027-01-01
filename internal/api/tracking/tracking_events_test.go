package tracking_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Tracking names the Outbound message, and every open and click is an Event of its own (ADR 0053):
// the Broadcast recipient's rollup is set once and carries the unique figures.

const (
	linkA = "https://dest.test/a"
	linkB = "https://dest.test/b"
)

func openPath(t *testing.T, env *testhelper.TestEnv, messageID int64) string {
	t.Helper()
	token, err := env.Tracker.Token(env.Tracked(t, messageID))
	require.NoError(t, err)
	return paths.OpenEndpoint.Link(token).String()
}

func linkClicks(t *testing.T, env *testhelper.TestEnv) map[string]int {
	t.Helper()
	links, err := testhelper.Module[*broadcasts.Views](env).LinkClicksOf(t.Context(), scoped.New(env.DB, fixtures.AcmeID), fixtures.BroadcastSentUntrackedID)
	require.NoError(t, err)
	out := map[string]int{}
	for _, l := range links {
		out[l.URL] = l.Clicks.Clicks
	}
	return out
}

// engagedStats are the figures of the Broadcast, once the projection ran.
func engagedStats(t *testing.T, env *testhelper.TestEnv, broadcastID int64) broadcasts.Stats {
	t.Helper()
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	stats, err := testhelper.Module[*broadcasts.Module](env).StatsOf(t.Context(), scoped.New(env.DB, fixtures.EngagedID), broadcastID)
	require.NoError(t, err)
	return stats[broadcastID]
}

// Every open is an Event, while the recipient's rollup is stamped and counted once: an open of a
// message already opened.
func TestEveryOpenIsAnEventAndTheRollupIsStampedOnce(t *testing.T) {
	env := testhelper.Setup(t)
	pixel := openPath(t, env, fixtures.OutboundMessageEngagedOpenedID)

	rec := trackingGet(t, env, pixel)

	assert.Equal(t, http.StatusOK, rec.Code)
	opens := testhelper.Queued[*sendingevents.EmailEngagement](t, env, systemevent.EmailOpened)
	opened := lo.Map(opens, func(e *sendingevents.EmailEngagement, _ int) [2]int64 {
		return [2]int64{e.OutboundMessageID, e.BroadcastID}
	})
	assert.Equal(t, [][2]int64{{fixtures.OutboundMessageEngagedOpenedID, fixtures.BroadcastEngagedOpenedID}}, opened, "one email.opened Event per open")
	stats := engagedStats(t, env, fixtures.BroadcastEngagedOpenedID)
	assert.Equal(t, 1, stats.Opened, "unique opens count the recipient once")
	message := env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageEngagedOpenedID)
	require.NotNil(t, message.OpenedAt)
	assert.True(t, stampedAt.Equal(*message.OpenedAt), "the first open's stamp stays")
}

// The first open and the first click are stamped at the Instance clock's time, not the wall's.
func TestAnOpenIsStampedAtTheInstanceClock(t *testing.T) {
	at := time.Now().Add(time.Hour)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return at }))
	pixel := openPath(t, env, fixtures.OutboundMessageTrackingSampleID)

	opened := trackingGet(t, env, pixel)

	require.Equal(t, http.StatusOK, opened.Code)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	msg := env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageTrackingSampleID)
	require.NotNil(t, msg.OpenedAt)
	assert.WithinDuration(t, at, *msg.OpenedAt, time.Microsecond, "opened at the Instance clock")
}

func TestAClickIsStampedAtTheInstanceClock(t *testing.T) {
	at := time.Now().Add(time.Hour)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return at }))
	link := clickPathTo(t, env, fixtures.OutboundMessageTrackingSampleID, linkA)

	clicked := trackingGet(t, env, link)

	require.Equal(t, http.StatusFound, clicked.Code)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	msg := env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageTrackingSampleID)
	require.NotNil(t, msg.ClickedAt)
	assert.WithinDuration(t, at, *msg.ClickedAt, time.Microsecond, "clicked at the Instance clock")
}

// Every click is an Event with its URL, the report lists the links, and the recipient counts once:
// a click of another link by a recipient who already clicked.
func TestEveryClickIsAnEventWithItsURLAndTheReportListsTheLinks(t *testing.T) {
	env := testhelper.Setup(t)
	link := clickPathTo(t, env, fixtures.OutboundMessageEngagedClickedID, linkB)

	resp := trackingGet(t, env, link)

	assert.Equal(t, http.StatusFound, resp.Code)
	assert.Equal(t, linkB, resp.Header().Get("Location"))
	clicks := testhelper.Queued[*sendingevents.MessageClick](t, env, systemevent.MessageClicked)
	clickedURLs := lo.Map(clicks, func(e *sendingevents.MessageClick, _ int) string { return e.URL })
	assert.Equal(t, []string{linkB}, clickedURLs, "one message.clicked Event per click")
	stats := engagedStats(t, env, fixtures.BroadcastEngagedClickedID)
	assert.Equal(t, 1, stats.Clicked, "unique clicks count the recipient once")
	links, err := testhelper.Module[*broadcasts.Views](env).LinkClicksOf(t.Context(), scoped.New(env.DB, fixtures.EngagedID), fixtures.BroadcastEngagedClickedID)
	require.NoError(t, err)
	perLink := lo.SliceToMap(links, func(l broadcasts.LinkFigures) (string, int) { return l.URL, l.Clicks.Clicks })
	assert.Equal(t, map[string]int{linkA: 1, linkB: 1}, perLink)
}
