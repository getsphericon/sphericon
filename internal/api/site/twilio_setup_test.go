package site_test

import (
	"net/http"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The account of ConnectionAcmeTwilioSetup, as fixtures/connections.yml stores it.
const (
	setupTwilioAccountSID = "AC00000000000000000000000000985102"
	setupTwilioAuthToken  = "fixtureacmetwiliosetupauthtoken985102"
)

// senderHook is the hook URL of the sender a connected setup outcome made.
func senderHook(t *testing.T, owner *siteapi.Client, workspace siteapi.EntityId, outcome *siteapi.SendingSetupOutcome) string {
	t.Helper()
	require.Equal(t, siteapi.SendingSetupConnectedSendingSetupOutcomeSum, outcome.OneOf.Type)
	row, err := owner.SiteIntegrationsGet(t.Context(), siteapi.SiteIntegrationsGetParams{WorkspaceId: workspace, ID: outcome.OneOf.SendingSetupConnected.SenderId})
	require.NoError(t, err)
	return row.HookUrl
}

// test writes: submit sender setup and repair through the Site API to verify durable recovery.
func TestSiteTwilioSetupRecoversTheAppliedCallback(t *testing.T) {
	clock := testhelper.NewClock(time.Now().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithClock(clock.Now))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	account := env.Twilio.AddAccountOf(setupTwilioAccountSID, setupTwilioAuthToken)
	number := env.Twilio.AddNumber(account, connectedTwilioNumber)
	connection := testhelper.EID[siteapi.EntityId](fixtures.ConnectionAcmeTwilioSetupID)
	input := &siteapi.CreateSenderSetupInput{
		SubmissionId: siteapi.SendingSetupSubmissionID(uuid.New()),
		Sender: siteapi.SiteCreateIntegrationInput{
			Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewConnectedSmsConfigInputSiteCreateIntegrationConfigInputSum(
				siteapi.ConnectedSmsConfigInput{
					ConnectionId: connection,
					Settings:     siteapi.SmsSenderSettings{"senderKind": "number", "from": connectedTwilioNumber},
				},
			)},
		},
	}
	post := siteapi.SiteSendingSetupCreateSenderParams{WorkspaceId: workspace}
	env.Twilio.LoseNumberUpdateReplyOnce(number)
	env.Twilio.FailReadAfterNextUpdate()
	first, err := owner.SiteSendingSetupCreateSender(ctx, input, post)
	require.NoError(t, err)
	require.Equal(t, siteapi.SendingSetupUnconfirmedSendingSetupOutcomeSum, first.OneOf.Type)
	applied := env.Twilio.Webhooks(number).Inbound
	require.NotEmpty(t, applied)

	status, err := owner.SiteSendingSetupRepairStatus(ctx, siteapi.SiteSendingSetupRepairStatusParams{WorkspaceId: workspace, ID: connection})
	require.NoError(t, err)
	assert.True(t, status.Required)
	dependencies, err := owner.SiteConnectionsDependencies(ctx, siteapi.SiteConnectionsDependenciesParams{WorkspaceId: workspace, ID: connection})
	require.NoError(t, err)
	require.Empty(t, dependencies.Senders)
	require.Equal(t, siteapi.ConnectionDeleteBlockerSenders, dependencies.DeleteBlockedBy.Value)
	err = owner.SiteConnectionsDelete(ctx, siteapi.SiteConnectionsDeleteParams{WorkspaceId: workspace, ID: connection})
	testhelper.SiteRefusal(t, err, http.StatusConflict)

	for _, callback := range []string{"", "https://example.com/sms"} {
		env.Twilio.SetNumberCallback(number, callback)
		clock.Advance(time.Hour)
		outcome, err := owner.SiteSendingSetupCreateSender(ctx, input, post)
		require.NoError(t, err)
		assert.Equal(t, first, outcome)
		assert.Equal(t, callback, env.Twilio.Webhooks(number).Inbound)
	}
	repair := siteapi.SiteSendingSetupRepairParams{WorkspaceId: workspace, ID: connection}
	conflict, err := owner.SiteSendingSetupRepair(ctx, &input.Sender, repair)
	require.NoError(t, err)
	assert.Equal(t, first, conflict)
	assert.Equal(t, "https://example.com/sms", env.Twilio.Webhooks(number).Inbound)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	_, err = member.SiteSendingSetupRepair(ctx, &input.Sender, repair)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	env.Twilio.SetNumberCallback(number, applied)
	env.Twilio.FailNumberCallbackReadOnce()
	clock.Advance(time.Hour)
	unavailable, err := owner.SiteSendingSetupCreateSender(ctx, input, post)
	require.NoError(t, err)
	assert.Equal(t, first, unavailable)

	clock.Advance(time.Hour)
	recovered, err := owner.SiteSendingSetupCreateSender(ctx, input, post)
	require.NoError(t, err)
	require.Equal(t, siteapi.SendingSetupConnectedSendingSetupOutcomeSum, recovered.OneOf.Type)

	row, err := owner.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceId: workspace, ID: recovered.OneOf.SendingSetupConnected.SenderId})
	require.NoError(t, err)
	cfg, ok := row.Config.OneOf.GetConnectedSmsConfig()
	require.True(t, ok)
	assert.Equal(t, siteapi.CallbackSetupRegistered, cfg.CallbackSetup)
	assert.Equal(t, applied, row.HookUrl)

	same, err := owner.SiteSendingSetupCreateSender(ctx, input, post)
	require.NoError(t, err)
	assert.Equal(t, recovered, same)

	const secondNumber = "+12025550196"
	second := env.Twilio.AddNumber(account, secondNumber)
	secondInput := *input
	secondInput.SubmissionId = siteapi.SendingSetupSubmissionID(uuid.New())
	secondConfig, ok := secondInput.Sender.Config.OneOf.GetConnectedSmsConfigInput()
	require.True(t, ok)
	secondConfig.Settings = siteapi.SmsSenderSettings{"senderKind": "number", "from": secondNumber}
	secondInput.Sender.Config.OneOf.SetConnectedSmsConfigInput(secondConfig)
	env.Twilio.LoseNumberUpdateReplyOnce(second)
	env.Twilio.FailReadAfterNextUpdate()
	outcome, err := owner.SiteSendingSetupCreateSender(ctx, &secondInput, post)
	require.NoError(t, err)
	require.Equal(t, siteapi.SendingSetupUnconfirmedSendingSetupOutcomeSum, outcome.OneOf.Type)

	env.Twilio.SetNumberCallback(second, "")
	clock.Advance(25 * time.Hour)
	outcome, err = owner.SiteSendingSetupCreateSender(ctx, &secondInput, post)
	require.NoError(t, err)
	assert.Equal(t, siteapi.SendingSetupExpiredSendingSetupOutcomeSum, outcome.OneOf.Type)
	assert.Empty(t, env.Twilio.Webhooks(second).Inbound)

	repaired, err := owner.SiteSendingSetupRepair(ctx, &secondInput.Sender, repair)
	require.NoError(t, err)
	require.Equal(t, siteapi.SendingSetupConnectedSendingSetupOutcomeSum, repaired.OneOf.Type)

	assert.NotEmpty(t, env.Twilio.Webhooks(second).Inbound)
	repairedHook := senderHook(t, owner, workspace, repaired)
	assert.Equal(t, repairedHook, env.Twilio.Webhooks(second).Inbound)
	status, err = owner.SiteSendingSetupRepairStatus(ctx, siteapi.SiteSendingSetupRepairStatusParams{WorkspaceId: workspace, ID: connection})
	require.NoError(t, err)
	assert.False(t, status.Required)

	// A lost reply with a readable assignment recovers in the original request.
	const thirdNumber = "+12025550195"
	third := env.Twilio.AddNumber(account, thirdNumber)
	thirdInput := *input
	thirdInput.SubmissionId = siteapi.SendingSetupSubmissionID(uuid.New())
	secondConfig.Settings = siteapi.SmsSenderSettings{"senderKind": "number", "from": thirdNumber}
	thirdInput.Sender.Config.OneOf.SetConnectedSmsConfigInput(secondConfig)
	env.Twilio.LoseNumberUpdateReplyOnce(third)
	automatic, err := owner.SiteSendingSetupCreateSender(ctx, &thirdInput, post)
	require.NoError(t, err)
	require.Equal(t, siteapi.SendingSetupConnectedSendingSetupOutcomeSum, automatic.OneOf.Type)
	automaticHook := senderHook(t, owner, workspace, automatic)
	assert.Equal(t, automaticHook, env.Twilio.Webhooks(third).Inbound)
}

// test writes: a Messaging Service's lost reply is recovered by reading it, as a number's is.
func TestSiteTwilioSetupRecoversAMessagingServiceByReading(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	account := env.Twilio.AddAccountOf(setupTwilioAccountSID, setupTwilioAuthToken)
	service := env.Twilio.AddMessagingService(account)
	connection := testhelper.EID[siteapi.EntityId](fixtures.ConnectionAcmeTwilioSetupID)
	input := &siteapi.CreateSenderSetupInput{
		SubmissionId: siteapi.SendingSetupSubmissionID(uuid.New()),
		Sender: siteapi.SiteCreateIntegrationInput{
			Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewConnectedSmsConfigInputSiteCreateIntegrationConfigInputSum(
				siteapi.ConnectedSmsConfigInput{ConnectionId: connection, Settings: siteapi.SmsSenderSettings{"senderKind": "service", "from": service}},
			)},
		},
	}
	env.Twilio.LoseNumberUpdateReplyOnce(service)
	outcome, err := owner.SiteSendingSetupCreateSender(ctx, input, siteapi.SiteSendingSetupCreateSenderParams{WorkspaceId: workspace})
	require.NoError(t, err)
	require.Equal(t, siteapi.SendingSetupConnectedSendingSetupOutcomeSum, outcome.OneOf.Type)
	assert.NotEmpty(t, env.Twilio.Webhooks(service).Inbound)
	serviceHook := senderHook(t, owner, workspace, outcome)
	assert.Equal(t, serviceHook, env.Twilio.Webhooks(service).Inbound)
}
