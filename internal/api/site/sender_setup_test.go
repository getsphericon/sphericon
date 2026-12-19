package site_test

import (
	"net/http"
	"testing"
	"time"
	"uuid"

	ht "github.com/ogen-go/ogen/http"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram/telegramtest"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSenderSetupRecoversCommittedSenderAfterLostReply(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)
	faulty := env.SiteActorVia(t, fixtures.AdminAliceEmail, func(inner ht.Client) ht.Client {
		return lostAccountSetupReply{inner: inner}
	})
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	connection := testhelper.EID[siteapi.EntityId](fixtures.ConnectionAcmeSmtpID)
	req := &siteapi.CreateSenderSetupInput{
		SubmissionId: siteapi.SendingSetupSubmissionID(uuid.New()),
		Sender: siteapi.SiteCreateIntegrationInput{
			Name: siteapi.NewOptName("Recovered sender"), IsDefault: siteapi.NewOptBool(true),
			Config: smtpSenderInput(connection, "recovered@acme.test"),
		},
	}
	post := siteapi.SiteSendingSetupCreateSenderParams{WorkspaceId: workspace}
	_, err := faulty.SiteSendingSetupCreateSender(ctx, req, post)
	require.ErrorIs(t, err, errLostAccountSetupReply)

	outcomeParams := siteapi.SiteSendingSetupOutcomeParams{
		WorkspaceId: workspace, Operation: siteapi.SendingSetupOperationSender, SubmissionId: req.SubmissionId,
	}
	outcome, err := admin.SiteSendingSetupOutcome(ctx, outcomeParams)
	require.NoError(t, err)
	require.Equal(t, siteapi.SendingSetupConnectedSendingSetupOutcomeSum, outcome.OneOf.Type)
	require.Equal(t, connection, outcome.OneOf.SendingSetupConnected.ConnectionId)

	var wg errgroup.Group
	for range 2 {
		wg.Go(func() error {
			retry, err := admin.SiteSendingSetupCreateSender(ctx, req, post)
			if err != nil {
				return err
			}
			assert.Equal(t, outcome, retry)
			return nil
		})
	}
	require.NoError(t, wg.Wait())

	senders, err := owner.SiteIntegrationsList(ctx, siteapi.SiteIntegrationsListParams{WorkspaceId: workspace})
	require.NoError(t, err)
	matches := lo.FilterMap(senders, func(sender siteapi.SiteIntegrationResource, _ int) (siteapi.EntityId, bool) {
		return sender.ID, sender.Name == "Recovered sender"
	})
	defaults := lo.FilterMap(senders, func(sender siteapi.SiteIntegrationResource, _ int) (siteapi.EntityId, bool) {
		return sender.ID, sender.Channel == "email" && sender.IsDefault
	})
	assert.Equal(t, []siteapi.EntityId{outcome.OneOf.SendingSetupConnected.SenderId}, matches)
	assert.Equal(t, matches, defaults)

	changed := *req
	changed.Sender.Name = siteapi.NewOptName("Another sender")
	_, err = admin.SiteSendingSetupCreateSender(ctx, &changed, post)
	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)
	unrelated, err := owner.SiteSendingSetupOutcome(ctx, outcomeParams)
	require.NoError(t, err)
	assert.Equal(t, siteapi.SendingSetupMissingSendingSetupOutcomeSum, unrelated.OneOf.Type)

	_, err = owner.SiteMembershipsUpdate(ctx,
		&siteapi.SiteUpdateMembershipInput{Role: siteapi.SiteMembershipRoleMember},
		siteapi.SiteMembershipsUpdateParams{WorkspaceId: workspace, ID: idStr(fixtures.AcmeAdminMembershipID)})
	require.NoError(t, err)
	_, err = admin.SiteSendingSetupOutcome(ctx, outcomeParams)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	_, err = admin.SiteSendingSetupCreateSender(ctx, req, post)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}

func TestUnconfirmedSenderSetupDoesNotRepeatTheWebhookChange(t *testing.T) {
	clock := testhelper.NewClock(time.Now().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithClock(clock.Now))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	account, err := telegramAccount(t, owner, workspace, env.Telegram.AddBot(acmeBotID, acmeBotUsername))
	require.NoError(t, err)
	env.Telegram.LoseWebhookReplyOnce()
	input := &siteapi.CreateSenderSetupInput{
		SubmissionId: siteapi.SendingSetupSubmissionID(uuid.New()),
		Sender:       siteapi.SiteCreateIntegrationInput{Config: telegramInput(account.ID)},
	}
	post := siteapi.SiteSendingSetupCreateSenderParams{WorkspaceId: workspace}
	first, err := owner.SiteSendingSetupCreateSender(ctx, input, post)
	require.NoError(t, err)
	assert.Equal(t, siteapi.SendingSetupUnconfirmedSendingSetupOutcomeSum, first.OneOf.Type)
	require.Equal(t, account.ID, first.OneOf.SendingSetupUnconfirmed.ConnectionId)

	clock.Advance(time.Hour)
	retry, err := owner.SiteSendingSetupCreateSender(ctx, input, post)
	require.NoError(t, err)
	assert.Equal(t, first, retry)

	_, err = owner.SiteSendingSetupOutcome(ctx, siteapi.SiteSendingSetupOutcomeParams{
		WorkspaceId: workspace, Operation: siteapi.SendingSetupOperationSender, SubmissionId: input.SubmissionId,
	})
	require.NoError(t, err)
	require.NotEmpty(t, env.Telegram.RequestsOf(telegramtest.GetWebhookInfo))

	env.Telegram.SetWebhookURL(acmeBotID, "https://example.com/elsewhere")
	clock.Advance(time.Hour)
	conflicting, err := owner.SiteSendingSetupCreateSender(ctx, input, post)
	require.NoError(t, err)
	assert.Equal(t, first, conflicting)

	clock.Advance(24 * time.Hour)
	expired, err := owner.SiteSendingSetupCreateSender(ctx, input, post)
	require.NoError(t, err)
	assert.Equal(t, siteapi.SendingSetupExpiredSendingSetupOutcomeSum, expired.OneOf.Type)

	other := *input
	other.SubmissionId = siteapi.SendingSetupSubmissionID(uuid.New())
	blocked, err := owner.SiteSendingSetupCreateSender(ctx, &other, post)
	require.NoError(t, err)
	assert.Equal(t, siteapi.SendingSetupSenderRequiredSendingSetupOutcomeSum, blocked.OneOf.Type)
	statusPath := siteapi.SiteSendingSetupTelegramRepairStatusParams{WorkspaceId: workspace, ID: account.ID}
	status, err := owner.SiteSendingSetupTelegramRepairStatus(ctx, statusPath)
	require.NoError(t, err)
	assert.True(t, status.Required)

	repairPath := siteapi.SiteSendingSetupTelegramRepairParams{WorkspaceId: workspace, ID: account.ID}
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	_, err = member.SiteSendingSetupTelegramRepair(ctx, &input.Sender, repairPath)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	repair, err := owner.SiteSendingSetupTelegramRepair(ctx, &input.Sender, repairPath)
	require.NoError(t, err)
	assert.Equal(t, first, repair)

	env.Telegram.SetWebhookURL(acmeBotID, "")
	env.Telegram.FailOnce(telegramtest.GetWebhookInfo, telegramtest.Failure{Code: http.StatusBadGateway})
	unavailable, err := owner.SiteSendingSetupTelegramRepair(ctx, &input.Sender, repairPath)
	require.NoError(t, err)
	assert.Equal(t, first, unavailable)

	changed := input.Sender
	changed.Name = siteapi.NewOptName("Different sender")
	_, err = owner.SiteSendingSetupTelegramRepair(ctx, &changed, repairPath)
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	repair, err = owner.SiteSendingSetupTelegramRepair(ctx, &input.Sender, repairPath)
	require.NoError(t, err)
	require.Equal(t, siteapi.SendingSetupConnectedSendingSetupOutcomeSum, repair.OneOf.Type)
	require.Equal(t, account.ID, repair.OneOf.SendingSetupConnected.ConnectionId)

	assert.Equal(t, []bool{true, false}, lo.Map(env.Telegram.RequestsOf(telegramtest.SetWebhook),
		func(req telegramtest.Request, _ int) bool { return req.Bool("drop_pending_updates") },
	))
	senders, err := owner.SiteIntegrationsList(ctx, siteapi.SiteIntegrationsListParams{WorkspaceId: workspace})
	require.NoError(t, err)
	matches := lo.FilterMap(senders, func(sender siteapi.SiteIntegrationResource, _ int) (siteapi.EntityId, bool) {
		config, ok := sender.Config.OneOf.GetConnectedTelegramConfig()
		return sender.ID, ok && config.ConnectionId == account.ID
	})
	assert.Equal(t, []siteapi.EntityId{repair.OneOf.SendingSetupConnected.SenderId}, matches)
	status, err = owner.SiteSendingSetupTelegramRepairStatus(ctx, statusPath)
	require.NoError(t, err)
	assert.False(t, status.Required)
}
