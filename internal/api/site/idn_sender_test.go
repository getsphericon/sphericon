package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const (
	idnDomain      = "bücher.de"
	idnDomainASCII = "xn--bcher-kva.de"
)

// A Broadcast whose From is the Unicode form of a verified Sending domain saves the ASCII form and
// shows it back (ADR 0244, #2023).
func TestSiteEmailBroadcastsUpdateKeepsAnInternationalizedFromInASCII(t *testing.T) {
	env := testhelper.Setup(t)
	ivo := env.SiteActor(t, fixtures.SqIdnOwnerEmail)
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.SqIdnID), BroadcastID: eid(fixtures.BroadcastSqIdnDraftID)}
	form := fakeBroadcastForm(gofakeit.New(1))
	form.SegmentID = siteapi.NewNilEntityID(eid(fixtures.SegmentAllContactsSqIdnID))
	form.IntegrationID = siteapi.NewNilEntityID(eid(fixtures.IntegrationSqIdnEmailID))
	form.FromEmail = "Info@" + idnDomain

	saved, err := ivo.SiteEmailBroadcastsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "info@"+idnDomainASCII, saved.FromEmail)
}

// It sends from the ASCII form, signed with the domain's DKIM key.
func TestSiteBroadcastsSendFromAnInternationalizedDomainSendsFromItsASCIIForm(t *testing.T) {
	env := testhelper.Setup(t)
	ivo := env.SiteActor(t, fixtures.SqIdnOwnerEmail)
	params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.SqIdnID), BroadcastID: eid(fixtures.BroadcastSqIdnFromIdnDraftID)}
	form := &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, fixtures.BroadcastSqIdnFromIdnDraftID))}

	_, err := ivo.SiteBroadcastsSend(t.Context(), form, params)

	require.NoError(t, err)
	env.DeliverQueuedBroadcasts(t)
	sent := env.CustomerMail.Messages()
	from := lo.Map(sent, func(m messaging.EmailMessage, _ int) string { return m.From.String() })
	assert.Equal(t, []string{"info@" + idnDomainASCII}, from)
	require.NotNil(t, sent[0].DKIMKey, "the message is signed")
	assert.Equal(t, idnDomainASCII, sent[0].DKIMKey.Domain)
	recorded, err := scoped.New(env.DB, fixtures.SqIdnID).OutboundMessage().Query().Where(outboundmessage.SendingDomain(idnDomainASCII)).All(t.Context())
	require.NoError(t, err)
	destinations := lo.Map(recorded, func(m *ent.OutboundMessage, _ int) string { return m.Destination })
	recipients := testhelper.MailRecipients(sent)
	assert.Equal(t, recipients, destinations, "the message is recorded under the ASCII domain")
}

func TestSiteTheConfirmationEmailAcceptsTheUnicodeFormOfAVerifiedSendingDomain(t *testing.T) {
	env := testhelper.Setup(t)
	ivo := env.SiteActor(t, fixtures.SqIdnOwnerEmail)
	params := siteapi.SiteWorkspacesSetConfirmationEmailParams{WorkspaceID: eid(fixtures.SqIdnID)}
	form := &siteapi.SiteUpdateConfirmationEmailInput{FromEmail: "hello@" + idnDomain}

	saved, err := ivo.SiteWorkspacesSetConfirmationEmail(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "hello@"+idnDomainASCII, saved.FromEmail)
}

func TestSiteAFromWhoseDomainDoesNotConvertIsRefusedOnItsField(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
	form := fakeBroadcastForm(gofakeit.New(1))
	form.FromEmail = "info@xn--.example"

	_, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(refused.Fields), "fromEmail")
}

// An SMTP Integration's default From, typed in Unicode, is stored and shown back in its ASCII form,
// the form a message goes out with.
func TestSiteIntegrationsCreateKeepsAnInternationalizedSMTPFromInASCII(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteCreateIntegrationInput{Config: smtpSenderInput(eid(fixtures.ConnectionAcmeSmtpID), "Info@"+idnDomain)}

	created, err := john.SiteIntegrationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	config, ok := created.Config.OneOf.GetSiteGenericConfig()
	require.True(t, ok)
	assert.Equal(t, "info@"+idnDomainASCII, config.Values["from"])
	assert.Equal(t, "info@"+idnDomainASCII, config.Address)
}

// One whose domain does not convert is refused on its field.
func TestSiteIntegrationsCreateRefusesAnSMTPFromWhoseDomainDoesNotConvert(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteCreateIntegrationInput{Config: smtpSenderInput(eid(fixtures.ConnectionAcmeSmtpID), "info@xn--.example")}

	_, err := john.SiteIntegrationsCreate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(refused.Fields), "config.values.from")
}

// The removal check counts a Broadcast being sent from the domain, named in its Unicode form or not.
func TestSiteRemovingAnInternationalizedSendingDomainCountsASendFromIt(t *testing.T) {
	env := testhelper.Setup(t)
	ivo := env.SiteActor(t, fixtures.SqIdnOwnerEmail)
	params := siteapi.SiteSendingDomainsDeleteParams{WorkspaceID: eid(fixtures.SqIdnID), SendingDomainID: eid(fixtures.SendingDomainSqIdnID)}

	err := ivo.SiteSendingDomainsDelete(t.Context(), params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	users := usedBy(refused)
	assert.Equal(t, map[siteapi.SiteErrorUsedByKind][]string{siteapi.SiteErrorUsedByKindBroadcast: {fixtures.BroadcastSqIdnSendingName}}, users)
}
