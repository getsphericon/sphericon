package sendingdomains_test

import (
	"errors"
	"net"
	"testing"
	"time"

	"github.com/foxcpp/go-mockdns"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/sendingdomainenvelope"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/providers"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// notBulkReady is the id of each of the Workspace's Sending domains not ready for bulk mail.
func notBulkReady(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []int64 {
	t.Helper()
	domains, err := testhelper.Module[*sendingdomains.Module](env).NotBulkReady(t.Context(), env.DB.Scoped(workspaceID))
	require.NoError(t, err)
	return lo.Map(domains, func(d *ent.SendingDomain, _ int) int64 { return d.ID })
}

// A verified Sending domain whose last DMARC lookup found no record is not ready for bulk mail (ADR
// 0012) until a lookup finds the record. Fixtures: mail.acme.com is verified and its last lookup
// found a record.
func TestAVerifiedDomainWithoutADMARCRecordIsNotBulkReadyUntilOneIsFound(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)
	require.NoError(t, acme.SendingDomain().UpdateOneID(fixtures.SendingDomainVerifiedID).ClearDmarcFoundAt().Exec(t.Context()))
	missing := notBulkReady(t, env, fixtures.AcmeID)
	require.NoError(t, acme.SendingDomain().UpdateOneID(fixtures.SendingDomainVerifiedID).SetDmarcFoundAt(time.Now()).Exec(t.Context()))

	found := notBulkReady(t, env, fixtures.AcmeID)

	assert.Contains(t, missing, int64(fixtures.SendingDomainVerifiedID))
	assert.NotContains(t, found, int64(fixtures.SendingDomainVerifiedID))
}

// Only a verified, kept domain whose DMARC was looked up is judged: a domain whose DMARC lookup
// never ran or never succeeded (a DKIM check alone says nothing of DMARC), an unverified one (a
// lost verification is a problem of its own) and an archived one are not.
// Fixtures: none of Meridian's domains had a DMARC record found. mail.meridian.test is verified and its
// DKIM checked, but its DMARC never looked up; news.meridian.test is looked up but unverified; the
// archived old.meridian.test is verified and looked up.
func TestOnlyALookedUpVerifiedKeptDomainIsJudgedBulkReady(t *testing.T) {
	env := testhelper.Setup(t)

	judged := notBulkReady(t, env, fixtures.MeridianID)

	assert.Empty(t, judged)
}

// Globex has one SES Integration, one SMTP relay and a Test inbox. Only the SES Integration's
// envelope can be broken: by SES's failure of its custom MAIL FROM, or by a confirmed absence of its
// MX or SPF record, until its next healthy check. A record whose lookup failed, SES's own MAIL FROM
// and an identity SES does not let be read break nothing.
func TestRecheckTracksBrokenEnvelopes(t *testing.T) {
	const host = "bounce.mail.globex.test"
	mx := []net.MX{{Pref: 10, Host: "feedback-smtp.eu-west-1.amazonses.com."}}
	spf := []string{"v=spf1 include:amazonses.com ~all"}
	healthy := mockdns.Zone{MX: mx, TXT: spf}
	dns := mockdns.Resolver{Zones: map[string]mockdns.Zone{}}
	env := testhelper.Setup(t, testhelper.WithTXTLookup(dns.LookupTXT), testhelper.WithMXLookup(dns.LookupMX))
	s := env.DB.Scoped(fixtures.GlobexID)
	domains := testhelper.Module[*sendingdomains.Module](env)
	recheck := func(t *testing.T) []sendingdomains.BrokenEnvelope {
		t.Helper()
		require.NoError(t, domains.Recheck(t.Context(), s, fixtures.SendingDomainGlobexID))
		broken, err := domains.BrokenEnvelopes(t.Context(), s)
		require.NoError(t, err)
		return broken
	}
	envelope := env.DB.SendingDomainEnvelope.Query().
		Where(sendingdomainenvelope.SendingDomainID(fixtures.SendingDomainGlobexID), sendingdomainenvelope.IntegrationID(fixtures.IntegrationGlobexSesNoTopicID)).
		OnlyX(t.Context())
	for _, tc := range []struct {
		name     string
		status   providers.MailFromStatus
		behavior providers.MXFailureBehavior
		records  mockdns.Zone
	}{
		{"missing MX", providers.MailFromSuccess, providers.MXFailureFallBack, mockdns.Zone{TXT: spf}},
		{"missing SPF", providers.MailFromSuccess, providers.MXFailureFallBack, mockdns.Zone{MX: mx}},
		{"SES failed", providers.MailFromFailed, providers.MXFailureReject, healthy},
		{"SES temporary failure", providers.MailFromTemporaryFailure, providers.MXFailureFallBack, healthy},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dns.Zones[host+"."] = tc.records
			env.SES.SetMailFrom(fixtures.SendingDomainGlobexDomain, messaging.MailFrom{Domain: host, Status: tc.status, OnMXFailure: tc.behavior})
			broken := recheck(t)
			assert.Equal(t, []sendingdomains.BrokenEnvelope{{
				ID: envelope.ID, MailFromDomain: host, IntegrationName: fixtures.IntegrationGlobexSesNoTopicName, OnMXFailure: tc.behavior,
			}}, broken, "the envelope of the Globex SES Integration")
			dns.Zones[host+"."] = healthy
			env.SES.SetMailFrom(fixtures.SendingDomainGlobexDomain, messaging.MailFrom{Domain: host, Status: providers.MailFromSuccess, OnMXFailure: tc.behavior})
			healed := recheck(t)
			assert.Empty(t, healed)
		})
	}
	dns.Zones[host+"."] = mockdns.Zone{Err: errors.New("DNS unavailable")}
	env.SES.SetMailFrom(fixtures.SendingDomainGlobexDomain, messaging.MailFrom{Domain: host, Status: providers.MailFromSuccess, OnMXFailure: providers.MXFailureReject})
	unavailable := recheck(t)
	assert.Empty(t, unavailable, "a DNS failure leaves record presence unknown")
	env.SES.SetMailFrom(fixtures.SendingDomainGlobexDomain, messaging.MailFrom{})
	providerDefault := recheck(t)
	assert.Empty(t, providerDefault, "the provider default is not broken")
	env.SES.SetMailFromErr(errors.New("access denied"))
	unreadable := recheck(t)
	assert.Empty(t, unreadable, "an unreadable identity is not broken")
}
