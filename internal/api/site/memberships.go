package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteMembershipsList returns the workspace's members. Any member may view them.
func (h *Handlers) SiteMembershipsList(ctx context.Context, _ siteapi.SiteMembershipsListParams) ([]siteapi.SiteMembershipResource, error) {
	s := workspaceScope(ctx)

	members, err := h.Memberships.Members(ctx, s)
	if err != nil {
		return nil, err
	}

	return mapper.MembershipsToResources(members), nil
}

// SiteMembershipsUpdate changes a member's role (members:manage); granting the owner role or
// changing an owner's needs owners:manage (refused 403 permission_required), and the last owner
// can never be demoted.
func (h *Handlers) SiteMembershipsUpdate(ctx context.Context, req *siteapi.SiteUpdateMembershipInput, params siteapi.SiteMembershipsUpdateParams) (*siteapi.SiteMembershipResource, error) {
	s := workspaceScope(ctx)

	in := inputs.MembershipRoleChange(req)
	in.ID = resources.EntityKey(params.MembershipID)

	updated, err := h.Memberships.ChangeRole(ctx, s, callerOf(ctx), in)
	if err != nil {
		return nil, err
	}
	return new(mapper.MembershipToResource(updated)), nil
}

// SiteMembershipsDeactivate deactivates a member (members:manage, ADR 0318): they lose access at
// once and their Personal tokens and Agent connections are revoked. Deactivating an owner needs
// owners:manage, and the last owner cannot be deactivated.
func (h *Handlers) SiteMembershipsDeactivate(ctx context.Context, params siteapi.SiteMembershipsDeactivateParams) (*siteapi.SiteMembershipResource, error) {
	m, err := h.MemberDeactivation.Deactivate(ctx, workspaceScope(ctx), callerOf(ctx), resources.EntityKey(params.MembershipID))
	if err != nil {
		return nil, err
	}
	return new(mapper.MembershipToResource(m)), nil
}

// SiteMembershipsReactivate gives a Deactivated member their access back with the Role they had
// (members:manage; owners:manage for an owner, ADR 0318).
func (h *Handlers) SiteMembershipsReactivate(ctx context.Context, params siteapi.SiteMembershipsReactivateParams) (*siteapi.SiteMembershipResource, error) {
	m, err := h.Memberships.Reactivate(ctx, workspaceScope(ctx), callerOf(ctx), resources.EntityKey(params.MembershipID))
	if err != nil {
		return nil, err
	}
	return new(mapper.MembershipToResource(m)), nil
}

// SiteMembershipsDelete deletes a Deactivated member for good (members:manage; owners:manage for an
// owner, ADR 0318).
func (h *Handlers) SiteMembershipsDelete(ctx context.Context, params siteapi.SiteMembershipsDeleteParams) error {
	return h.Memberships.DeleteForGood(ctx, workspaceScope(ctx), callerOf(ctx), resources.EntityKey(params.MembershipID))
}

// SiteMembershipsResetSecondFactor resets a member's Second factor (ADR 0020, ADR 0177):
// second_factor:manage, and owners:manage for an owner's, here and in every other Workspace of the
// member. It ends every session of the member, records `user.second_factor_reset` in each of
// their Workspaces and mails them; the acting session is someone else's, so nothing is reissued.
// A member resets nobody, and nobody resets their own here (disabling takes a password and a code).
func (h *Handlers) SiteMembershipsResetSecondFactor(ctx context.Context, params siteapi.SiteMembershipsResetSecondFactorParams) error {
	return h.SecondFactor.Reset(ctx, workspaceScope(ctx), resources.EntityKey(params.MembershipID), callerOf(ctx))
}
