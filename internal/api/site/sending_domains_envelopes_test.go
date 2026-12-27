package site_test

import (
	"context"
	"errors"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/foxcpp/go-mockdns"
	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/ent/integration"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// A Sending domain shows the envelope of each email Integration of the Workspace, where SPF is
// checked, instead of an SPF record of its own (ADR 0184). The SES envelope is what the domain's
// check read of its identity at SES.

// verifyNews runs the check of news.acme.com through /ui and returns the domain as it left it.
func verifyNews(t *testing.T, env *testhelper.TestEnv) *siteapi.SendingDomainResource {
	t.Helper()
	// test writes: the Sending domain verification is the operation under test: every caller asserts the records and envelope it shows
	res, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteSendingDomainsVerify(t.Context(), siteapi.SiteSendingDomainsVerifyParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), SendingDomainID: testhelper.EID[siteapi.EntityID](fixtures.SendingDomainUnverifiedID),
	})
	require.NoError(t, err)
	return res
}

// envelopeOf is the envelope of the Integration id in res; the test fails when there is none.
func envelopeOf(t *testing.T, res *siteapi.SendingDomainResource, id int64) siteapi.SendingDomainEnvelope {
	t.Helper()
	e, ok := lo.Find(res.Envelopes, func(e siteapi.SendingDomainEnvelope) bool {
		return e.IntegrationID == testhelper.EID[siteapi.EntityID](id)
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
	assert.Equal(t, "ses", ses.Provider)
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
	assert.Equal(t, "smtp", smtp.Provider)
	assert.True(t, smtp.MailFrom.Null, "no record for an SMTP relay")
	assert.True(t, smtp.CheckedAt.Null, "an SMTP relay is asked nothing")
	// A Built-in provider's sender, the Test inbox, is a generic one with no Connection.
	builtIn, err := env.DB.Scoped(fixtures.AcmeID).Integration().QueryWithDiscarded().Where(integration.ConnectionIDIsNil()).IDs(t.Context())
	require.NoError(t, err)
	require.NotEmpty(t, builtIn, "Acme keeps a Test inbox, archived")
	for _, e := range res.Envelopes {
		assert.NotContains(t, builtIn, testhelper.Key(e.IntegrationID), "the Test inbox has no envelope")
	}
}

func TestSiteSendingDomainShowsOneEnvelopePerEmailIntegration(t *testing.T) {
	env := testhelper.Setup(t)

	res := verifyNews(t, env)

	require.NotEmpty(t, res.Envelopes)
	ids := map[siteapi.EntityID]bool{}
	for i := range res.Envelopes {
		id := res.Envelopes[i].IntegrationID
		assert.Falsef(t, ids[id], "integration %d has one envelope", id)
		ids[id] = true
	}
	assert.True(t, ids[testhelper.EID[siteapi.EntityID](fixtures.IntegrationAcmeSesID)])
	assert.True(t, ids[testhelper.EID[siteapi.EntityID](fixtures.IntegrationAcmeDefaultID)])
	assert.False(t, ids[testhelper.EID[siteapi.EntityID](fixtures.IntegrationAcmeArchivedID)], "a deleted Integration has none")
}

func TestSiteCustomEnvelopeChecksEachDNSRecord(t *testing.T) {
	for _, tc := range []struct {
		name    string
		zone    mockdns.Zone
		mx, spf bool
	}{
		{name: "both found", zone: mockdns.Zone{MX: []net.MX{{Pref: 20, Host: "Feedback-SMTP.eu-west-1.amazonses.com."}}, TXT: []string{"ownership=proof", "v=spf1 ip4:192.0.2.1 +include:AmazonSES.com ~all"}}, mx: true, spf: true},
		{name: "unreachable include", zone: mockdns.Zone{TXT: []string{"v=spf1 -all include:amazonses.com"}}},
		{name: "multiple policies", zone: mockdns.Zone{TXT: []string{"v=spf1 include:amazonses.com ~all", "v=spf1 -all"}}},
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
	env.SES.SetMailFrom(fixtures.SendingDomainUnverifiedDomain, messaging.MailFrom{
		Domain: outside, Status: providers.MailFromSuccess, OnMXFailure: providers.MXFailureFallBack,
	})

	envelope := envelopeOf(t, verifyNews(t, env), fixtures.IntegrationAcmeSesID)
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

type envelopeJourneyExecutor struct {
	*providerexecutor.Router

	offline atomic.Bool
}

func (e *envelopeJourneyExecutor) ListProviders(ctx context.Context) ([]*v1.ProviderManifest, error) {
	if e.offline.Load() {
		return nil, errors.New("executor unavailable")
	}
	return e.Router.ListProviders(ctx)
}

func (e *envelopeJourneyExecutor) CheckConnection(ctx context.Context, req *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	if e.offline.Load() {
		return nil, errors.New("executor unavailable")
	}
	return e.Router.CheckConnection(ctx, req)
}

func newEnvelopeJourneyExecutor(t *testing.T, registry *providerexec.Registry, mode string, routes map[string]string) *envelopeJourneyExecutor {
	t.Helper()
	embedded := registry
	remotes := map[string]providerexec.Executor{}
	policy := providerexecutor.Policy{Now: time.Now}
	if mode == "remote" {
		embedded = providerexec.NewRegistry()
		remotes["service"] = integrationstest.Remote(t, registry)
		policy.Routes = routes
	}
	router, err := providerexecutor.New(embedded, remotes, policy)
	require.NoError(t, err)
	return &envelopeJourneyExecutor{Router: router}
}

func TestSiteSendingDomainUsesEachAdaptersRecordsThroughBothExecutors(t *testing.T) {
	const paperOwner = "paper.news.acme.com"
	const journalOwner = "journal.news.acme.com"
	for _, mode := range []string{"embedded", "remote"} {
		t.Run(mode, func(t *testing.T) {
			registry := providerexec.NewRegistry()
			const schema = `{"type":"object","required":["mailbox"],"x-identity":["mailbox"],"properties":{"mailbox":{"type":"string"}}}`
			paper := envelopeJourneyProvider{
				Email: integrationstest.NewEmail("fixture-paper", schema, false),
				envelope: &v1.MailFromCheck{
					Domain: paperOwner, Status: v1.MailFromStatus_MAIL_FROM_STATUS_FAILED,
					MxFailureBehavior: v1.MxFailureBehavior_MX_FAILURE_BEHAVIOR_REJECT,
					MxTarget:          "mx.paper.example", MxPreference: 25, SpfInclude: "_spf.paper.example",
					RecommendedTxt: "v=spf1 include:_spf.paper.example -all",
				},
			}
			journal := envelopeJourneyProvider{
				Email: integrationstest.NewEmail("fixture-journal", schema, false),
				envelope: &v1.MailFromCheck{
					Domain: journalOwner, Status: v1.MailFromStatus_MAIL_FROM_STATUS_FAILED,
					MxFailureBehavior: v1.MxFailureBehavior_MX_FAILURE_BEHAVIOR_FALL_BACK,
					MxTarget:          "mx.journal.example", MxPreference: 0, SpfInclude: "spf.journal.example",
					RecommendedTxt: "v=spf1 include:spf.journal.example ~all",
				},
			}
			require.NoError(t, registry.Register(paper.Provider()))
			require.NoError(t, registry.Register(journal.Provider()))
			executor := newEnvelopeJourneyExecutor(t, registry, mode, map[string]string{paper.ID: "service", journal.ID: "service"})
			dns := dnstest.Resolver(t, map[string]mockdns.Zone{
				paperOwner + ".": {
					MX:  []net.MX{{Pref: 5, Host: "MX.PAPER.EXAMPLE."}},
					TXT: []string{"v=spf1 +include:_spf.paper.example ~all"},
				},
			})
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor), testhelper.WorkspaceMailThroughExecutor(),
				testhelper.WithTXTLookup(dns.LookupTXT),
				testhelper.WithMXLookup(func(ctx context.Context, name string) ([]*net.MX, error) {
					if name == journalOwner+"." {
						return nil, &net.DNSError{IsTimeout: true}
					}
					return dns.LookupMX(ctx, name)
				}))
			actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
			senders := map[string]int64{}
			for _, provider := range []envelopeJourneyProvider{paper, journal} {
				// test writes: save a sender for each Provider whose distinct records are being checked.
				account, err := actor.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
					Name: siteapi.Name(provider.ID), ProviderID: provider.ID, Authorization: siteapi.ConnectionSettings{"key": "fixture"},
					Sender: firstSenderOf(provider.ID, siteapi.IntegrationChannelEmail, siteapi.SiteSenderValues{"mailbox": "news@mail.acme.com"}),
				}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme()})
				require.NoError(t, err)
				sender := senderOfAccount(t.Context(), t, actor, acme(), account.ID)
				senders[provider.ID] = testhelper.Key(sender.ID)
			}
			checked := verifyNews(t, env)
			paperCheck := envelopeOf(t, checked, senders[paper.ID])
			require.Equal(t, []siteapi.MailFromRecord{
				{Type: siteapi.MailFromRecordTypeMX, Host: paperOwner, Value: "25 mx.paper.example", Found: siteapi.NewNilBool(true)},
				{Type: siteapi.MailFromRecordTypeTXT, Host: paperOwner, Value: "v=spf1 include:_spf.paper.example -all", Found: siteapi.NewNilBool(true)},
			}, paperCheck.Records)
			require.False(t, paperCheck.MailFrom.Null)
			assert.Equal(t, siteapi.MailFromStatusFailed, paperCheck.MailFrom.Value.Status)
			assert.Equal(t, siteapi.MxFailureBehaviorReject, paperCheck.MailFrom.Value.OnMxFailure)
			journalCheck := envelopeOf(t, checked, senders[journal.ID])
			require.Equal(t, []siteapi.MailFromRecord{
				{Type: siteapi.MailFromRecordTypeMX, Host: journalOwner, Value: "0 mx.journal.example", Found: siteapi.NilBool{Null: true}},
				{Type: siteapi.MailFromRecordTypeTXT, Host: journalOwner, Value: "v=spf1 include:spf.journal.example ~all", Found: siteapi.NewNilBool(false)},
			}, journalCheck.Records)
			require.False(t, journalCheck.MailFrom.Null)
			assert.Equal(t, siteapi.MxFailureBehaviorFallBack, journalCheck.MailFrom.Value.OnMxFailure)

			items := attentionOf(t, actor, acme())
			for owner, severity := range map[string]siteapi.AttentionSeverity{
				paperOwner: siteapi.AttentionSeverityBlocked, journalOwner: siteapi.AttentionSeverityDegraded,
			} {
				item, ok := lo.Find(items, func(item siteapi.SiteAttentionItem) bool {
					return item.Kind == siteapi.AttentionKindSendingDomainEnvelopeBroken &&
						strings.HasPrefix(testhelper.AttentionSubjectOf(item.Subject.Value).Name, owner+" (")
				})
				require.True(t, ok, "an attention item for %s", owner)
				assert.Equal(t, severity, item.Severity)
			}

			executor.offline.Store(true)
			saved, err := actor.SiteSendingDomainsGet(t.Context(), siteapi.SiteSendingDomainsGetParams{
				WorkspaceID: acme(), SendingDomainID: testhelper.EID[siteapi.EntityID](fixtures.SendingDomainUnverifiedID),
			})
			require.NoError(t, err)
			assert.Contains(t, saved.Envelopes, paperCheck)
			assert.Contains(t, saved.Envelopes, journalCheck)
		})
	}
}
