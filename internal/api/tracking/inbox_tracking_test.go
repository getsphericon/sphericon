package tracking_test

import (
	"net/http"
	"regexp"
	"testing"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

var (
	capturedPixel = regexp.MustCompile(`/e/o/[A-Za-z0-9_.-]+`)
	capturedClick = regexp.MustCompile(`/e/c/[A-Za-z0-9_.-]+`)
)

// A link of a message followed through the real tracking route is a real click. The message is a
// fixture one (a Broadcast sent through the Test inbox carries the same tracker tokens).
func TestFollowingALinkOfACapturedMessageIsTrackedLikeAnyOther(t *testing.T) {
	env := testhelper.Setup(t)
	const messageID = fixtures.OutboundMessageUnengagedFirstID
	message := env.Unscoped.OutboundMessage.GetX(t.Context(), messageID)
	link := clickPath(t, env, messageID)

	followed := trackingGet(t, env, link)

	assert.Equal(t, http.StatusFound, followed.Code)
	assert.Equal(t, clickDest, followed.Header().Get("Location"))
	clicks := testhelper.Queued[*sendingevents.MessageClick](t, env, systemevent.MessageClicked)
	clickedURLs := lo.Map(clicks, func(e *sendingevents.MessageClick, _ int) string { return e.URL })
	assert.Equal(t, []string{clickDest}, clickedURLs)
	got := broadcastStatsOf(t, env, message)
	assert.Equal(t, 3, got.Clicked, "the two clicks of the fixtures and this one")
}

// broadcastStatsOf is the figures of the message's Broadcast, once the projection ran.
func broadcastStatsOf(t *testing.T, env *testhelper.TestEnv, message *ent.OutboundMessage) broadcasts.Stats {
	t.Helper()
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	id := lo.FromPtr(message.BroadcastID)
	stats, err := testhelper.Module[*broadcasts.Module](env).StatsOf(t.Context(), scoped.New(env.DB, message.WorkspaceID), id)
	require.NoError(t, err)
	return stats[id]
}
