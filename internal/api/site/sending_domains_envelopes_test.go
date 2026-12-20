package site_test

import (
	"errors"
	"net"
	"testing"

	"github.com/foxcpp/go-mockdns"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/integration"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// A Sending domain shows the envelope of each email Integration of the Workspace, where SPF is
// checked, instead of an SPF record of its own (ADR 0184). The SES envelope is what the domain's
// check read of its identity at SES.

// verifyNews runs the check of news.acme.com through /site and returns the domain as it left it.
func verifyNews(t *testing.T, env *testhelper.TestEnv) *siteapi.SendingDomainResource {
	t.Helper()
	// test writes: the Sending domain verification is the operation under test: every caller asserts the records and envelope it shows
	res, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteSendingDomainsVerify(t.Context(), siteapi.SiteSendingDomainsVerifyParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](fixtures.SendingDomainUnverifiedID),
	})
	require.NoError(t, err)
	return res
}

// envelopeOf is the envelope of the Integration id in res; the test fails when there is none.
func envelopeOf(t *testing.T, res *siteapi.SendingDomainResource, id int64) siteapi.SendingDomainEnvelope {
	t.Helper()
	e, ok := lo.Find(res.Envelopes, func(e siteapi.SendingDomainEnvelope) bool {
		return e.IntegrationId == testhelper.EID[siteapi.EntityId](id)
	})
	require.Truef(t, ok, "integration %d has an envelope", id)
	return e
}

func TestSiteSendingDomainShowsACustomMailFromOfSES(t *testing.T) {
	env := testhelper.Setup(t)
	env.SES.SetMailFrom(fixtures.SendingDomainUnverifiedDomain, messaging.MailFrom{
		Domain: "bounce.news.acme.com", Status: providers.MailFromFailed, OnMXFailure: providers.MXFailureReject,
	})

	res := verifyNews(t, env)

	ses := envelopeOf(t, res, fixtures.IntegrationAcmeSesID)
	assert.Equal(t, siteapi.SendingDomainEnvelopeStateCustom, ses.State)
	assert.Equal(t, siteapi.IntegrationProviderGeneric, ses.Provider)
	require.False(t, ses.MailFrom.Null, "a custom envelope carries its MAIL FROM")
	assert.Equal(t, "bounce.news.acme.com", ses.MailFrom.Value.Domain)
	assert.Equal(t, siteapi.MailFromStatusFailed, ses.MailFrom.Value.Status)
	assert.Equal(t, siteapi.MxFailureBehaviorReject, ses.MailFrom.Value.OnMxFailure)
	assert.True(t, ses.PermissionNeeded.Null)
	assert.False(t, ses.CheckedAt.Null, "the check read it")
}

// mailFromRecordTypes are the Types of an envelope's records, in their order.
func mailFromRecordTypes(records []siteapi.MailFromRecord) []siteapi.MailFromRecordType {
	return lo.Map(records, func(r siteapi.MailFromRecord, _ int) siteapi.MailFromRecordType { return r.Type })
}

func TestSiteSendingDomainShowsSESOwnMailFromWithoutACustomOne(t *testing.T) {
	env := testhelper.Setup(t)

	res := verifyNews(t, env)

	ses := envelopeOf(t, res, fixtures.IntegrationAcmeSesID)
	assert.Equal(t, siteapi.SendingDomainEnvelopeStateProviderDefault, ses.State)
	assert.True(t, ses.MailFrom.Null)
	recordTypes := mailFromRecordTypes(ses.Records)
	require.Equal(t, []siteapi.MailFromRecordType{siteapi.MailFromRecordTypeMX, siteapi.MailFromRecordTypeTXT}, recordTypes)
	assert.Equal(t, "mailfrom.news.acme.com", ses.Records[0].Host)
	assert.Equal(t, "10 feedback-smtp.eu-west-1.amazonses.com", ses.Records[0].Value)
	assert.Equal(t, "mailfrom.news.acme.com", ses.Records[1].Host)
	assert.Equal(t, "v=spf1 include:amazonses.com ~all", ses.Records[1].Value)
	assert.True(t, ses.PermissionNeeded.Null)
}

func TestSiteSendingDomainShowsAnEnvelopeSESCredentialsCannotReadAsUnknown(t *testing.T) {
	env := testhelper.Setup(t)
	env.SES.SetMailFromErr(errors.New("AccessDeniedException: not authorized to perform ses:GetEmailIdentity"))

	res := verifyNews(t, env)

	ses := envelopeOf(t, res, fixtures.IntegrationAcmeSesID)
	assert.Equal(t, siteapi.SendingDomainEnvelopeStateUnknown, ses.State)
	assert.Equal(t, "ses:GetEmailIdentity", ses.PermissionNeeded.Value, "the permission it needs is named")
	assert.True(t, ses.MailFrom.Null)
}

func TestSiteSendingDomainShowsAnSMTPRelayAsSetAtItsProviderAndNoTestInbox(t *testing.T) {
	env := testhelper.Setup(t)

	res := verifyNews(t, env)

	smtp := envelopeOf(t, res, fixtures.IntegrationAcmeDefaultID)
	assert.Equal(t, siteapi.SendingDomainEnvelopeStateSetAtProvider, smtp.State)
	assert.Equal(t, siteapi.IntegrationProviderGeneric, smtp.Provider)
	assert.True(t, smtp.MailFrom.Null, "no record for an SMTP relay")
	assert.True(t, smtp.CheckedAt.Null, "an SMTP relay is asked nothing")
	// A Built-in provider's sender, the Test inbox, is a generic one with no Connection.
	builtIn, err := env.DB.Scoped(fixtures.AcmeID).Integration().QueryWithDiscarded().Where(integration.ConnectionIDIsNil()).IDs(t.Context())
	require.NoError(t, err)
	require.NotEmpty(t, builtIn, "Acme keeps a Test inbox, archived")
	for _, e := range res.Envelopes {
		assert.NotContains(t, builtIn, testhelper.Key(e.IntegrationId), "the Test inbox has no envelope")
	}
}

func TestSiteSendingDomainShowsOneEnvelopePerEmailIntegration(t *testing.T) {
	env := testhelper.Setup(t)

	res := verifyNews(t, env)

	require.NotEmpty(t, res.Envelopes)
	ids := map[siteapi.EntityId]bool{}
	for i := range res.Envelopes {
		id := res.Envelopes[i].IntegrationId
		assert.Falsef(t, ids[id], "integration %d has one envelope", id)
		ids[id] = true
	}
	assert.True(t, ids[testhelper.EID[siteapi.EntityId](fixtures.IntegrationAcmeSesID)])
	assert.True(t, ids[testhelper.EID[siteapi.EntityId](fixtures.IntegrationAcmeDefaultID)])
	assert.False(t, ids[testhelper.EID[siteapi.EntityId](fixtures.IntegrationAcmeArchivedID)], "a deleted Integration has none")
}

func TestSiteCustomEnvelopeChecksEachDNSRecord(t *testing.T) {
	for _, tc := range []struct {
		name    string
		zone    mockdns.Zone
		mx, spf bool
	}{
		{name: "both found", zone: mockdns.Zone{MX: []net.MX{{Pref: 20, Host: "Feedback-SMTP.eu-west-1.amazonses.com."}}, TXT: []string{"ownership=proof", "v=spf1 ip4:192.0.2.1 +include:AmazonSES.com ~all"}}, mx: true, spf: true},
		{name: "unreachable include", zone: mockdns.Zone{TXT: []string{"v=spf1 -all include:amazonses.com"}}},
		{name: "malformed policy", zone: mockdns.Zone{TXT: []string{"v=spf1 include:amazonses.com ip4:oops -all"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := dnstest.Resolver(t, map[string]mockdns.Zone{"bounce.news.acme.com.": tc.zone, "news.acme.com.": {TXT: []string{"v=spf1 include:amazonses.com -all"}}})
			env := testhelper.Setup(t, testhelper.WithTXTLookup(r.LookupTXT), testhelper.WithMXLookup(r.LookupMX))
			env.SES.SetMailFrom(fixtures.SendingDomainUnverifiedDomain, messaging.MailFrom{Domain: "bounce.news.acme.com", Status: providers.MailFromSuccess, OnMXFailure: providers.MXFailureFallBack})
			view := verifyNews(t, env)
			e := envelopeOf(t, view, fixtures.IntegrationAcmeSesID)
			recordTypes := mailFromRecordTypes(e.Records)
			require.Equal(t, []siteapi.MailFromRecordType{siteapi.MailFromRecordTypeMX, siteapi.MailFromRecordTypeTXT}, recordTypes)
			assert.Equal(t, "bounce.news.acme.com", e.Records[0].Host)
			assert.Equal(t, "bounce.news.acme.com", e.Records[1].Host)
			assert.False(t, e.Records[0].Found.Null)
			assert.False(t, e.Records[1].Found.Null)
			assert.Equal(t, tc.mx, e.Records[0].Found.Value)
			assert.Equal(t, tc.spf, e.Records[1].Found.Value)
		})
	}
}
