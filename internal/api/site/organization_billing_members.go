package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
)

// SiteOrganizationBillingMembersCreate makes the holder of an address a Billing member, or invites
// them to be one with a link returned once (ADR 0411). Access has checked the role the operation
// declares.
func (h *Handlers) SiteOrganizationBillingMembersCreate(ctx context.Context, req *siteapi.SiteCreateOrganizationBillingMemberInput, _ siteapi.SiteOrganizationBillingMembersCreateParams) (*siteapi.SiteCreateOrganizationBillingMemberResponse, error) {
	issued, err := h.Invitations.InviteBillingMember(ctx, organizationCaller(ctx), string(req.Email))
	if err != nil {
		return nil, err
	}
	var out resources.OrganizationBillingMemberInvited
	if issued != nil {
		out.Invitation = new(mapper.OrganizationInvitationIssuedToResource(h.organizationInvitationIssued(*issued)))
	}
	return new(mapper.OrganizationBillingMemberInvitedToResponse(out)), nil
}

// SiteOrganizationBillingMembersDelete removes the Billing member role from a User.
func (h *Handlers) SiteOrganizationBillingMembersDelete(ctx context.Context, params siteapi.SiteOrganizationBillingMembersDeleteParams) error {
	return h.Organizations.RemoveBillingMember(ctx, organizationCaller(ctx), resources.EntityKey(params.UserID))
}
