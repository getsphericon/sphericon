package needsattentionreport_test

import (
	"errors"
	"net"
	"testing"

	"github.com/foxcpp/go-mockdns"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/sendingdomainenvelope"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/providers"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
)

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
	recheck := func(t *testing.T) []needsattentionreport.Item {
		t.Helper()
		err := testhelper.Module[*sendingdomains.Module](env).Recheck(t.Context(), s, fixtures.SendingDomainGlobexID)
		require.NoError(t, err)
		items := itemsOf(t, env, fixtures.GlobexID)
		return lo.Filter(items, func(i needsattentionreport.Item, _ int) bool {
			return i.Kind == needsattentionreport.KindSendingDomainEnvelopeBroken
		})
	}
	envelope := env.DB.SendingDomainEnvelope.Query().
		Where(sendingdomainenvelope.SendingDomainID(fixtures.SendingDomainGlobexID), sendingdomainenvelope.IntegrationID(fixtures.IntegrationGlobexSesNoTopicID)).
		OnlyX(t.Context())
	for _, tc := range []struct {
		name     string
		status   providers.MailFromStatus
		behavior providers.MXFailureBehavior
		records  mockdns.Zone
		want     needsattentionreport.Severity
	}{
		{"missing MX", providers.MailFromSuccess, providers.MXFailureFallBack, mockdns.Zone{TXT: spf}, needsattentionreport.SeverityDegraded},
		{"missing SPF", providers.MailFromSuccess, providers.MXFailureFallBack, mockdns.Zone{MX: mx}, needsattentionreport.SeverityDegraded},
		{"SES failed", providers.MailFromFailed, providers.MXFailureReject, healthy, needsattentionreport.SeverityBlocked},
		{"SES temporary failure", providers.MailFromTemporaryFailure, providers.MXFailureFallBack, healthy, needsattentionreport.SeverityDegraded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dns.Zones[host+"."] = tc.records
			env.SES.SetMailFrom(fixtures.SendingDomainGlobexDomain, messaging.MailFrom{Domain: host, Status: tc.status, OnMXFailure: tc.behavior})
			items := recheck(t)
			subjects := lo.Map(items, func(i needsattentionreport.Item, _ int) int64 { return i.Subject.ID })
			require.Equal(t, []int64{envelope.ID}, subjects, "the envelope of the Globex SES Integration")
			assert.Equal(t, tc.want, items[0].Severity)
			assert.Contains(t, items[0].Subject.Name, host)
			dns.Zones[host+"."] = healthy
			env.SES.SetMailFrom(fixtures.SendingDomainGlobexDomain, messaging.MailFrom{Domain: host, Status: providers.MailFromSuccess, OnMXFailure: tc.behavior})
			items = recheck(t)
			assert.Empty(t, items)
		})
	}
	dns.Zones[host+"."] = mockdns.Zone{Err: errors.New("DNS unavailable")}
	env.SES.SetMailFrom(fixtures.SendingDomainGlobexDomain, messaging.MailFrom{Domain: host, Status: providers.MailFromSuccess, OnMXFailure: providers.MXFailureReject})
	unavailable := recheck(t)
	assert.Empty(t, unavailable, "a DNS failure leaves record presence unknown")
	env.SES.SetMailFrom(fixtures.SendingDomainGlobexDomain, messaging.MailFrom{})
	providerDefault := recheck(t)
	assert.Empty(t, providerDefault, "the provider default needs no attention")
	env.SES.SetMailFromErr(errors.New("access denied"))
	unreadable := recheck(t)
	assert.Empty(t, unreadable, "an unreadable identity needs no attention")
}
