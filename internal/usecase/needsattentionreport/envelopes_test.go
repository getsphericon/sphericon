package needsattentionreport_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
)

// Which envelopes are broken is the sendingdomains module's to test (BrokenEnvelopes). A broken
// envelope is an item named by its MAIL FROM domain and its Integration, as urgent as what SES does
// with the mail meanwhile: a rejection stops it, a fall back to SES's own domain slows it. SES
// failed the MAIL FROM setup in both cases.
func TestABrokenEnvelopeIsAnItemAsUrgentAsWhatSESDoesWithTheMail(t *testing.T) {
	for _, tc := range []struct {
		name       string
		envelopeID int64
		host       string
		want       needsattentionreport.Severity
	}{
		{"SES rejects the mail", fixtures.SendingDomainEnvelopeOfBrokenRejectID, "bounce." + fixtures.SendingDomainBrokenRejectDomain, needsattentionreport.SeverityBlocked},
		{"SES falls back to its own domain", fixtures.SendingDomainEnvelopeOfBrokenFallbackID, "bounce." + fixtures.SendingDomainBrokenFallbackDomain, needsattentionreport.SeverityDegraded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)

			items := itemsOf(t, env, fixtures.EnvelopeBrokenID)

			item, ok := itemAbout(items, needsattentionreport.KindSendingDomainEnvelopeBroken, tc.envelopeID)
			require.True(t, ok)
			assert.Equal(t, tc.want, item.Severity)
			assert.Equal(t, &needsattentionreport.Subject{
				Type: needsattentionreport.ObjectSendingDomainEnvelope, ID: tc.envelopeID,
				Name: tc.host + " (" + fixtures.IntegrationEnvelopeBrokenSesName + ")",
			}, item.Subject)
		})
	}
}
