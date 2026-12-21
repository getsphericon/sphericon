package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteSenderSetupTestSendsToTheUserThroughTheSelectedIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	res, err := c.SiteIntegrationsTestSend(t.Context(), siteapi.SiteIntegrationsTestSendParams{
		WorkspaceID:   acme(),
		IntegrationID: idStr(fixtures.IntegrationAcmeGenericAID),
	})

	require.NoError(t, err)
	assert.Equal(t, siteapi.TestSendSenderIntegration, res.Sender)
	assert.False(t, res.Captured)
	sent := env.CustomerMail.Messages()
	require.Equal(t, []string{fixtures.OwnerJohnEmail}, testhelper.MailRecipients(sent))
	assert.Equal(t, "[Test] Sender setup", sent[0].Subject)
	assert.Empty(t, env.SystemMail.Messages())
	checklist := readSetupChecklist(t, c, acme())
	assert.True(t, checklist.CompletedAt.Null)
}

func TestSiteSenderSetupTestIdentifiesTheSystemSenderWithoutVerifiedDNS(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJaneEmail)

	res, err := c.SiteIntegrationsTestSend(t.Context(), siteapi.SiteIntegrationsTestSendParams{
		WorkspaceID:   testhelper.EID[siteapi.EntityID](fixtures.GlobexID),
		IntegrationID: idStr(fixtures.IntegrationGlobexID),
	})

	require.NoError(t, err)
	assert.Equal(t, siteapi.TestSendSenderSystem, res.Sender)
	assert.Equal(t, siteapi.EmailAddress(testhelper.SystemFrom), res.From)
	assert.Empty(t, env.CustomerMail.Messages())
}
