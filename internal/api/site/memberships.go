package site

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
)

// SiteMembershipsList returns the workspace's members. Any member may view them.
func (h *Handlers) SiteMembershipsList(ctx context.Context, _ siteapi.SiteMembershipsListParams) ([]siteapi.SiteMembershipResource, error) {
	s := workspaceScope(ctx)

	members, err := h.memberships.Members(ctx, s)
	if err != nil {
		return nil, err
	}

	items := mapper.MembershipsToResources(members)
	return items, nil
}

// SiteMembershipsUpdate changes a member's role (members:manage); granting the owner role or
// changing an owner's needs owners:manage (refused 403 permission_required), and the last owner
// can never be demoted.
func (h *Handlers) SiteMembershipsUpdate(ctx context.Context, req *siteapi.SiteUpdateMembershipInput, params siteapi.SiteMembershipsUpdateParams) (*siteapi.SiteMembershipResource, error) {
	s := workspaceScope(ctx)

	in := inputs.MembershipRoleChange(req)
	in.ID = resources.EntityKey(params.ID)

	caller := memberships.Caller{Actor: h.actor(ctx), Role: callerMembership(ctx).Role}
	updated, err := h.memberships.ChangeRole(ctx, s, caller, in)
	if err != nil {
		return nil, err
	}
	resource := mapper.MembershipToResource(updated)
	return &resource, nil
}

// SiteMembershipsDelete removes a member (members:manage); removing an owner needs
// owners:manage, and the last owner cannot be removed.
func (h *Handlers) SiteMembershipsDelete(ctx context.Context, params siteapi.SiteMembershipsDeleteParams) error {
	s := workspaceScope(ctx)

	id := resources.EntityKey(params.ID)

	caller := memberships.Caller{Actor: h.actor(ctx), Role: callerMembership(ctx).Role}
	err := h.memberships.Remove(ctx, s, caller, id)
	if err != nil {
		return err
	}
	return nil
}

// SiteMembershipsResetSecondFactor resets a member's Second factor (ADR 0020, ADR 0177):
// second_factor:manage, and owners:manage for an owner's, here and in every other Workspace of the
// member. It ends every session of the member, records `user.second_factor_reset` in each of
// their Workspaces and mails them; the acting session is someone else's, so nothing is reissued.
// A member resets nobody, and nobody resets their own here (disabling takes a password and a code).
func (h *Handlers) SiteMembershipsResetSecondFactor(ctx context.Context, params siteapi.SiteMembershipsResetSecondFactorParams) error {
	callerID := sessionUser(ctx).ID
	return h.secondFactor.Reset(ctx, workspaceScope(ctx), resources.EntityKey(params.ID), secondfactors.Caller{
		UserID: callerID, Role: callerMembership(ctx).Role, Actor: h.actor(ctx),
	})
}
