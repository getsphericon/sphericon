package tracking_test

import (
	"net/http"
	"regexp"
	"testing"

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

// A message's pixel and links, loaded and followed through the real tracking routes, are a real open
// and a real click. Every open is an Event; the recipient's rollup counts it once (ADR 0053). The
// message is a fixture one (a Broadcast sent through the Test inbox carries the same tracker tokens).
func TestOpeningAndFollowingALinkOfACapturedMessageIsTrackedLikeAnyOther(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	const messageID = fixtures.OutboundMessageUnengagedFirstID
	message := env.Unscoped.OutboundMessage.GetX(ctx, messageID)
	broadcastID := lo.FromPtr(message.BroadcastID)
	before, err := testhelper.Module[*broadcasts.Module](env).StatsOf(ctx, env.DB.Scoped(message.WorkspaceID), broadcastID)
	require.NoError(t, err)

	for range 2 {
		loaded := trackingGet(t, env, openPath(t, env, messageID))
		assert.Equal(t, http.StatusOK, loaded.Code)
	}
	followed := trackingGet(t, env, clickPath(t, env, messageID))

	assert.Equal(t, http.StatusFound, followed.Code)
	assert.NotEmpty(t, followed.Header().Get("Location"))
	opens := testhelper.Queued[*sendingevents.EmailEngagement](t, env, systemevent.EmailOpened)
	openedBy := lo.Map(opens, func(e *sendingevents.EmailEngagement, _ int) int64 { return e.ContactID })
	assert.Equal(t, []int64{lo.FromPtr(message.ContactID), lo.FromPtr(message.ContactID)}, openedBy, "one email.opened Event per hit")
	clicks := testhelper.Queued[*sendingevents.EmailEngagement](t, env, systemevent.EmailClicked)
	clickedURLs := lo.Map(clicks, func(e *sendingevents.EmailEngagement, _ int) string { return e.URL })
	assert.Equal(t, []string{clickDest}, clickedURLs)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	got, err := testhelper.Module[*broadcasts.Module](env).StatsOf(ctx, env.DB.Scoped(message.WorkspaceID), broadcastID)
	require.NoError(t, err)
	assert.Equal(t, before[broadcastID].Opened+1, got[broadcastID].Opened, "the recipient's rollup counts the open once")
	assert.Equal(t, before[broadcastID].Clicked+1, got[broadcastID].Clicked)
}
