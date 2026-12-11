//go:build e2e

package e2e

import (
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
)

// CreateMailpitIntegration creates the default SMTP Integration pointing at the
// suite's Mailpit, sending as FromName <FromEmail>.
func (w *Workspace) CreateMailpitIntegration() {
	w.t.Helper()
	cfg := externalapi.SmtpConfigInput{
		Kind:     externalapi.SmtpConfigInputKindSMTP,
		Host:     w.env.mailpit.SMTPHost,
		Port:     narrow.Int32(w.env.mailpit.SMTPPort),
		From:     externalapi.EmailAddress(w.FromEmail),
		FromName: externalapi.NewOptNilString(w.FromName),
	}
	res, err := w.api.IntegrationsCreate(w.t.Context(), &externalapi.CreateIntegrationInput{
		Name:      "mailpit",
		IsDefault: externalapi.NewOptBool(true),
		Config:    externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewSmtpConfigInputCreateIntegrationConfigInputSum(cfg)},
	}, externalapi.IntegrationsCreateParams{})
	ok[externalapi.IntegrationResourceHeaders](w.t, "create integration", res, err)
}

// AddVerifiedSendingDomain creates the unique Sending domain, publishes the DKIM and DMARC
// records the API shows for it in the suite's DNS, triggers verification (an asynchronous job)
// and polls until it reads as verified.
func (w *Workspace) AddVerifiedSendingDomain() {
	w.t.Helper()
	ctx := w.t.Context()
	res, err := w.api.SendingDomainsCreate(ctx, &externalapi.CreateSendingDomainInput{Domain: w.Domain}, externalapi.SendingDomainsCreateParams{})
	sd := ok[externalapi.SendingDomainResourceHeaders](w.t, "create sending domain", res, err).Response
	for _, record := range []externalapi.DnsRecord{sd.DkimRecord, sd.DmarcRecord} {
		require.NoError(w.t, w.env.dns.PublishTXT(record.Host, record.Value))
	}

	_, err = w.api.SendingDomainsVerify(ctx, externalapi.SendingDomainsVerifyParams{ID: sd.ID})
	require.NoError(w.t, err, "verify sending domain") // 202: the check is a job; the poll below is the assertion

	eventually(w.t, func() (bool, error) {
		got, err := w.api.SendingDomainsGet(ctx, externalapi.SendingDomainsGetParams{ID: sd.ID})
		return err == nil && got.Response.Verified, err
	}, "Sending domain %s never became verified", w.Domain)
}
