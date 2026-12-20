package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
)

func TestSiteSenderSetupTestSendsToTheUserThroughTheSelectedIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	res, err := c.SiteIntegrationsTestSend(t.Context(), siteapi.SiteIntegrationsTestSendParams{
		WorkspaceId: acme(),
		ID:          idStr(fixtures.IntegrationAcmeGenericAID),
	})

	require.NoError(t, err)
	assert.Equal(t, siteapi.TestSendSenderIntegration, res.Sender)
	assert.False(t, res.Captured)
	sent := env.CustomerMail.Messages()
	require.Equal(t, []string{fixtures.OwnerJohnEmail}, testhelper.MailRecipients(sent))
	assert.Equal(t, "[Test] Sender setup", sent[0].Subject)
	assert.Equal(t, inboundadapter.EventPublishing, sent[0].FeedbackAdapter, "Relay A reads SES callbacks, unlike Acme's default")
	assert.Empty(t, env.SystemMail.Messages())
	checklist := readSetupChecklist(t, c, acme())
	assert.True(t, checklist.CompletedAt.Null)
}

func TestSiteSenderSetupTestIdentifiesTheSystemSenderWithoutVerifiedDNS(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJaneEmail)

	res, err := c.SiteIntegrationsTestSend(t.Context(), siteapi.SiteIntegrationsTestSendParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID),
		ID:          idStr(fixtures.IntegrationGlobexID),
	})

	require.NoError(t, err)
	assert.Equal(t, siteapi.TestSendSenderSystem, res.Sender)
	assert.Equal(t, siteapi.EmailAddress(testhelper.SystemFrom), res.From)
	assert.Empty(t, env.CustomerMail.Messages())
}
