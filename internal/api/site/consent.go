package site

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SitePublicConfirmationsPerform is the double opt-in confirmation page's button
// (ADR 0013): the one place a confirmation is performed.
func (h *Handlers) SitePublicConfirmationsPerform(ctx context.Context, params siteapi.SitePublicConfirmationsPerformParams) error {
	target, proof, err := h.Tracker.VerifyConfirmation(params.Token)
	if err != nil {
		return err
	}
	if err := h.Contacts.ConfirmEmail(ctx, h.Workspaces.LinkScope(target.WorkspaceID), target, proof); err != nil {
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

// SitePublicConfirmationsCreateRenewal is the "send a new link" of a confirmation page (ADR 0013): a
// Confirmation request the person makes, which says nothing about the address.
func (h *Handlers) SitePublicConfirmationsCreateRenewal(ctx context.Context, params siteapi.SitePublicConfirmationsCreateRenewalParams) (*siteapi.ConfirmationRequestResult, error) {
	target, _, err := h.Tracker.DecodeConfirmLink(params.Token)
	if err != nil {
		return nil, err
	}
	status, err := h.ConfirmationRequests.AskByPerson(ctx, h.Workspaces.LinkScope(target.WorkspaceID), target)
	if err != nil {
		return nil, err
	}
	return &siteapi.ConfirmationRequestResult{Outcome: mapper.ConfirmationRequestOutcomeToResource(status)}, nil
}

// SiteConfirmationRequestsCreate sends a Contact a confirmation email from the frontend (ADR 0013):
// the outcome is sent while it is on its way, alreadyConfirmed when the address is confirmed and
// verified already (ADR 0428).
func (h *Handlers) SiteConfirmationRequestsCreate(ctx context.Context, params siteapi.SiteConfirmationRequestsCreateParams) (*siteapi.ConfirmationRequestResult, error) {
	status, err := h.ConfirmationRequests.AskByWorkspace(ctx, workspaceScope(ctx), resources.EntityKey(params.ContactID))
	if err != nil {
		return nil, err
	}
	return &siteapi.ConfirmationRequestResult{Outcome: mapper.ConfirmationRequestOutcomeToResource(status)}, nil
}
