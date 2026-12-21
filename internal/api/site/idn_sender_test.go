package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/sendingdomain"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const (
	idnDomain      = "bücher.de"
	idnDomainASCII = "xn--bcher-kva.de"
)

// A Broadcast whose From is the Unicode form of a verified Sending domain saves, reviews and sends
// from the ASCII form, signed with the domain's DKIM key (ADR 0244, #2023).
func TestSiteABroadcastFromAnInternationalizedSendingDomainSendsFromItsASCIIForm(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SqIdnOwnerEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityId](fixtures.SqIdnID)
	id := idStr(fixtures.BroadcastSqIdnDraftID)

	saved, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.SqIdnID, fixtures.BroadcastSqIdnDraftID, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Content.FromEmail = "Info@" + idnDomain
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceId: workspaceID, BroadcastId: id})
	require.NoError(t, err)
	assert.Equal(t, "info@"+idnDomainASCII, saved.Content.FromEmail, "shown back in its ASCII form")
	_, err = c.SiteBroadcastsReview(ctx, siteapi.SiteBroadcastsReviewParams{WorkspaceId: workspaceID, BroadcastId: id})
	require.NoError(t, err)
	_, err = c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, fixtures.BroadcastSqIdnDraftID))},
		siteapi.SiteBroadcastsSendParams{WorkspaceId: workspaceID, BroadcastId: id})
	require.NoError(t, err)

	env.DeliverQueuedBroadcasts(t)

	sent := env.CustomerMail.Messages()
	require.NotEmpty(t, sent)
	for _, msg := range sent {
		assert.Equal(t, "info@"+idnDomainASCII, msg.From.String())
		require.NotNil(t, msg.DKIMKey, "the message is signed")
		assert.Equal(t, idnDomainASCII, msg.DKIMKey.Domain)
	}
	rows, err := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.SendingDomain(idnDomainASCII)).All(ctx)
	require.NoError(t, err)
	assert.ElementsMatch(t, testhelper.MailRecipients(sent), lo.Map(rows, func(r *ent.OutboundMessage, _ int) string { return r.Destination }),
		"every message is recorded under the ASCII domain")
}

func TestSiteTheConfirmationEmailAcceptsTheUnicodeFormOfAVerifiedSendingDomain(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SqIdnOwnerEmail)

	saved, err := setUpConfirmationEmailIn(t, c, fixtures.SqIdnID, siteapi.SiteUpdateConfirmationEmailInput{FromEmail: "hello@" + idnDomain})

	require.NoError(t, err)
	assert.Equal(t, "hello@"+idnDomainASCII, saved.FromEmail)
}

func TestSiteAFromWhoseDomainDoesNotConvertIsRefusedOnItsField(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	_, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastDraftID, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Content.FromEmail = "info@xn--.example"
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: idStr(fixtures.BroadcastDraftID)})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/content/fromEmail")
}

// An SMTP Integration's default From, typed in Unicode, is stored and shown back in its ASCII form,
// the form a message goes out with; one whose domain does not convert is refused on its field.
func TestSiteAnSMTPIntegrationsFromOnAnInternationalizedDomainIsKeptInASCII(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)}
	id := siteEmailAccount(t, c, params.WorkspaceId, "smtp",
		siteapi.ConnectionSettings{"host": "smtp.example.com", "port": "587"})
	config := func(from string) siteapi.SiteCreateIntegrationConfigInput {
		return smtpSenderInput(id, from)
	}

	created, err := c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{Config: config("Info@" + idnDomain)}, params)
	require.NoError(t, err)
	got, ok := created.Config.OneOf.GetSiteGenericConfig()
	require.True(t, ok)
	assert.Equal(t, "info@"+idnDomainASCII, got.Values["from"])
	assert.Equal(t, "info@"+idnDomainASCII, got.Address)

	_, err = c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{Config: config("info@xn--.example")}, params)
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/config/values/from")
}

// The removal check counts a live send whose From was typed in the Unicode form of the domain.
func TestSiteRemovingAnInternationalizedSendingDomainCountsASendFromItsUnicodeForm(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SqIdnOwnerEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityId](fixtures.SqIdnID)
	id := idStr(fixtures.BroadcastSqIdnDraftID)
	_, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.SqIdnID, fixtures.BroadcastSqIdnDraftID, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Content.FromEmail = "info@" + idnDomain
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceId: workspaceID, BroadcastId: id})
	require.NoError(t, err)
	_, err = c.SiteBroadcastsReview(ctx, siteapi.SiteBroadcastsReviewParams{WorkspaceId: workspaceID, BroadcastId: id})
	require.NoError(t, err)
	_, err = c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, fixtures.BroadcastSqIdnDraftID))},
		siteapi.SiteBroadcastsSendParams{WorkspaceId: workspaceID, BroadcastId: id})
	require.NoError(t, err)
	domainID := env.Unscoped.SendingDomain.Query().Where(sendingdomain.Domain(idnDomainASCII)).OnlyIDX(ctx)

	refused := testhelper.SiteRefusal(t, deleteSendingDomainOf(t, c, workspaceID, domainID), http.StatusConflict)

	assert.Contains(t, usedBy(refused), siteapi.UsedByKindBroadcast)
}
