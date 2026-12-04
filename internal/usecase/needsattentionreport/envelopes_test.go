package needsattentionreport_test

import (
	"net"
	"testing"

	"github.com/foxcpp/go-mockdns"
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

// Which envelopes are broken is the sendingdomains module's to test (BrokenEnvelopes). A broken
// envelope is an item named by its MAIL FROM domain and its Integration, as urgent as what SES does
// with the mail meanwhile: a rejection stops it, a fall back to SES's own domain slows it.
func TestABrokenEnvelopeIsAnItemAsUrgentAsWhatSESDoesWithTheMail(t *testing.T) {
	const host = "bounce.mail.globex.test"
	healthy := mockdns.Zone{
		MX:  []net.MX{{Pref: 10, Host: "feedback-smtp.eu-west-1.amazonses.com."}},
		TXT: []string{"v=spf1 include:amazonses.com ~all"},
	}
	for _, tc := range []struct {
		name     string
		status   providers.MailFromStatus
		behavior providers.MXFailureBehavior
		want     needsattentionreport.Severity
	}{
		{"SES rejects the mail", providers.MailFromFailed, providers.MXFailureReject, needsattentionreport.SeverityBlocked},
		{"SES falls back to its own domain", providers.MailFromTemporaryFailure, providers.MXFailureFallBack, needsattentionreport.SeverityDegraded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dns := mockdns.Resolver{Zones: map[string]mockdns.Zone{host + ".": healthy}}
			env := testhelper.Setup(t, testhelper.WithTXTLookup(dns.LookupTXT), testhelper.WithMXLookup(dns.LookupMX))
			env.SES.SetMailFrom(fixtures.SendingDomainGlobexDomain, messaging.MailFrom{Domain: host, Status: tc.status, OnMXFailure: tc.behavior})
			require.NoError(t, testhelper.Module[*sendingdomains.Module](env).Recheck(t.Context(), env.DB.Scoped(fixtures.GlobexID), fixtures.SendingDomainGlobexID))
			envelope := env.DB.SendingDomainEnvelope.Query().
				Where(sendingdomainenvelope.SendingDomainID(fixtures.SendingDomainGlobexID), sendingdomainenvelope.IntegrationID(fixtures.IntegrationGlobexSesNoTopicID)).
				OnlyX(t.Context())

			items := itemsOf(t, env, fixtures.GlobexID)

			item, ok := itemAbout(items, needsattentionreport.KindSendingDomainEnvelopeBroken, envelope.ID)
			require.True(t, ok)
			assert.Equal(t, tc.want, item.Severity)
			assert.Equal(t, &needsattentionreport.Subject{
				Type: needsattentionreport.ObjectSendingDomainEnvelope, ID: envelope.ID,
				Name: host + " (" + fixtures.IntegrationGlobexSesNoTopicName + ")",
			}, item.Subject)
		})
	}
}
