//go:build e2e

package e2e

import (
	"strconv"

	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
)

// CreateMailpitIntegration creates the default SMTP Integration pointing at the
// suite's Mailpit, sending as FromName <FromEmail>.
func (w *Workspace) CreateMailpitIntegration() {
	w.t.Helper()
	ctx := w.t.Context()
	account, err := w.api.ConnectionsCreate(ctx, &externalapi.CreateConnectionInput{
		Name: "Mailpit relay", ProviderId: "smtp",
		Authorization: externalapi.ConnectionSettings{
			"host": w.env.mailpit.SMTPHost, "port": strconv.Itoa(w.env.mailpit.SMTPPort),
		},
	}, externalapi.ConnectionsCreateParams{})
	connection := ok[externalapi.ConnectionResourceHeaders](w.t, "create Mailpit Connection", account, err)
	cfg := externalapi.GenericConfigInput{
		Kind: externalapi.GenericConfigInputKindGeneric, ProviderId: "smtp", Channel: externalapi.IntegrationChannelEmail,
		ConnectionId: externalapi.NewOptEntityId(connection.Response.ID),
		Values:       externalapi.SenderValues{"from": w.FromEmail, "fromName": w.FromName},
	}
	res, err := w.api.IntegrationsCreate(ctx, &externalapi.CreateIntegrationInput{
		Name:      "mailpit",
		IsDefault: externalapi.NewOptBool(true),
		Config:    externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewGenericConfigInputCreateIntegrationConfigInputSum(cfg)},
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

	_, err = w.api.SendingDomainsVerify(ctx, externalapi.SendingDomainsVerifyParams{SendingDomainId: sd.ID})
	require.NoError(w.t, err, "verify sending domain") // 202: the check is a job; the poll below is the assertion

	eventually(w.t, func() (bool, error) {
		got, err := w.api.SendingDomainsGet(ctx, externalapi.SendingDomainsGetParams{SendingDomainId: sd.ID})
		return err == nil && got.Verified, err
	}, "Sending domain %s never became verified", w.Domain)
}
