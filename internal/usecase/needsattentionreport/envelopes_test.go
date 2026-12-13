package needsattentionreport_test

import (
	"net"
	"testing"

	"github.com/foxcpp/go-mockdns"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/providers"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
)

// Which envelopes are broken is the sendingdomains module's to test (BrokenEnvelopes). A broken
// envelope is an item named by its MAIL FROM domain and its Integration, as urgent as what SES does
// with the mail meanwhile: a rejection stops it, a fall back to SES's own domain slows it. SES
// failed the MAIL FROM setup in both cases.
func TestABrokenEnvelopeIsAnItemAsUrgentAsWhatSESDoesWithTheMail(t *testing.T) {
	const host = "bounce.mail.globex.test"
	healthy := mockdns.Zone{
		MX:  []net.MX{{Pref: 10, Host: "feedback-smtp.eu-west-1.amazonses.com."}},
		TXT: []string{"v=spf1 include:amazonses.com ~all"},
	}
	for _, tc := range []struct {
		name     string
		behavior providers.MXFailureBehavior
		want     needsattentionreport.Severity
	}{
		{"SES rejects the mail", providers.MXFailureReject, needsattentionreport.SeverityBlocked},
		{"SES falls back to its own domain", providers.MXFailureFallBack, needsattentionreport.SeverityDegraded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dns := mockdns.Resolver{Zones: map[string]mockdns.Zone{host + ".": healthy}}
			env := testhelper.Setup(t, testhelper.WithTXTLookup(dns.LookupTXT), testhelper.WithMXLookup(dns.LookupMX))
			env.SES.SetMailFrom(fixtures.SendingDomainGlobexDomain, messaging.MailFrom{Domain: host, Status: providers.MailFromFailed, OnMXFailure: tc.behavior})
			// test writes: the recheck is the operation under test: a broken envelope must become an item
			require.NoError(t, testhelper.Module[*sendingdomains.Module](env).Recheck(t.Context(), env.DB.Scoped(fixtures.GlobexID), fixtures.SendingDomainGlobexID))

			items := itemsOf(t, env, fixtures.GlobexID)

			item, ok := itemAbout(items, needsattentionreport.KindSendingDomainEnvelopeBroken, fixtures.SendingDomainEnvelopeGlobexSesID)
			require.True(t, ok)
			assert.Equal(t, tc.want, item.Severity)
			assert.Equal(t, &needsattentionreport.Subject{
				Type: needsattentionreport.ObjectSendingDomainEnvelope, ID: fixtures.SendingDomainEnvelopeGlobexSesID,
				Name: host + " (" + fixtures.IntegrationGlobexSesNoTopicName + ")",
			}, item.Subject)
		})
	}
}
