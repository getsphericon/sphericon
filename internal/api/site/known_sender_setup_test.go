package site_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
	"uuid"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	ht "github.com/ogen-go/ogen/http"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram/telegramtest"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestKnownSenderSetupRecoversBothIDsAfterLostReply(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	lost := env.SiteActorVia(t, fixtures.OwnerJohnEmail, func(inner ht.Client) ht.Client {
		return lostAccountSetupReply{inner: inner}
	})
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	req := knownSMTPSenderRequest()
	post := siteapi.SiteSendingSetupCreateKnownSenderParams{WorkspaceId: workspace}
	_, err := lost.SiteSendingSetupCreateKnownSender(ctx, req, post)
	require.ErrorIs(t, err, errLostAccountSetupReply)

	outcome, err := owner.SiteSendingSetupOutcome(ctx, siteapi.SiteSendingSetupOutcomeParams{
		WorkspaceId: workspace, Operation: siteapi.SendingSetupOperationKnownSender, SubmissionId: req.SubmissionId,
	})
	require.NoError(t, err)
	require.Equal(t, siteapi.SendingSetupConnectedSendingSetupOutcomeSum, outcome.OneOf.Type)

	var retries errgroup.Group
	for range 2 {
		retries.Go(func() error {
			retry, err := owner.SiteSendingSetupCreateKnownSender(ctx, req, post)
			if err != nil {
				return err
			}
			assert.Equal(t, outcome, retry)
			return nil
		})
	}
	require.NoError(t, retries.Wait())

	accounts, err := owner.SiteConnectionsList(ctx, siteapi.SiteConnectionsListParams{WorkspaceId: workspace})
	require.NoError(t, err)
	assert.Equal(t, []siteapi.EntityId{outcome.OneOf.SendingSetupConnected.ConnectionId}, lo.FilterMap(accounts, func(account siteapi.ConnectionResource, _ int) (siteapi.EntityId, bool) {
		return account.ID, account.Name == "Recovered relay"
	}))
	senders, err := owner.SiteIntegrationsList(ctx, siteapi.SiteIntegrationsListParams{WorkspaceId: workspace})
	require.NoError(t, err)
	assert.Equal(t, []siteapi.EntityId{outcome.OneOf.SendingSetupConnected.SenderId}, lo.FilterMap(senders, func(sender siteapi.SiteIntegrationResource, _ int) (siteapi.EntityId, bool) {
		return sender.ID, sender.Name == "Recovered sender"
	}))
	saved, found := lo.Find(senders, func(sender siteapi.SiteIntegrationResource) bool {
		return sender.ID == outcome.OneOf.SendingSetupConnected.SenderId
	})
	require.True(t, found)
	config, ok := saved.Config.OneOf.GetSiteConnectedSmtpConfig()
	require.True(t, ok)
	assert.Equal(t, outcome.OneOf.SendingSetupConnected.ConnectionId, config.ConnectionId)
	assert.True(t, saved.IsDefault)

	changed := *req
	changed.Sender.Name = siteapi.NewOptName("Another sender")
	_, err = owner.SiteSendingSetupCreateKnownSender(ctx, &changed, post)
	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)
}

func knownSMTPSenderRequest() *siteapi.CreateKnownSenderSetupInput {
	return &siteapi.CreateKnownSenderSetupInput{
		SubmissionId: siteapi.SendingSetupSubmissionID(uuid.New()),
		Name:         "Recovered relay", ProviderId: "smtp",
		Authorization: smtpAccountSettings("smtp", "relay.example.com", "fixture-password"),
		Sender: siteapi.KnownSenderSetupInput{
			Name: siteapi.NewOptName("Recovered sender"), IsDefault: siteapi.NewOptBool(true),
			Config: siteapi.KnownSenderConfigInput{OneOf: siteapi.NewSetupSmtpSenderConfigKnownSenderConfigInputSum(
				siteapi.SetupSmtpSenderConfig{From: "recovered@acme.test"},
			)},
		},
	}
}

func TestKnownSenderSetupResumesAfterTheAccountCommit(t *testing.T) {
	clock := testhelper.NewClock(time.Now().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithClock(clock.Now))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	req := knownSMTPSenderRequest()
	post := siteapi.SiteSendingSetupCreateKnownSenderParams{WorkspaceId: workspace}
	path := siteapi.SiteSendingSetupOutcomeParams{
		WorkspaceId: workspace, Operation: siteapi.SendingSetupOperationKnownSender, SubmissionId: req.SubmissionId,
	}

	// Interrupt the request between the two commits while the sender waits for the Workspace lock.
	_, release := testhelper.HoldAdvisoryLock(t, env.SQLDB, postgres.WorkspaceKey("workspace", fixtures.AcmeID))
	request, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := owner.SiteSendingSetupCreateKnownSender(request, req, post)
		done <- err
	}()
	var accountID siteapi.EntityId
	require.Eventually(t, func() bool {
		outcome, err := owner.SiteSendingSetupOutcome(ctx, path)
		if err != nil || outcome.OneOf.Type != siteapi.SendingSetupPendingSendingSetupOutcomeSum || !outcome.OneOf.SendingSetupPending.ConnectionId.IsSet() {
			return false
		}
		accountID = outcome.OneOf.SendingSetupPending.ConnectionId.Value
		return true
	}, 5*time.Second, 10*time.Millisecond)
	_, err := owner.SiteSendingSetupCreateKnownSender(ctx, req, post)
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	cancel()
	interrupted := testhelper.Receive(t, done, "the interrupted setup call")
	require.Error(t, interrupted)
	release()

	clock.Advance(time.Hour)
	result, err := owner.SiteSendingSetupOutcome(ctx, path)
	require.NoError(t, err)
	assert.Equal(t, siteapi.SendingSetupRetryableSendingSetupOutcomeSum, result.OneOf.Type)
	assert.Equal(t, accountID, result.OneOf.SendingSetupRetryable.ConnectionId.Value)

	saved, err := owner.SiteSendingSetupCreateKnownSender(ctx, req, post)
	require.NoError(t, err)
	assert.Equal(t, siteapi.SendingSetupConnectedSendingSetupOutcomeSum, saved.OneOf.Type)
	assert.Equal(t, accountID, saved.OneOf.SendingSetupConnected.ConnectionId)

	accounts, err := owner.SiteConnectionsList(ctx, siteapi.SiteConnectionsListParams{WorkspaceId: workspace})
	require.NoError(t, err)
	assert.Equal(t, []siteapi.EntityId{accountID}, lo.FilterMap(accounts, func(account siteapi.ConnectionResource, _ int) (siteapi.EntityId, bool) {
		return account.ID, account.Name == "Recovered relay"
	}))
}

func TestKnownSenderSetupSeparatesCredentialRefusalFromSenderRefusal(t *testing.T) {
	executor := newVerdictExecutor(t)
	executor.verdict = func() (*integrationv1.CheckConnectionResponse, error) {
		return nil, errors.New("provider down")
	}
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithProviderExecutor(executor))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	post := siteapi.SiteSendingSetupCreateKnownSenderParams{WorkspaceId: workspace}
	req := knownSMTPSenderRequest()
	// A valid SMTP sender shape cannot attach to a Connection which only offers SMS.
	req.ProviderId = "vonage"
	req.Authorization = siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "wrong-secret"}
	_, err := owner.SiteSendingSetupCreateKnownSender(ctx, req, post)
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(problem.Errors), "/authorization")

	path := siteapi.SiteSendingSetupOutcomeParams{
		WorkspaceId: workspace, Operation: siteapi.SendingSetupOperationKnownSender, SubmissionId: req.SubmissionId,
	}
	refused, err := owner.SiteSendingSetupOutcome(ctx, path)
	require.NoError(t, err)
	assert.Equal(t, siteapi.SendingSetupRejectedSendingSetupOutcomeSum, refused.OneOf.Type)

	_, err = owner.SiteSendingSetupCreateKnownSender(ctx, req, post)
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	accounts, err := owner.SiteConnectionsList(ctx, siteapi.SiteConnectionsListParams{WorkspaceId: workspace})
	require.NoError(t, err)
	assert.False(t, lo.ContainsBy(accounts, func(account siteapi.ConnectionResource) bool { return account.Name == req.Name }))

	req.SubmissionId = siteapi.SendingSetupSubmissionID(uuid.New())
	req.Authorization["apiSecret"] = "unanswered-check-secret"
	partial, err := owner.SiteSendingSetupCreateKnownSender(ctx, req, post)
	require.NoError(t, err)
	assert.Equal(t, siteapi.SendingSetupSenderRequiredSendingSetupOutcomeSum, partial.OneOf.Type)

	assert.NotEmpty(t, partial.OneOf.SendingSetupSenderRequired.Errors)
	assert.NotContains(t, partial.OneOf.SendingSetupSenderRequired.Errors, "authorization")
	replay, err := owner.SiteSendingSetupCreateKnownSender(ctx, req, post)
	require.NoError(t, err)
	assert.Equal(t, partial, replay)
}

func TestKnownSenderSetupKeepsAnUnconfirmedProviderChange(t *testing.T) {
	clock := testhelper.NewClock(time.Now().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithClock(clock.Now))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	env.Telegram.FailOnce(telegramtest.SetWebhook, telegramtest.Failure{Code: http.StatusBadGateway})
	req := &siteapi.CreateKnownSenderSetupInput{
		SubmissionId: siteapi.SendingSetupSubmissionID(uuid.New()),
		Name:         "Unconfirmed bot", ProviderId: "telegram",
		Authorization: siteapi.ConnectionSettings{"token": env.Telegram.AddBot(acmeBotID, acmeBotUsername)},
		Sender: siteapi.KnownSenderSetupInput{
			Config: siteapi.KnownSenderConfigInput{OneOf: siteapi.NewSetupTelegramSenderConfigKnownSenderConfigInputSum(
				siteapi.SetupTelegramSenderConfig{},
			)},
		},
	}
	post := siteapi.SiteSendingSetupCreateKnownSenderParams{WorkspaceId: workspace}
	first, err := owner.SiteSendingSetupCreateKnownSender(ctx, req, post)
	require.NoError(t, err)
	require.Equal(t, siteapi.SendingSetupUnconfirmedSendingSetupOutcomeSum, first.OneOf.Type)

	clock.Advance(time.Hour)
	retry, err := owner.SiteSendingSetupCreateKnownSender(ctx, req, post)
	require.NoError(t, err)
	assert.Equal(t, first, retry)
	calls := lo.Map(env.Telegram.RequestsOf(telegramtest.SetWebhook), func(req telegramtest.Request, _ int) bool {
		return req.Bool("drop_pending_updates")
	})
	assert.Equal(t, []bool{true}, calls)
}
