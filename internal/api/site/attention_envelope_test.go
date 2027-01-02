package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// SES rejects the mail of Bouncegate's domain: the daily check found its MAIL FROM failed, with the reject
// policy.

// The Workspace sees the broken envelope, named by its MAIL FROM domain and its Integration.
func TestABrokenEnvelopeNeedsAttention(t *testing.T) {
	env := testhelper.Setup(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteAttentionGetParams{WorkspaceID: eid(fixtures.BouncegateID)}

	attention, err := fern.SiteAttentionGet(t.Context(), params)

	require.NoError(t, err)
	broken := lo.Filter(attention.Items, func(i siteapi.SiteAttentionItem, _ int) bool {
		return i.Kind == siteapi.AttentionKindSendingDomainEnvelopeBroken
	})
	subjects := lo.Map(broken, func(i siteapi.SiteAttentionItem, _ int) testhelper.AttentionSubjectRef {
		return testhelper.AttentionSubjectOf(&i.Subject.Value)
	})
	require.Equal(t, []testhelper.AttentionSubjectRef{{
		ID: eid(fixtures.SendingDomainEnvelopeBouncegateID), Name: "bounce.mail.bouncegate.test (" + fixtures.IntegrationBouncegateSesName + ")",
	}}, subjects)
	assert.Equal(t, siteapi.AttentionSeverityBlocked, broken[0].Severity)
}

// A broken envelope holds no Broadcast: the signed one still goes out through that Integration.
func TestABrokenEnvelopeNeverHoldsABroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.BouncegateID), BroadcastID: eid(fixtures.BroadcastBouncegateDraftID)}

	_, err := fern.SiteBroadcastsSend(t.Context(), &siteapi.RevisionInput{Revision: 1}, params)

	require.NoError(t, err)
	env.DeliverQueuedBroadcasts(t)
	broadcast, err := env.Unscoped.Broadcast.Get(t.Context(), fixtures.BroadcastBouncegateDraftID)
	require.NoError(t, err)
	assert.Equal(t, sendstate.Sent, broadcast.SendState)
	message, err := scoped.New(env.DB, fixtures.BouncegateID).OutboundMessage().Query().Where(outboundmessage.BroadcastID(fixtures.BroadcastBouncegateDraftID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "reader@bouncegate.test", message.Destination)
	assert.Equal(t, deliverystate.Sent, message.DeliveryState)
	assert.Equal(t, int64(fixtures.IntegrationBouncegateSesID), *message.IntegrationID)
}
