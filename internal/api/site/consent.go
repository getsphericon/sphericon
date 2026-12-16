package site

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
)

// SitePublicConfirmationsPerform is the double opt-in confirmation page's button
// (ADR 0013): the one place a confirmation is performed.
func (h *Handlers) SitePublicConfirmationsPerform(ctx context.Context, params siteapi.SitePublicConfirmationsPerformParams) error {
	target, proof, err := h.Tracker.VerifyConfirmation(params.Token)
	if err != nil {
		return err
	}
	if err := h.Confirmations.RecordConfirmation(ctx, h.Workspaces.LinkScope(target.WorkspaceID), target, proof); err != nil {
		return fmt.Errorf("record confirmation: %w", err)
	}
	return nil
}

// SitePublicConfirmationsRead is what the confirmation page of a link shows (ADR 0013): whether it
// has expired, and its Workspace's name and Brand kit as they stand.
func (h *Handlers) SitePublicConfirmationsRead(ctx context.Context, params siteapi.SitePublicConfirmationsReadParams) (*siteapi.SiteConfirmationPage, error) {
	target, expired, err := h.Tracker.DecodeConfirmLink(params.Token)
	if err != nil {
		return nil, err
	}
	page, err := h.ConfirmationRequests.ReadPage(ctx, h.Workspaces.LinkScope(target.WorkspaceID), expired)
	if err != nil {
		return nil, err
	}
	return new(mapper.ConfirmationPageToResource(page)), nil
}

// SitePublicConfirmationsRenew is the "send a new link" of a confirmation page (ADR 0013): a
// Confirmation request the person makes, which says nothing about the address.
func (h *Handlers) SitePublicConfirmationsRenew(ctx context.Context, params siteapi.SitePublicConfirmationsRenewParams) (*siteapi.ConfirmationRequestResult, error) {
	target, _, err := h.Tracker.DecodeConfirmLink(params.Token)
	if err != nil {
		return nil, err
	}
	status, err := h.ConfirmationRequests.AskByPerson(ctx, h.Workspaces.LinkScope(target.WorkspaceID), target)
	if err != nil {
		return nil, err
	}
	return &siteapi.ConfirmationRequestResult{Status: mapper.ConfirmationRequestStatusToResource(status)}, nil
}

// SiteConfirmationRequestsCreate sends a Contact a confirmation email from the console (ADR 0013):
// 202 while it is on its way, 200 when the address is confirmed already.
func (h *Handlers) SiteConfirmationRequestsCreate(ctx context.Context, params siteapi.SiteConfirmationRequestsCreateParams) (siteapi.SiteConfirmationRequestsCreateRes, error) {
	status, err := h.ConfirmationRequests.AskByWorkspace(ctx, workspaceScope(ctx), resources.EntityKey(params.ContactId))
	if err != nil {
		return nil, err
	}
	result := &siteapi.ConfirmationRequestResult{Status: mapper.ConfirmationRequestStatusToResource(status)}
	if status == confirmationrequests.Confirmed {
		return (*siteapi.SiteConfirmationRequestsCreateOK)(result), nil
	}
	return (*siteapi.SiteConfirmationRequestsCreateAccepted)(result), nil
}
