package site_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteSendingDomainRecommendsSeparateMarketingDomain(t *testing.T) {
	ctx := t.Context()
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now), testhelper.WithFixtureDataset(ctx, "sending-domain-volume"))
	now := env.FixturesNow().Truncate(time.Second)
	clock.Set(now.Add(-2 * time.Hour))
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSendingDomainsGetParams{
		WorkspaceId:     testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		SendingDomainId: testhelper.EID[siteapi.EntityId](fixtures.SendingDomainVerifiedID),
	}

	advice := func() bool {
		t.Helper()
		result, err := actor.SiteSendingDomainsGet(ctx, params)
		require.NoError(t, err)
		return result.RecommendSeparateMarketingDomain
	}

	assert.False(t, advice(), "49,999 mixed-stream sends")
	clock.Set(now.Add(-time.Hour))
	assert.False(t, advice(), "exactly 50,000 sends")

	body := fmt.Sprintf(`{"RecordType":"Delivery","MessageStream":"outbound","MessageID":"mailstream-transactional","Recipient":%q}`, fixtures.ContactAliceEmail)
	for range 2 {
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/hooks/"+fixtures.IntegrationAcmePostmarkIngestKey, strings.NewReader(body))
		req.SetBasicAuth("postmark-user", "postmark-test-token-"+"0123456789")
		// test writes: repeated accepted Delivery notices must have no effect on the send count.
		require.Equal(t, http.StatusOK, env.Serve(req).Code)
	}
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	assert.False(t, advice(), "foreign sends and repeated delivery callbacks do not add to the count")

	setupParams := siteapi.SiteSetupChecklistGetParams{WorkspaceId: params.WorkspaceId}
	checklist, err := actor.SiteSetupChecklistGet(ctx, setupParams)
	require.NoError(t, err)
	attention := attentionOf(t, actor, params.WorkspaceId)

	clock.Set(now)
	assert.True(t, advice(), "50,001 mixed-stream sends")

	after, err := actor.SiteSetupChecklistGet(ctx, setupParams)
	require.NoError(t, err)
	assert.Equal(t, checklist, after)
	afterAttention := attentionOf(t, actor, params.WorkspaceId)
	assert.Equal(t, attention, afterAttention)

	// The Broadcast sends from the same domain while the recommendation is visible.
	revision := env.BroadcastRevision(ctx, t, fixtures.BroadcastDraftOnSesID)
	broadcastID := testhelper.EID[siteapi.EntityId](fixtures.BroadcastDraftOnSesID)
	// test writes: the Broadcast must still send while the advice is visible.
	_, err = actor.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(revision)},
		siteapi.SiteBroadcastsSendParams{WorkspaceId: params.WorkspaceId, BroadcastId: broadcastID})
	require.NoError(t, err)
	env.DeliverQueuedBroadcasts(t)
	sent, err := actor.SiteBroadcastsGet(ctx, siteapi.SiteBroadcastsGetParams{WorkspaceId: params.WorkspaceId, BroadcastId: broadcastID})
	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateSent, sent.SendState)
	assert.Contains(t, testhelper.MailRecipients(env.CustomerMail.Messages()), fixtures.ContactAliceEmail)

	clock.Advance(time.Second)
	assert.False(t, advice(), "the Transactional send aged out while over 50,000 marketing sends remain")
}
