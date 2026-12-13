package site_test

import (
	"net/http"
	"testing"
	"time"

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
	idnDomain      = "пример.рф"
	idnDomainASCII = "xn--e1afmkfd.xn--p1ai"
)

// verifyAcmeIDNDomain adds the internationalized Sending domain to Acme and marks it verified.
func verifyAcmeIDNDomain(t *testing.T, env *testhelper.TestEnv, c *siteapi.Client) {
	t.Helper()
	created, err := c.SiteSendingDomainsCreate(t.Context(), &siteapi.CreateSendingDomainInput{Domain: idnDomain},
		siteapi.SiteSendingDomainsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	require.Equal(t, idnDomainASCII, created.Domain)
	env.Unscoped.SendingDomain.Update().Where(sendingdomain.Domain(idnDomainASCII)).SetVerifiedAt(time.Now()).ExecX(t.Context())
}

// A Broadcast whose From is the Unicode form of a verified Sending domain saves, reviews and sends
// from the ASCII form, signed with the domain's DKIM key (ADR 0244, #2023).
func TestSiteABroadcastFromAnInternationalizedSendingDomainSendsFromItsASCIIForm(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	verifyAcmeIDNDomain(t, env, c)
	workspaceID := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	id := idStr(fixtures.BroadcastDraftID)

	saved, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastDraftID, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Content.FromEmail = "Info@" + idnDomain
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceId: workspaceID, ID: id})
	require.NoError(t, err)
	assert.Equal(t, "info@"+idnDomainASCII, saved.Content.FromEmail, "shown back in its ASCII form")
	_, err = c.SiteBroadcastsReview(ctx, siteapi.SiteBroadcastsReviewParams{WorkspaceId: workspaceID, ID: id})
	require.NoError(t, err)
	_, err = c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, fixtures.BroadcastDraftID))},
		siteapi.SiteBroadcastsSendParams{WorkspaceId: workspaceID, ID: id})
	require.NoError(t, err)

	env.DeliverQueuedBroadcasts(t)

	sent := env.CustomerMail.Messages()
	require.NotEmpty(t, sent)
	for _, msg := range sent {
		assert.Equal(t, "info@"+idnDomainASCII, msg.From)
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
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	verifyAcmeIDNDomain(t, env, c)

	saved, err := setUpConfirmationEmail(t, c, siteapi.SiteUpdateConfirmationEmailInput{FromEmail: "hello@" + idnDomain})

	require.NoError(t, err)
	assert.Equal(t, "hello@"+idnDomainASCII, saved.FromEmail)
}

func TestSiteAFromWhoseDomainDoesNotConvertIsRefusedOnItsField(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	_, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastDraftID, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Content.FromEmail = "info@xn--.example"
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: idStr(fixtures.BroadcastDraftID)})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/content/fromEmail")
}
