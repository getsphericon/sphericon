package sendingdomains_test

import (
	"net"
	"testing"
	"time"

	"github.com/foxcpp/go-mockdns"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// envelopeAt is the envelope of the Integration id in v; the test fails when there is none.
func envelopeAt(t *testing.T, v sendingdomains.View, id int64) sendingdomains.Envelope {
	t.Helper()
	e, ok := lo.Find(v.Envelopes, func(e sendingdomains.Envelope) bool { return e.IntegrationID == id })
	require.Truef(t, ok, "integration %d has an envelope", id)
	return e
}

// recordKey is a MAIL FROM record's type and host.
func recordKey(r sendingdomains.MailFromRecord, _ int) string { return r.Type + " " + r.Host }

// A later check replaces the envelope an earlier one read, whole: a custom MAIL FROM taken off the
// identity at SES reads as SES's own again, with nothing of the custom one left (ADR 0184).
func TestARecheckReplacesTheEnvelopeTheLastOneRead(t *testing.T) {
	env := testhelper.Setup(t)
	m := domains(env, dnstest.Resolver(t, nil).LookupTXT)
	env.SES.SetMailFrom(fixtures.SendingDomainUnverifiedDomain, messaging.MailFrom{
		Domain: "bounce.news.acme.com", Status: providers.MailFromSuccess, OnMXFailure: providers.MXFailureFallBack,
	})
	first, err := m.Verify(t.Context(), acme(env), fixtures.SendingDomainUnverifiedID)
	require.NoError(t, err)
	custom := envelopeAt(t, first, fixtures.IntegrationAcmeSesID)
	require.Equal(t, sendingdomains.EnvelopeCustom, custom.State)

	env.SES.SetMailFrom(fixtures.SendingDomainUnverifiedDomain, messaging.MailFrom{})
	again, err := m.Verify(t.Context(), acme(env), fixtures.SendingDomainUnverifiedID)
	require.NoError(t, err)

	ses := envelopeAt(t, again, fixtures.IntegrationAcmeSesID)
	assert.Equal(t, sendingdomains.EnvelopeProviderDefault, ses.State)
	assert.Nil(t, ses.MailFrom)
}

// A service that recommends no records, as an SES-compatible one, still says which envelope it
// sends with: its default with nothing to recommend, or the custom MAIL FROM with its status.
func TestAnEnvelopeWithNoRecordsIsReadWithoutThem(t *testing.T) {
	for _, tc := range []struct {
		name     string
		mailFrom messaging.MailFrom
		state    sendingdomains.EnvelopeState
		custom   *messaging.MailFrom
	}{
		{name: "the Provider's default", state: sendingdomains.EnvelopeProviderDefault},
		{
			name:     "a custom MAIL FROM",
			mailFrom: messaging.MailFrom{Domain: "bounce.news.acme.com", Status: providers.MailFromFailed, OnMXFailure: providers.MXFailureReject},
			state:    sendingdomains.EnvelopeCustom,
			custom:   &messaging.MailFrom{Domain: "bounce.news.acme.com", Status: providers.MailFromFailed, OnMXFailure: providers.MXFailureReject},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			m := domains(env, dnstest.Resolver(t, nil).LookupTXT)
			env.SES.SetMailFrom(fixtures.SendingDomainUnverifiedDomain, tc.mailFrom)
			env.SES.SetNoMailFromRecords()

			view, err := m.Verify(t.Context(), acme(env), fixtures.SendingDomainUnverifiedID)
			require.NoError(t, err)

			ses := envelopeAt(t, view, fixtures.IntegrationAcmeSesID)
			assert.Equal(t, tc.state, ses.State)
			assert.Equal(t, tc.custom, ses.MailFrom)
			assert.Empty(t, ses.Records)
		})
	}
}

// A read held back for now says nothing of the envelope (ADR 0351): the job that asked is put off, a
// Member's check still succeeds, and both leave the envelope as last read.
func TestAReadHeldBackKeepsTheEnvelopeLastRead(t *testing.T) {
	env := testhelper.Setup(t)
	m := domains(env, dnstest.Resolver(t, nil).LookupTXT)
	env.SES.SetMailFrom(fixtures.SendingDomainUnverifiedDomain, messaging.MailFrom{
		Domain: "bounce.news.acme.com", Status: providers.MailFromSuccess, OnMXFailure: providers.MXFailureFallBack,
	})
	first, err := m.Verify(t.Context(), acme(env), fixtures.SendingDomainUnverifiedID)
	require.NoError(t, err)
	read := envelopeAt(t, first, fixtures.IntegrationAcmeSesID)
	require.Equal(t, sendingdomains.EnvelopeCustom, read.State)
	env.SES.SetMailFromErr(&providerexecutor.ThrottledError{Wait: 30 * time.Second})

	jobErr := m.ReadEnvelope(t.Context(), acme(env), fixtures.SendingDomainUnverifiedID, fixtures.IntegrationAcmeSesID)
	again, err := m.Verify(t.Context(), acme(env), fixtures.SendingDomainUnverifiedID)

	require.NoError(t, err)
	_, held := providerexecutor.Postponed(jobErr)
	assert.True(t, held, "the job is put off")
	kept := envelopeAt(t, again, fixtures.IntegrationAcmeSesID)
	assert.Equal(t, read, kept)
}

// The Test inbox sends nowhere, so a Workspace that keeps one gets no envelope for it, beside the
// envelopes of its other email Integrations.
func TestAKeptTestInboxHasNoEnvelope(t *testing.T) {
	env := testhelper.Setup(t)

	v, err := testhelper.Module[*sendingdomains.Module](env).Get(t.Context(), scoped.New(env.DB, fixtures.GlobexID), fixtures.SendingDomainGlobexID)
	require.NoError(t, err)

	require.NotEmpty(t, v.Envelopes, "Globex's other email Integrations have envelopes")
	ses := envelopeAt(t, v, fixtures.IntegrationGlobexSesNoTopicID)
	assert.Equal(t, providers.ID("ses"), ses.Provider)
	_, inbox := lo.Find(v.Envelopes, func(e sendingdomains.Envelope) bool { return e.IntegrationID == fixtures.IntegrationGlobexInboxID })
	assert.False(t, inbox, "the kept Test inbox has no envelope")
}

func TestCustomEnvelopeChecksEachDNSRecord(t *testing.T) {
	for _, tc := range []struct {
		name    string
		zone    mockdns.Zone
		mx, spf bool
	}{
		{name: "both found", zone: mockdns.Zone{MX: []net.MX{{Pref: 20, Host: "Feedback-SMTP.eu-west-1.amazonses.com."}}, TXT: []string{"ownership=proof", "v=spf1 ip4:192.0.2.1 +include:AmazonSES.com ~all"}}, mx: true, spf: true},
		{name: "wrong exchanger and unrelated include", zone: mockdns.Zone{MX: []net.MX{{Pref: 10, Host: "other.example."}}, TXT: []string{"v=spf1 include:amazonses.com.example -all"}}},
		{name: "unreachable include", zone: mockdns.Zone{TXT: []string{"v=spf1 -all include:amazonses.com"}}},
		{name: "malformed policy", zone: mockdns.Zone{TXT: []string{"v=spf1 include:amazonses.com ip4:oops -all"}}},
		{name: "negative include", zone: mockdns.Zone{TXT: []string{"v=spf1 -include:amazonses.com include:amazonses.com -all"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := dnstest.Resolver(t, map[string]mockdns.Zone{"bounce.news.acme.com.": tc.zone, "news.acme.com.": {TXT: []string{"v=spf1 include:amazonses.com -all"}}})
			env := testhelper.Setup(t, testhelper.WithTXTLookup(r.LookupTXT), testhelper.WithMXLookup(r.LookupMX))
			env.SES.SetMailFrom(fixtures.SendingDomainUnverifiedDomain, messaging.MailFrom{Domain: "bounce.news.acme.com", Status: providers.MailFromSuccess, OnMXFailure: providers.MXFailureFallBack})
			view, err := testhelper.Module[*sendingdomains.Module](env).Verify(t.Context(), acme(env), fixtures.SendingDomainUnverifiedID)
			require.NoError(t, err)
			e := envelopeAt(t, view, fixtures.IntegrationAcmeSesID)
			records := lo.Map(e.Records, recordKey)
			require.Equal(t, []string{"MX bounce.news.acme.com", "TXT bounce.news.acme.com"}, records)
			require.NotNil(t, e.Records[0].Found)
			require.NotNil(t, e.Records[1].Found)
			assert.Equal(t, tc.mx, *e.Records[0].Found)
			assert.Equal(t, tc.spf, *e.Records[1].Found)
		})
	}
}

func TestRecommendedEnvelopeAvoidsTrackingHost(t *testing.T) {
	env := testhelper.Setup(t)
	view, err := testhelper.Module[*sendingdomains.Module](env).Verify(t.Context(), scoped.New(env.DB, fixtures.GlobexID), fixtures.SendingDomainGlobexID)
	require.NoError(t, err)

	e := envelopeAt(t, view, fixtures.IntegrationGlobexSesNoTopicID)
	records := lo.Map(e.Records, recordKey)
	require.Equal(t, []string{"MX mailfrom2.mail.globex.test", "TXT mailfrom2.mail.globex.test"}, records)
}
