package site_test

import (
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/providers"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The daily check reads SES's reject policy. The Workspace sees the broken envelope while its
// signed Broadcast can still send through that Integration.
func TestBrokenEnvelopeNeverHoldsABroadcast(t *testing.T) {
	zone := dnstest.NewZone(t)
	env := testhelper.Setup(t, testhelper.WithTXTLookup(zone.LookupTXT))
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	domain, err := s.SendingDomain().Get(ctx, fixtures.SendingDomainVerifiedID)
	require.NoError(t, err)
	zone.PublishTXT(t, domain.DkimSelector+"._domainkey."+domain.Domain, domain.DkimPublicKey)
	err = s.Integration().UpdateOneID(fixtures.IntegrationAcmeSesID).SetEnabled(true).Exec(ctx)
	require.NoError(t, err)
	env.SES.SetMailFrom(domain.Domain, messaging.MailFrom{
		Domain: "bounce.mail.acme.com", Status: providers.MailFromFailed, OnMXFailure: providers.MXFailureReject,
	})
	err = testhelper.Module[*sendingdomains.Module](env).Recheck(ctx, s, domain.ID)
	require.NoError(t, err)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	items := attentionOf(t, john, testhelper.EID[siteapi.EntityId](fixtures.AcmeID))
	item, ok := lo.Find(items, func(i siteapi.SiteAttentionItem) bool {
		return i.Kind == siteapi.AttentionKindSendingDomainEnvelopeBroken && strings.Contains(testhelper.AttentionSubjectOf(i.Subject.Value).Name, fixtures.IntegrationAcmeSesName)
	})
	require.True(t, ok)
	assert.Equal(t, siteapi.AttentionSeverityBlocked, item.Severity)

	err = s.Broadcast().UpdateOneID(fixtures.BroadcastDraftID).SetIntegrationID(fixtures.IntegrationAcmeSesID).SetFromEmail("hello@" + domain.Domain).Exec(ctx)
	require.NoError(t, err)
	revision := env.BroadcastRevision(ctx, t, fixtures.BroadcastDraftID)
	_, err = john.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(revision)}, siteapi.SiteBroadcastsSendParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](fixtures.BroadcastDraftID)})
	require.NoError(t, err)
	env.DeliverQueuedBroadcasts(t)
	sent, err := john.SiteBroadcastsGet(ctx, siteapi.SiteBroadcastsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](fixtures.BroadcastDraftID)})
	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateSent, sent.SendState)
	assert.Positive(t, sent.Stats.SentCount)
}
