package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
)

// SiteOrganizationInvitationsCreate invites addresses into several Workspaces of the Organization,
// each address by one Invitation whose link is returned once (ADR 0411). Access has checked the role
// the operation declares.
func (h *Handlers) SiteOrganizationInvitationsCreate(ctx context.Context, req *siteapi.SiteCreateOrganizationInvitationInput, _ siteapi.SiteOrganizationInvitationsCreateParams) (*siteapi.SiteCreateOrganizationInvitationsResponse, error) {
	invited, err := h.Invitations.InviteFromOrganization(ctx, organizationCaller(ctx), inputs.OrganizationInvitationCreate(req))
	if err != nil {
		return nil, err
	}
	out := resources.OrganizationInvitationsIssued{Skipped: invited.Skipped}
	for _, issued := range invited.Issued {
		out.Issued = append(out.Issued, h.organizationInvitationIssued(issued))
	}
	return new(mapper.OrganizationInvitationsIssuedToResponse(out)), nil
}

// SiteOrganizationInvitationsResend renews a pending Invitation of the Organization as a whole.
func (h *Handlers) SiteOrganizationInvitationsResend(ctx context.Context, params siteapi.SiteOrganizationInvitationsResendParams) (*siteapi.SiteIssuedOrganizationInvitation, error) {
	issued, err := h.Invitations.ResendForOrganization(ctx, organizationCaller(ctx), resources.EntityKey(params.InvitationID))
	if err != nil {
		return nil, err
	}
	return new(mapper.OrganizationInvitationIssuedToResource(h.organizationInvitationIssued(issued))), nil
}

// SiteOrganizationInvitationsDelete revokes a pending Invitation of the Organization as a whole.
func (h *Handlers) SiteOrganizationInvitationsDelete(ctx context.Context, params siteapi.SiteOrganizationInvitationsDeleteParams) error {
	return h.Invitations.RevokeForOrganization(ctx, organizationCaller(ctx), resources.EntityKey(params.InvitationID))
}

// organizationInvitationIssued pairs an Invitation of the Organization with its accept link.
func (h *Handlers) organizationInvitationIssued(issued invitations.Issued) resources.OrganizationInvitationIssued {
	return resources.OrganizationInvitationIssued{Invitation: issued.Invitation, URL: pagelinks.InvitationsToken(issued.Token).On(h.AppURL)}
}
