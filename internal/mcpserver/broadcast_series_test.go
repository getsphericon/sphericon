package mcpserver_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
)

// Publishing a Broadcast series sends to its Segment from then on, so on every Channel it is send-class
// over MCP (ADR 0016, ADR 0135): the send scope alone is refused by the MCP lock, mcp:send alone by /api,
// and neither starts the series.
func TestMCPPublishOfASeriesNeedsBothLocks(t *testing.T) {
	blog := testhelper.NewBlog(t)
	env := testhelper.Setup(t, testhelper.WithWebhookReceiver(blog.URL))
	args := map[string]any{"broadcastSeriesId": testhelper.ID(fixtures.SeriesCourseDraftID), "ifMatch": testhelper.ETag(1)}
	sendOnly := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeBroadcastsSend))
	lockOnly := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeMcpSend))
	for _, channel := range externalapi.BroadcastChannel("").AllValues() {
		tool := string(channel) + "_broadcast_series_publish"
		withoutLock := call(t, sendOnly, tool, args)
		withoutScope := call(t, lockOnly, tool, args)

		require.True(t, withoutLock.IsError, tool)
		assert.Contains(t, withoutLock.Text, "mcp:send", tool)
		require.True(t, withoutScope.IsError, tool)
		assert.Contains(t, withoutScope.Text, "broadcasts:send", tool)
	}
	stored := env.Unscoped.BroadcastSeries.GetX(t.Context(), fixtures.SeriesCourseDraftID)
	assert.Equal(t, definitionstate.ActivityStateInactive, stored.ActivityState)
}

// With both, an agent publishes the series it read, which answers when its next issue is due; stopping it
// is authoring, which the write scope is enough for.
func TestMCPPublishesAndStopsASeries(t *testing.T) {
	now := time.Date(2026, time.October, 26, 15, 0, 0, 0, time.UTC)
	blog := testhelper.NewBlog(t)
	env := testhelper.Setup(t, testhelper.WithWebhookReceiver(blog.URL), testhelper.WithClock(func() time.Time { return now }))
	id := testhelper.ID(fixtures.SeriesCourseDraftID)
	sender := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeMcpSend, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsSend))

	published := call(t, sender, "email_broadcast_series_publish", map[string]any{"broadcastSeriesId": id, "ifMatch": testhelper.ETag(1)})

	require.False(t, published.IsError, published.Text)
	assert.Contains(t, published.Text, `"activityState":"active"`)
	assert.NotContains(t, published.Text, `"nextOccurrenceAt":null`)
	author := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeBroadcastsWrite))
	stopped := call(t, author, "email_broadcast_series_deactivate", map[string]any{"broadcastSeriesId": id})
	require.False(t, stopped.IsError, stopped.Text)
	assert.Contains(t, stopped.Text, `"activityState":"inactive"`)
}

// Publishing a series asks a person, who is told whom it reaches, when it sends, and which feed writes its
// messages without a review.
func TestPublishingASeriesAsksAPersonAndNamesItsFeed(t *testing.T) {
	blog := testhelper.NewBlog(t)
	env := testhelper.Setup(t, testhelper.WithWebhookReceiver(blog.URL))
	refuser := &person{action: "decline"}
	s := env.MCPClientAsking(t, env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, broadcastSender...), refuser.answer)

	res := call(t, s, "email_broadcast_series_publish", map[string]any{"broadcastSeriesId": testhelper.ID(fixtures.SeriesCourseDraftID), "ifMatch": testhelper.ETag(1)})

	require.True(t, res.IsError)
	asked := strings.Join(refuser.asked, "\n")
	assert.Regexp(t, `^An agent asks to publish the email broadcast series “.+”\. Once published it sends by itself\.\nRecipients now: \d+\. It sends every .+ at \d\d:\d\d \(.+\)\n.*https://blog\.example\.com/feed\.xml\n`, asked)
	stored := env.Unscoped.BroadcastSeries.GetX(t.Context(), fixtures.SeriesCourseDraftID)
	assert.Equal(t, definitionstate.ActivityStateInactive, stored.ActivityState)
}
