package site

import (
	"context"
	"uuid"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

func (h *Handlers) SiteSendingSetupCreateAccount(ctx context.Context, req *siteapi.CreateAccountSetupInput, _ siteapi.SiteSendingSetupCreateAccountParams) (*siteapi.SendingSetupOutcome, error) {
	input := inputs.AccountSetupCreate(req)
	outcome, err := h.Connections.CreateAccountSetup(ctx, workspaceScope(ctx), sendingSetupCaller(ctx, req.SubmissionId), input)
	return accountSetupOutcome(outcome, err)
}

func (h *Handlers) SiteSendingSetupCreateSender(ctx context.Context, req *siteapi.CreateSenderSetupInput, _ siteapi.SiteSendingSetupCreateSenderParams) (*siteapi.SendingSetupOutcome, error) {
	input, err := inputs.IntegrationCreate(&req.Sender)
	if err != nil {
		return nil, err
	}
	outcome, err := h.Integrations.CreateSenderSetup(ctx, workspaceScope(ctx), sendingSetupCaller(ctx, req.SubmissionId), input)
	return accountSetupOutcome(outcome, err)
}

func (h *Handlers) SiteSendingSetupCreateKnownSender(ctx context.Context, req *siteapi.CreateKnownSenderSetupInput, _ siteapi.SiteSendingSetupCreateKnownSenderParams) (*siteapi.SendingSetupOutcome, error) {
	input, err := inputs.KnownSenderSetup(req)
	if err != nil {
		return nil, err
	}
	outcome, err := h.Integrations.CreateKnownSenderSetup(ctx, workspaceScope(ctx), sendingSetupCaller(ctx, req.SubmissionId), input)
	return accountSetupOutcome(outcome, err)
}

func (h *Handlers) SiteSendingSetupOutcome(ctx context.Context, params siteapi.SiteSendingSetupOutcomeParams) (*siteapi.SendingSetupOutcome, error) {
	outcome, err := h.Connections.SetupOutcome(ctx, workspaceScope(ctx), connections.SetupSubmission{
		CallerID: callerMembership(ctx).UserID, Operation: inputs.SendingSetupOperation(params.Operation),
		Key: uuid.UUID(params.SubmissionId),
	})
	return accountSetupOutcome(outcome, err)
}

func sendingSetupCaller(ctx context.Context, id siteapi.SendingSetupSubmissionID) connections.SetupCaller {
	return connections.SetupCaller{CallerID: callerMembership(ctx).UserID, Key: uuid.UUID(id)}
}

func accountSetupOutcome(outcome connections.SetupOutcome, err error) (*siteapi.SendingSetupOutcome, error) {
	if err != nil {
		return nil, err
	}
	return mapper.SendingSetupOutcomeToResource(outcome)
}

func (h *Handlers) SiteSendingSetupTelegramRepairStatus(ctx context.Context, params siteapi.SiteSendingSetupTelegramRepairStatusParams) (*siteapi.TelegramSetupRepairStatus, error) {
	required, err := h.Connections.SetupRepairPending(ctx, workspaceScope(ctx), resources.EntityKey(params.ID), providers.Telegram.ID())
	if err != nil {
		return nil, err
	}
	return &siteapi.TelegramSetupRepairStatus{Required: required}, nil
}

func (h *Handlers) SiteSendingSetupTelegramRepair(ctx context.Context, body *siteapi.SiteCreateIntegrationInput, params siteapi.SiteSendingSetupTelegramRepairParams) (*siteapi.SendingSetupOutcome, error) {
	input, err := inputs.IntegrationCreate(body)
	if err != nil {
		return nil, err
	}
	outcome, err := h.Integrations.RepairTelegramSetup(ctx, workspaceScope(ctx), resources.EntityKey(params.ID), input)
	return accountSetupOutcome(outcome, err)
}

func (h *Handlers) SiteSendingSetupTwilioRepairStatus(ctx context.Context, params siteapi.SiteSendingSetupTwilioRepairStatusParams) (*siteapi.TwilioSetupRepairStatus, error) {
	required, err := h.Connections.SetupRepairPending(ctx, workspaceScope(ctx), resources.EntityKey(params.ID), providers.Twilio.ID())
	if err != nil {
		return nil, err
	}
	return &siteapi.TwilioSetupRepairStatus{Required: required}, nil
}

func (h *Handlers) SiteSendingSetupTwilioRepair(ctx context.Context, body *siteapi.SiteCreateIntegrationInput, params siteapi.SiteSendingSetupTwilioRepairParams) (*siteapi.SendingSetupOutcome, error) {
	input, err := inputs.IntegrationCreate(body)
	if err != nil {
		return nil, err
	}
	outcome, err := h.Integrations.RepairTwilioSetup(ctx, workspaceScope(ctx), resources.EntityKey(params.ID), input)
	return accountSetupOutcome(outcome, err)
}
