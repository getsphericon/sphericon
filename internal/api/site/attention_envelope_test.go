package site_test

import (
	"errors"
	"net"
	"strings"
	"testing"

	"github.com/foxcpp/go-mockdns"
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
	domain := env.DB.SendingDomain.GetX(ctx, fixtures.SendingDomainVerifiedID)
	zone.PublishTXT(t, domain.DkimSelector+"._domainkey."+domain.Domain, domain.DkimPublicKey)
	env.DB.Integration.UpdateOneID(fixtures.IntegrationAcmeSesID).SetEnabled(true).ExecX(ctx)
	env.SES.SetMailFrom(domain.Domain, messaging.MailFrom{
		Domain: "bounce.mail.acme.com", Status: providers.MailFromFailed, OnMXFailure: providers.MXFailureReject,
	})
	require.NoError(t, testhelper.Module[*sendingdomains.Module](env).Recheck(ctx, s, domain.ID))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	items := attentionOf(t, john, fixtures.AcmePublicID)
	item, ok := lo.Find(items, func(i siteapi.SiteAttentionItem) bool {
		return i.Kind == siteapi.SiteAttentionKindSendingDomainEnvelopeBroken && strings.Contains(i.Subject.Value.Name, fixtures.IntegrationAcmeSesName)
	})
	require.True(t, ok)
	assert.Equal(t, siteapi.SiteAttentionSeverityBlocked, item.Severity)

	env.DB.Broadcast.UpdateOneID(fixtures.BroadcastDraftID).SetIntegrationID(fixtures.IntegrationAcmeSesID).SetFromEmail("hello@" + domain.Domain).ExecX(ctx)
	_, err := john.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, fixtures.BroadcastDraftID))}, siteapi.SiteBroadcastsSendParams{WorkspaceId: fixtures.AcmePublicID, ID: fixtures.BroadcastDraftID})
	require.NoError(t, err)
	env.DeliverQueuedBroadcasts(t)
	sent, err := john.SiteBroadcastsGet(ctx, siteapi.SiteBroadcastsGetParams{WorkspaceId: fixtures.AcmePublicID, ID: fixtures.BroadcastDraftID})
	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastStatusSent, sent.Status)
	assert.Positive(t, sent.Stats.SentCount)
}

// Globex has one SES Integration, one SMTP relay and a Test inbox. Only the SES Integration
// with a confirmed custom envelope failure needs attention, until its next healthy check.
func TestRecheckTracksBrokenEnvelopes(t *testing.T) {
	const host = "bounce.mail.globex.test"
	mx := []net.MX{{Pref: 10, Host: "feedback-smtp.eu-west-1.amazonses.com."}}
	spf := []string{"v=spf1 include:amazonses.com ~all"}
	healthy := mockdns.Zone{MX: mx, TXT: spf}
	dns := mockdns.Resolver{Zones: map[string]mockdns.Zone{}}
	env := testhelper.Setup(t, testhelper.WithTXTLookup(dns.LookupTXT), testhelper.WithMXLookup(dns.LookupMX))
	s := env.DB.Scoped(fixtures.GlobexID)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	recheck := func(t *testing.T) []siteapi.SiteAttentionItem {
		t.Helper()
		require.NoError(t, testhelper.Module[*sendingdomains.Module](env).Recheck(t.Context(), s, fixtures.SendingDomainGlobexID))
		return lo.Filter(attentionOf(t, jane, fixtures.GlobexPublicID), func(i siteapi.SiteAttentionItem, _ int) bool {
			return i.Kind == siteapi.SiteAttentionKindSendingDomainEnvelopeBroken
		})
	}
	for _, tc := range []struct {
		name     string
		status   providers.MailFromStatus
		behavior providers.MXFailureBehavior
		records  mockdns.Zone
		want     siteapi.SiteAttentionSeverity
	}{
		{"missing MX", providers.MailFromSuccess, providers.MXFailureFallBack, mockdns.Zone{TXT: spf}, siteapi.SiteAttentionSeverityDegraded},
		{"missing SPF", providers.MailFromSuccess, providers.MXFailureFallBack, mockdns.Zone{MX: mx}, siteapi.SiteAttentionSeverityDegraded},
		{"SES failed", providers.MailFromFailed, providers.MXFailureReject, healthy, siteapi.SiteAttentionSeverityBlocked},
		{"SES temporary failure", providers.MailFromTemporaryFailure, providers.MXFailureFallBack, healthy, siteapi.SiteAttentionSeverityDegraded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dns.Zones[host+"."] = tc.records
			env.SES.SetMailFrom(fixtures.SendingDomainGlobexDomain, messaging.MailFrom{Domain: host, Status: tc.status, OnMXFailure: tc.behavior})
			items := recheck(t)
			require.Len(t, items, 1)
			assert.Equal(t, tc.want, items[0].Severity)
			assert.Contains(t, items[0].Subject.Value.Name, host)
			dns.Zones[host+"."] = healthy
			env.SES.SetMailFrom(fixtures.SendingDomainGlobexDomain, messaging.MailFrom{Domain: host, Status: providers.MailFromSuccess, OnMXFailure: tc.behavior})
			assert.Empty(t, recheck(t))
		})
	}
	dns.Zones[host+"."] = mockdns.Zone{Err: errors.New("DNS unavailable")}
	env.SES.SetMailFrom(fixtures.SendingDomainGlobexDomain, messaging.MailFrom{Domain: host, Status: providers.MailFromSuccess, OnMXFailure: providers.MXFailureReject})
	assert.Empty(t, recheck(t), "a DNS failure leaves record presence unknown")
	env.SES.SetMailFrom(fixtures.SendingDomainGlobexDomain, messaging.MailFrom{})
	assert.Empty(t, recheck(t), "the provider default needs no attention")
	env.SES.SetMailFromErr(errors.New("access denied"))
	assert.Empty(t, recheck(t), "an unreadable identity needs no attention")
}
