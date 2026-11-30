package tracking_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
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
	return "/e/o/" + token
}

func linkClicks(t *testing.T, env *testhelper.TestEnv) map[string]int32 {
	t.Helper()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	res, err := c.SiteBroadcastLinksList(t.Context(), siteapi.SiteBroadcastLinksListParams{
		WorkspaceId: siteapi.WorkspaceId(fixtures.AcmePublicID),
		BroadcastId: siteapi.EntityId(fixtures.BroadcastSentUntrackedID),
	})
	require.NoError(t, err)
	list := res
	out := map[string]int32{}
	for _, l := range list.Items {
		out[l.URL] = l.Clicks
	}
	return out
}

func TestEveryOpenIsAnEventAndTheRollupIsStampedOnce(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	path := openPath(t, env, fixtures.OutboundMessageTrackingSampleID)

	for range 3 {
		rec := trackingGet(t, env, path)
		assert.Equal(t, http.StatusOK, rec.Code)
	}

	opened := testhelper.Queued[*events.EmailEngagement](t, env, systemevent.EmailOpened)
	messageIDs := lo.Map(opened, func(e *events.EmailEngagement, _ int) int64 { return e.OutboundMessageID })
	sample := int64(fixtures.OutboundMessageTrackingSampleID)
	require.Equal(t, []int64{sample, sample, sample}, messageIDs, "one email.opened Event per open")
	for _, got := range opened {
		assert.EqualValues(t, fixtures.BroadcastSentUntrackedID, got.BroadcastID)
	}
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	require.NotNil(t, env.DB.OutboundMessage.GetX(ctx, fixtures.OutboundMessageTrackingSampleID).OpenedAt)
	stats := figures(t, env, fixtures.BroadcastSentUntrackedID)
	assert.Equal(t, 1, stats.Opened, "unique opens count the recipient once")
}

// The first open and the first click are stamped at the Instance clock's time, not the wall's.
func TestOpenAndClickAreStampedAtTheInstanceClock(t *testing.T) {
	at := time.Now().Add(time.Hour)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return at }))
	ctx := t.Context()
	openAt := openPath(t, env, fixtures.OutboundMessageTrackingSampleID)
	clickAt := clickPathTo(t, env, fixtures.OutboundMessageTrackingSampleID, linkA)

	opened := trackingGet(t, env, openAt)
	clicked := trackingGet(t, env, clickAt)

	require.Equal(t, http.StatusOK, opened.Code)
	require.Equal(t, http.StatusFound, clicked.Code)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	msg := env.DB.OutboundMessage.GetX(ctx, fixtures.OutboundMessageTrackingSampleID)
	require.NotNil(t, msg.OpenedAt)
	require.NotNil(t, msg.ClickedAt)
	assert.WithinDuration(t, at, *msg.OpenedAt, time.Microsecond, "opened at the Instance clock")
	assert.WithinDuration(t, at, *msg.ClickedAt, time.Microsecond, "clicked at the Instance clock")
}

func TestEveryClickIsAnEventWithItsURLAndTheReportListsTheLinks(t *testing.T) {
	env := testhelper.Setup(t)

	for _, dest := range []string{linkA, linkA, linkB} {
		link, err := env.Tracker.ClickURL(env.Tracked(t, fixtures.OutboundMessageTrackingSampleID), dest)
		require.NoError(t, err)
		resp := trackingGet(t, env, "/e/c/"+link[len(env.Tracker.Origin()+"/e/c/"):])
		assert.Equal(t, http.StatusFound, resp.Code)
		assert.Equal(t, dest, resp.Header().Get("Location"))
	}

	clicked := testhelper.Queued[*events.EmailEngagement](t, env, systemevent.EmailClicked)
	clickedURLs := lo.Map(clicked, func(e *events.EmailEngagement, _ int) string { return e.URL })
	require.Equal(t, []string{linkA, linkA, linkB}, clickedURLs, "one email.clicked Event per click")
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	stats := figures(t, env, fixtures.BroadcastSentUntrackedID)
	assert.Equal(t, 1, stats.Clicked, "unique clicks count the recipient once")

	perLink := linkClicks(t, env)
	assert.Equal(t, map[string]int32{linkA: 2, linkB: 1}, perLink)
}

func TestUniqueFiguresSurviveTheExpiryOfTheEvents(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	link, err := env.Tracker.ClickURL(env.Tracked(t, fixtures.OutboundMessageTrackingSampleID), linkA)
	require.NoError(t, err)
	trackingGet(t, env, "/e/c/"+link[len(env.Tracker.Origin()+"/e/c/"):])
	trackingGet(t, env, openPath(t, env, fixtures.OutboundMessageTrackingSampleID))
	perLink := linkClicks(t, env)
	require.Equal(t, map[string]int32{linkA: 1}, perLink)

	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	n, err := events.PruneEvents(ctx, env.DB, time.Nanosecond, 100, time.Now())
	require.NoError(t, err)
	require.Positive(t, n, "the engagement Events are analytical and expire")

	expired := linkClicks(t, env)
	assert.Empty(t, expired, "the per-link counts cover the retention window")
	got := figures(t, env, fixtures.BroadcastSentUntrackedID)
	assert.Equal(t, 1, got.Opened)
	assert.Equal(t, 1, got.Clicked)
}
