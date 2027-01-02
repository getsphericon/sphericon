package site_test

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/foxcpp/go-mockdns"
	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/ent/sendingdomainenvelope"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingenvelope"
)

// A Sending domain shows the envelope of each email Integration of the Workspace, where SPF is
// checked, instead of an SPF record of its own (ADR 0184). The SES envelope is what the domain's
// check read of its identity at SES.

// verifyNewsParams names the check of news.acme.com.
func verifyNewsParams() siteapi.SiteSendingDomainsVerifyParams {
	return siteapi.SiteSendingDomainsVerifyParams{WorkspaceID: eid(fixtures.AcmeID), SendingDomainID: eid(fixtures.SendingDomainUnverifiedID)}
}

// envelopeOf is the envelope of the Integration id in envelopes; the test fails when there is none.
func envelopeOf(t *testing.T, envelopes []siteapi.SendingDomainEnvelope, id int64) siteapi.SendingDomainEnvelope {
	t.Helper()
	e, ok := lo.Find(envelopes, func(e siteapi.SendingDomainEnvelope) bool { return e.IntegrationID == eid(id) })
	require.Truef(t, ok, "integration %d has an envelope", id)
	return e
}

func TestSiteSendingDomainShowsACustomMailFromOfSES(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	env.SES.SetMailFrom(fixtures.SendingDomainUnverifiedDomain, messaging.MailFrom{
		Domain: "bounce.news.acme.com", Status: providers.MailFromFailed, OnMXFailure: providers.MXFailureReject,
	})

	domain, err := john.SiteSendingDomainsVerify(t.Context(), verifyNewsParams())

	require.NoError(t, err)
	ses := envelopeOf(t, domain.Envelopes, fixtures.IntegrationAcmeSesID)
	assert.Equal(t, siteapi.SendingDomainEnvelopeStateCustom, ses.State)
	assert.Equal(t, "ses", ses.Provider)
	assert.Equal(t, siteapi.NewNilSendingDomainMailFrom(siteapi.SendingDomainMailFrom{
		Domain: "bounce.news.acme.com", Status: siteapi.MailFromStatusFailed, OnMxFailure: siteapi.MxFailureBehaviorReject,
	}), ses.MailFrom)
	assert.True(t, ses.PermissionNeeded.Null)
	assert.False(t, ses.CheckedAt.Null, "the check read it")
	stored, err := env.Unscoped.SendingDomainEnvelope.Query().
		Where(sendingdomainenvelope.SendingDomainID(fixtures.SendingDomainUnverifiedID), sendingdomainenvelope.IntegrationID(fixtures.IntegrationAcmeSesID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, sendingenvelope.Custom, stored.State)
}

func TestSiteSendingDomainShowsSESOwnMailFromWithoutACustomOne(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	domain, err := john.SiteSendingDomainsVerify(t.Context(), verifyNewsParams())

	require.NoError(t, err)
	ses := envelopeOf(t, domain.Envelopes, fixtures.IntegrationAcmeSesID)
	assert.Equal(t, siteapi.SendingDomainEnvelopeStateProviderDefault, ses.State)
	assert.True(t, ses.MailFrom.Null)
	assert.True(t, ses.PermissionNeeded.Null)
	assert.Equal(t, []siteapi.MailFromRecord{
		{Type: siteapi.MailFromRecordTypeMX, Host: "mailfrom.news.acme.com", Value: "10 feedback-smtp.eu-west-1.amazonses.com", Found: siteapi.NewNilBool(false)},
		{Type: siteapi.MailFromRecordTypeTXT, Host: "mailfrom.news.acme.com", Value: "v=spf1 include:amazonses.com ~all", Found: siteapi.NewNilBool(false)},
	}, ses.Records)
}

func TestSiteSendingDomainShowsAnEnvelopeSESCredentialsCannotReadAsUnknown(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	env.SES.SetMailFromErr(errors.New("AccessDeniedException: not authorized to perform ses:GetEmailIdentity"))

	domain, err := john.SiteSendingDomainsVerify(t.Context(), verifyNewsParams())

	require.NoError(t, err)
	ses := envelopeOf(t, domain.Envelopes, fixtures.IntegrationAcmeSesID)
	assert.Equal(t, siteapi.SendingDomainEnvelopeStateUnknown, ses.State)
	assert.Equal(t, siteapi.NewNilString("ses:GetEmailIdentity"), ses.PermissionNeeded, "the permission it needs is named")
	assert.True(t, ses.MailFrom.Null)
	stored, err := env.Unscoped.SendingDomainEnvelope.Query().
		Where(sendingdomainenvelope.SendingDomainID(fixtures.SendingDomainUnverifiedID), sendingdomainenvelope.IntegrationID(fixtures.IntegrationAcmeSesID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, sendingenvelope.Unknown, stored.State)
}

func TestSiteSendingDomainShowsAnSMTPRelayAsSetAtItsProvider(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	domain, err := john.SiteSendingDomainsVerify(t.Context(), verifyNewsParams())

	require.NoError(t, err)
	smtp := envelopeOf(t, domain.Envelopes, fixtures.IntegrationAcmeDefaultID)
	assert.Equal(t, siteapi.SendingDomainEnvelopeStateSetAtProvider, smtp.State)
	assert.Equal(t, "smtp", smtp.Provider)
	assert.True(t, smtp.MailFrom.Null, "no record for an SMTP relay")
	assert.True(t, smtp.CheckedAt.Null, "an SMTP relay is asked nothing")
}

func TestSiteCustomEnvelopeChecksEachDNSRecord(t *testing.T) {
	for _, tc := range []struct {
		name    string
		zone    mockdns.Zone
		mx, spf bool
	}{
		{name: "both found", zone: mockdns.Zone{MX: []net.MX{{Pref: 20, Host: "Feedback-SMTP.eu-west-1.amazonses.com."}}, TXT: []string{"ownership=proof", "v=spf1 ip4:192.0.2.1 +include:AmazonSES.com ~all"}}, mx: true, spf: true},
		{name: "wrong exchanger and unrelated include", zone: mockdns.Zone{MX: []net.MX{{Pref: 10, Host: "other.example."}}, TXT: []string{"v=spf1 include:amazonses.com.example -all"}}},
		{name: "unreachable include", zone: mockdns.Zone{TXT: []string{"v=spf1 -all include:amazonses.com"}}},
		{name: "multiple policies", zone: mockdns.Zone{TXT: []string{"v=spf1 include:amazonses.com ~all", "v=spf1 -all"}}},
		{name: "malformed policy", zone: mockdns.Zone{TXT: []string{"v=spf1 include:amazonses.com ip4:oops -all"}}},
		{name: "negative include", zone: mockdns.Zone{TXT: []string{"v=spf1 -include:amazonses.com include:amazonses.com -all"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := dnstest.Resolver(t, map[string]mockdns.Zone{"bounce.news.acme.com.": tc.zone, "news.acme.com.": {TXT: []string{"v=spf1 include:amazonses.com -all"}}})
			env := testhelper.Setup(t, testhelper.WithTXTLookup(r.LookupTXT), testhelper.WithMXLookup(r.LookupMX))
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			env.SES.SetMailFrom(fixtures.SendingDomainUnverifiedDomain, messaging.MailFrom{Domain: "bounce.news.acme.com", Status: providers.MailFromSuccess, OnMXFailure: providers.MXFailureFallBack})

			domain, err := john.SiteSendingDomainsVerify(t.Context(), verifyNewsParams())

			require.NoError(t, err)
			ses := envelopeOf(t, domain.Envelopes, fixtures.IntegrationAcmeSesID)
			assert.Equal(t, []siteapi.MailFromRecord{
				{Type: siteapi.MailFromRecordTypeMX, Host: "bounce.news.acme.com", Value: "10 feedback-smtp.eu-west-1.amazonses.com", Found: siteapi.NewNilBool(tc.mx)},
				{Type: siteapi.MailFromRecordTypeTXT, Host: "bounce.news.acme.com", Value: "v=spf1 include:amazonses.com ~all", Found: siteapi.NewNilBool(tc.spf)},
			}, ses.Records)
		})
	}
}

func TestSiteSendingDomainDoesNotLookUpAnOutOfScopeEnvelope(t *testing.T) {
	const outside = "news.acme.com.outside.example"
	r := dnstest.Resolver(t, nil)
	env := testhelper.Setup(t, testhelper.WithTXTLookup(func(ctx context.Context, name string) ([]string, error) {
		assert.NotEqual(t, outside+".", name)
		return r.LookupTXT(ctx, name)
	}), testhelper.WithMXLookup(func(ctx context.Context, name string) ([]*net.MX, error) {
		assert.NotEqual(t, outside+".", name)
		return r.LookupMX(ctx, name)
	}))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	env.SES.SetMailFrom(fixtures.SendingDomainUnverifiedDomain, messaging.MailFrom{
		Domain: outside, Status: providers.MailFromSuccess, OnMXFailure: providers.MXFailureFallBack,
	})

	domain, err := john.SiteSendingDomainsVerify(t.Context(), verifyNewsParams())

	require.NoError(t, err)
	envelope := envelopeOf(t, domain.Envelopes, fixtures.IntegrationAcmeSesID)
	assert.Equal(t, siteapi.SendingDomainEnvelopeStateUnknown, envelope.State)
	assert.Empty(t, envelope.Records)
}

type envelopeJourneyProvider struct {
	*integrationstest.Email

	envelope *v1.MailFromCheck
}

func (p envelopeJourneyProvider) Provider() providerexec.Provider {
	provider := p.Email.Provider()
	provider.Manifest = p.Manifest()
	provider.Connection = p
	return provider
}

func (p envelopeJourneyProvider) Manifest() *v1.ProviderManifest {
	manifest := p.Email.Manifest()
	manifest.ReadsMailFrom = true
	manifest.MailFromPermission = "read-envelope"
	return manifest
}

func (p envelopeJourneyProvider) CheckConnection(ctx context.Context, req *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	if req.GetEmailDomain() == "" {
		return p.Email.CheckConnection(ctx, req)
	}
	return &v1.CheckConnectionResponse{
		Access: v1.CheckState_CHECK_STATE_AVAILABLE, MailFrom: proto.CloneOf(p.envelope),
	}, nil
}

// papermillExecutor runs the Providers of Papermill's two accounts, embedded or behind a remote
// executor, each with the envelope it reads at its provider.
func papermillExecutor(t *testing.T, remote bool) providerexec.Executor {
	t.Helper()
	const schema = `{"type":"object","required":["mailbox"],"x-identity":["mailbox"],"properties":{"mailbox":{"type":"string"}}}`
	registry := integrationexecutor.NewRegistry()
	paper := envelopeJourneyProvider{
		Email: integrationstest.NewEmail("fixture-paper", schema, false),
		envelope: &v1.MailFromCheck{
			Domain: papermillPaperHost, Status: v1.MailFromStatus_MAIL_FROM_STATUS_FAILED,
			MxFailureBehavior: v1.MxFailureBehavior_MX_FAILURE_BEHAVIOR_REJECT,
			MxTarget:          "mx.paper.example", MxPreference: 25, SpfInclude: "_spf.paper.example",
			RecommendedTxt: "v=spf1 include:_spf.paper.example -all",
		},
	}
	journal := envelopeJourneyProvider{
		Email: integrationstest.NewEmail("fixture-journal", schema, false),
		envelope: &v1.MailFromCheck{
			Domain: papermillJournalHost, Status: v1.MailFromStatus_MAIL_FROM_STATUS_FAILED,
			MxFailureBehavior: v1.MxFailureBehavior_MX_FAILURE_BEHAVIOR_FALL_BACK,
			MxTarget:          "mx.journal.example", MxPreference: 0, SpfInclude: "spf.journal.example",
			RecommendedTxt: "v=spf1 include:spf.journal.example ~all",
		},
	}
	require.NoError(t, registry.Register(paper.Provider()))
	require.NoError(t, registry.Register(journal.Provider()))
	if !remote {
		return registry
	}
	router, err := providerexecutor.New(integrationexecutor.NewRegistry(), map[string]providerexec.Executor{"service": integrationstest.Remote(t, registry)},
		providerexecutor.Policy{Now: time.Now, Routes: map[string]string{paper.ID: "service", journal.ID: "service"}})
	require.NoError(t, err)
	return router
}

const (
	papermillPaperHost   = "paper.news.papermill.test"
	papermillJournalHost = "journal.news.papermill.test"
)

// Each email Integration of the Workspace has one envelope; Papermill's deleted sender has none, and
// neither has its Test inbox, which hands its mail to no provider. The records of an envelope are each
// Provider's own, whichever executor runs its adapter. A lookup that times out leaves the record unjudged.
func TestSiteSendingDomainUsesEachAdaptersRecordsThroughBothExecutors(t *testing.T) {
	for name, remote := range map[string]bool{"embedded": false, "remote": true} {
		t.Run(name, func(t *testing.T) {
			dns := dnstest.Resolver(t, map[string]mockdns.Zone{
				papermillPaperHost + ".": {
					MX:  []net.MX{{Pref: 5, Host: "MX.PAPER.EXAMPLE."}},
					TXT: []string{"v=spf1 +include:_spf.paper.example ~all"},
				},
			})
			lookupMX := func(ctx context.Context, name string) ([]*net.MX, error) {
				if name == papermillJournalHost+"." {
					return nil, &net.DNSError{IsTimeout: true}
				}
				return dns.LookupMX(ctx, name)
			}
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(papermillExecutor(t, remote)), testhelper.WorkspaceMailThroughExecutor(),
				testhelper.WithTXTLookup(dns.LookupTXT), testhelper.WithMXLookup(lookupMX))
			pam := env.SiteActor(t, fixtures.PapermillOwnerEmail)
			params := siteapi.SiteSendingDomainsVerifyParams{WorkspaceID: eid(fixtures.PapermillID), SendingDomainID: eid(fixtures.SendingDomainPapermillID)}

			domain, err := pam.SiteSendingDomainsVerify(t.Context(), params)

			require.NoError(t, err)
			integrationIDs := lo.Map(domain.Envelopes, func(e siteapi.SendingDomainEnvelope, _ int) int64 { return testhelper.Key(e.IntegrationID) })
			require.ElementsMatch(t, []int64{fixtures.IntegrationPapermillPaperID, fixtures.IntegrationPapermillJournalID}, integrationIDs)
			paper := envelopeOf(t, domain.Envelopes, fixtures.IntegrationPapermillPaperID)
			assert.Equal(t, []siteapi.MailFromRecord{
				{Type: siteapi.MailFromRecordTypeMX, Host: papermillPaperHost, Value: "25 mx.paper.example", Found: siteapi.NewNilBool(true)},
				{Type: siteapi.MailFromRecordTypeTXT, Host: papermillPaperHost, Value: "v=spf1 include:_spf.paper.example -all", Found: siteapi.NewNilBool(true)},
			}, paper.Records)
			assert.Equal(t, siteapi.NewNilSendingDomainMailFrom(siteapi.SendingDomainMailFrom{
				Domain: papermillPaperHost, Status: siteapi.MailFromStatusFailed, OnMxFailure: siteapi.MxFailureBehaviorReject,
			}), paper.MailFrom)
			journal := envelopeOf(t, domain.Envelopes, fixtures.IntegrationPapermillJournalID)
			assert.Equal(t, []siteapi.MailFromRecord{
				{Type: siteapi.MailFromRecordTypeMX, Host: papermillJournalHost, Value: "0 mx.journal.example", Found: siteapi.NilBool{Null: true}},
				{Type: siteapi.MailFromRecordTypeTXT, Host: papermillJournalHost, Value: "v=spf1 include:spf.journal.example ~all", Found: siteapi.NewNilBool(false)},
			}, journal.Records)
			assert.Equal(t, siteapi.NewNilSendingDomainMailFrom(siteapi.SendingDomainMailFrom{
				Domain: papermillJournalHost, Status: siteapi.MailFromStatusFailed, OnMxFailure: siteapi.MxFailureBehaviorFallBack,
			}), journal.MailFrom)
		})
	}
}

// offlineEnvelopeExecutor answers no connection check.
type offlineEnvelopeExecutor struct{ providerexec.Executor }

func (offlineEnvelopeExecutor) CheckConnection(context.Context, *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	return nil, errors.New("executor unavailable")
}

// A read of a Sending domain asks no provider: it shows the envelope the last check read (fixtures)
// while the executor is out.
func TestSiteSendingDomainShowsTheLastEnvelopeWhileTheExecutorIsOut(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(offlineEnvelopeExecutor{papermillExecutor(t, false)}))
	pam := env.SiteActor(t, fixtures.PapermillOwnerEmail)
	params := siteapi.SiteSendingDomainsGetParams{WorkspaceID: eid(fixtures.PapermillID), SendingDomainID: eid(fixtures.SendingDomainPapermillID)}

	domain, err := pam.SiteSendingDomainsGet(t.Context(), params)

	require.NoError(t, err)
	paper := envelopeOf(t, domain.Envelopes, fixtures.IntegrationPapermillPaperID)
	assert.Equal(t, []siteapi.MailFromRecord{
		{Type: siteapi.MailFromRecordTypeMX, Host: "old.news.papermill.test", Value: "5 mx.old.example", Found: siteapi.NewNilBool(true)},
		{Type: siteapi.MailFromRecordTypeTXT, Host: "old.news.papermill.test", Value: "v=spf1 include:_spf.old.example -all", Found: siteapi.NewNilBool(false)},
	}, paper.Records)
}
