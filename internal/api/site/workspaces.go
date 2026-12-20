package site

import (
	"context"

	"github.com/samber/lo"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/identity/accountlink"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
)

// SiteWorkspacesList returns the workspaces the authenticated user is a member of.
func (h *Handlers) SiteWorkspacesList(ctx context.Context) ([]siteapi.SiteWorkspaceResource, error) {
	a := auth.GetSiteAuth(ctx)
	views, err := h.WorkspaceView.OfMembers(ctx, a.User.ID, a.Method.Strong())
	if err != nil {
		return nil, err
	}
	return lo.Map(views, func(v workspaceview.View, _ int) siteapi.SiteWorkspaceResource { return h.workspaceResource(v) }), nil
}

// workspaceResource maps the Workspace summary as the member of the View sees it (ADR 0239): by
// the converter alone, given the Instance's values.
func (h *Handlers) workspaceResource(v workspaceview.View) siteapi.SiteWorkspaceResource {
	return mapper.WorkspaceToResource(v, h.instanceValues())
}

// instanceValues are the Instance's values a Workspace resource names beside its own data.
func (h *Handlers) instanceValues() resources.Instance {
	return resources.Instance{
		SupportEmail: h.SupportEmail,
		MCPURL:       h.Origins.MCP.String(),
		TrackerURL:   h.Origins.Tracker.String(),
		FormURL:      h.Origins.Form.String(),
		AccountLink:  h.AccountLink != nil,
		ImageUpload:  h.Images.Available(),
	}
}

// SiteWorkspacesCreate creates a Workspace for the authenticated User, who becomes its
// Owner (ADR 0043). Only a Verified User may create one.
func (h *Handlers) SiteWorkspacesCreate(ctx context.Context, req *siteapi.SiteCreateWorkspaceInput) (*siteapi.SiteWorkspaceResource, error) {
	a := auth.GetSiteAuth(ctx)
	in := inputs.WorkspaceCreate(req)
	in.UserID, in.StrongSession = a.User.ID, a.Method.Strong()
	v, err := h.WorkspaceView.Create(ctx, in)
	if err != nil {
		return nil, err
	}
	return new(h.workspaceResource(v)), nil
}

// SiteWorkspacesMintAccountLinkToken mints the Owner's Account link token (Permission
// account_link:open, which Access checks first). Without the installation's
// configuration it answers 404.
func (h *Handlers) SiteWorkspacesMintAccountLinkToken(ctx context.Context, _ siteapi.SiteWorkspacesMintAccountLinkTokenParams) (*siteapi.SiteAccountLinkResource, error) {
	s, m := workspaceScope(ctx), callerMembership(ctx)
	token, expires, err := h.AccountLink.Token(accountlink.Subject{UserID: m.UserID, WorkspaceID: s.WorkspaceID(), Role: m.Role}, h.Clock())
	if err != nil {
		return nil, err
	}
	return new(mapper.AccountLinkToResource(resources.AccountLink{URL: h.AccountLink.Address(), Token: token, ExpiresAt: expires})), nil
}

// SiteWorkspacesGetSecondFactorRequirement reads the Workspace's Two-factor requirement (every
// member, ADR 0020).
func (h *Handlers) SiteWorkspacesGetSecondFactorRequirement(ctx context.Context, _ siteapi.SiteWorkspacesGetSecondFactorRequirementParams) (*siteapi.SiteSecondFactorRequirementResource, error) {
	v, err := h.callerView(ctx)
	if err != nil {
		return nil, err
	}
	return new(mapper.SecondFactorRequirementToResource(v)), nil
}

// SiteWorkspacesRequireSecondFactor switches the Workspace's Two-factor requirement on (Permission
// second_factor:manage).
func (h *Handlers) SiteWorkspacesRequireSecondFactor(ctx context.Context, req *siteapi.SiteRequireSecondFactorInput, _ siteapi.SiteWorkspacesRequireSecondFactorParams) (*siteapi.SiteSecondFactorRequirementResource, error) {
	in := inputs.SecondFactorRequire(req)
	in.Required = true
	return h.switchSecondFactorRequirement(ctx, in)
}

// SiteWorkspacesLiftSecondFactorRequirement switches the Workspace's Two-factor requirement off
// (Permission second_factor:manage). It is the one operation a User withheld by the requirement
// may still perform in the Workspace, as the contract declares, so an Owner or Admin without a
// Second factor is never locked out of lifting it.
func (h *Handlers) SiteWorkspacesLiftSecondFactorRequirement(ctx context.Context, _ siteapi.SiteWorkspacesLiftSecondFactorRequirementParams) (*siteapi.SiteSecondFactorRequirementResource, error) {
	// Lifting it takes nothing from a request and names no revision: the zero input.
	var lift workspaceview.SetSecondFactorRequirementInput
	return h.switchSecondFactorRequirement(ctx, lift)
}

// switchSecondFactorRequirement switches the requirement of the Workspace the operation addresses
// on or off and answers it as it now reads. Switching it on tells the Users
// without a Second factor (workspaces.Module.SetSecondFactorRequirement publishes it). Neither names
// a revision (ADR 0205).
func (h *Handlers) switchSecondFactorRequirement(ctx context.Context, in workspaceview.SetSecondFactorRequirementInput) (*siteapi.SiteSecondFactorRequirementResource, error) {
	v, err := h.WorkspaceView.SetSecondFactorRequirement(ctx, workspaceScope(ctx), callerOf(ctx), in)
	if err != nil {
		return nil, err
	}
	return new(mapper.SecondFactorRequirementToResource(v)), nil
}

// callerView is the View of the Workspace the operation addresses for the caller, which the
// singletons of its settings read their fields from.
func (h *Handlers) callerView(ctx context.Context) (workspaceview.View, error) {
	return h.WorkspaceView.One(ctx, workspaceScope(ctx), callerOf(ctx))
}

// SiteWorkspacesGet answers one Workspace of the caller's, as the list answers each.
func (h *Handlers) SiteWorkspacesGet(ctx context.Context, _ siteapi.SiteWorkspacesGetParams) (*siteapi.SiteWorkspaceResource, error) {
	v, err := h.WorkspaceView.One(ctx, workspaceScope(ctx), callerOf(ctx))
	if err != nil {
		return nil, err
	}
	return new(h.workspaceResource(v)), nil
}

// SiteWorkspacesUpdate renames a workspace (Owner and Admin only). The id never changes.
func (h *Handlers) SiteWorkspacesUpdate(ctx context.Context, req *siteapi.SiteUpdateWorkspaceInput, _ siteapi.SiteWorkspacesUpdateParams) (*siteapi.SiteWorkspaceUpdateResult, error) {
	v, err := h.WorkspaceView.Update(ctx, workspaceScope(ctx), callerOf(ctx), inputs.WorkspaceUpdate(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.WorkspaceUpdatedToResource(v, h.instanceValues())), nil
}

// SiteWorkspacesGetEngagementTrackingDefault reads the Workspace's Engagement tracking default
// (every member, ADR 0120).
func (h *Handlers) SiteWorkspacesGetEngagementTrackingDefault(ctx context.Context, _ siteapi.SiteWorkspacesGetEngagementTrackingDefaultParams) (*siteapi.SiteEngagementTrackingDefaultResource, error) {
	v, err := h.callerView(ctx)
	if err != nil {
		return nil, err
	}
	return new(mapper.EngagementTrackingDefaultToResource(v)), nil
}

// SiteWorkspacesSetEngagementTrackingDefault sets the Workspace's Engagement tracking default
// (Permission workspace:update, ADR 0120).
func (h *Handlers) SiteWorkspacesSetEngagementTrackingDefault(ctx context.Context, req *siteapi.SiteSetEngagementTrackingDefaultInput, _ siteapi.SiteWorkspacesSetEngagementTrackingDefaultParams) (*siteapi.SiteEngagementTrackingDefaultResource, error) {
	v, err := h.WorkspaceView.SetEngagementTrackingDefault(ctx, workspaceScope(ctx), callerOf(ctx), inputs.EngagementTrackingDefaultSet(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.EngagementTrackingDefaultToResource(v)), nil
}

// SiteWorkspacesGetTrackerConsent reads the Workspace's browser tracking policy (every member,
// ADR 0296).
func (h *Handlers) SiteWorkspacesGetTrackerConsent(ctx context.Context, _ siteapi.SiteWorkspacesGetTrackerConsentParams) (*siteapi.SiteTrackerConsentResource, error) {
	v, err := h.callerView(ctx)
	if err != nil {
		return nil, err
	}
	return new(mapper.TrackerConsentToResource(v)), nil
}

// SiteWorkspacesSetTrackerConsent changes the Workspace's browser tracking policy (ADR 0296).
func (h *Handlers) SiteWorkspacesSetTrackerConsent(ctx context.Context, req *siteapi.SiteSetTrackerConsentInput, _ siteapi.SiteWorkspacesSetTrackerConsentParams) (*siteapi.SiteTrackerConsentResource, error) {
	v, err := h.WorkspaceView.SetTrackerConsent(ctx, workspaceScope(ctx), callerOf(ctx), inputs.TrackerConsentSet(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.TrackerConsentToResource(v)), nil
}

// SiteWorkspacesGetLinkIdentity reads the Workspace's Link identity token settings (every member,
// ADR 0160).
func (h *Handlers) SiteWorkspacesGetLinkIdentity(ctx context.Context, _ siteapi.SiteWorkspacesGetLinkIdentityParams) (*siteapi.SiteLinkIdentityResource, error) {
	v, err := h.callerView(ctx)
	if err != nil {
		return nil, err
	}
	return new(mapper.LinkIdentityToResource(v)), nil
}

// SiteWorkspacesSetLinkIdentity sets the Workspace's Link identity token settings (Permission
// workspace:update, ADR 0160).
func (h *Handlers) SiteWorkspacesSetLinkIdentity(ctx context.Context, req *siteapi.SiteSetLinkIdentityInput, _ siteapi.SiteWorkspacesSetLinkIdentityParams) (*siteapi.SiteLinkIdentityResource, error) {
	v, err := h.WorkspaceView.SetLinkIdentity(ctx, workspaceScope(ctx), callerOf(ctx), inputs.LinkIdentitySet(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.LinkIdentityToResource(v)), nil
}

// SiteWorkspaceDeletionsList lists the Workspaces in their deletion window where the caller's Role
// holds workspace:delete.
func (h *Handlers) SiteWorkspaceDeletionsList(ctx context.Context) ([]siteapi.SiteDeletedWorkspaceResource, error) {
	a := auth.GetSiteAuth(ctx)
	items, err := h.Memberships.Deleted(ctx, a.User.ID)
	if err != nil {
		return nil, err
	}
	return mapper.DeletedWorkspacesToResources(items), nil
}

// SiteWorkspacesDelete deletes a Workspace (Owner only). The typed name that confirms it is the
// console's dialog alone (ADR 0330).
func (h *Handlers) SiteWorkspacesDelete(ctx context.Context, _ siteapi.SiteWorkspacesDeleteParams) (*siteapi.SiteDeletedWorkspaceResource, error) {
	d, err := h.WorkspaceView.Delete(ctx, workspaceScope(ctx), h.actor(ctx))
	if err != nil {
		return nil, err
	}
	return new(mapper.DeletedWorkspaceToResource(d)), nil
}

// SiteWorkspacesLeave removes the caller's own Membership (Leaving, ADR 0050). Any Role may
// leave; the only Owner is refused.
func (h *Handlers) SiteWorkspacesLeave(ctx context.Context, _ siteapi.SiteWorkspacesLeaveParams) error {
	s := workspaceScope(ctx)
	userID := auth.GetSiteAuth(ctx).User.ID
	return h.Memberships.Leave(ctx, s, userID)
}

// SiteWorkspaceDeletionsRestore restores a Workspace in its deletion window. The operation is
// marked `@ofDeletedWorkspace`, so Access loads no Membership of the Workspace its path names (a
// deleted Workspace has none that is live): the module restores it only for one of its Owners, the
// holders of workspace:delete, and answers 404 to anyone else.
func (h *Handlers) SiteWorkspaceDeletionsRestore(ctx context.Context, params siteapi.SiteWorkspaceDeletionsRestoreParams) (*siteapi.SiteWorkspaceResource, error) {
	a := auth.GetSiteAuth(ctx)
	in := inputs.WorkspaceRestore(params)
	in.UserID, in.Actor, in.StrongSession = a.User.ID, h.actor(ctx), a.Method.Strong()
	v, err := h.WorkspaceView.Restore(ctx, in)
	if err != nil {
		return nil, err
	}
	return new(h.workspaceResource(v)), nil
}

// SiteWorkspacesGetRevenueSettings reads the Reporting currency and the Attribution window
// (every member, ADR 0064).
func (h *Handlers) SiteWorkspacesGetRevenueSettings(ctx context.Context, _ siteapi.SiteWorkspacesGetRevenueSettingsParams) (*siteapi.SiteRevenueSettingsResource, error) {
	w, err := callerWorkspace(ctx)
	if err != nil {
		return nil, err
	}
	return new(mapper.RevenueSettingsToResource(w)), nil
}

// SiteWorkspacesUpdateRevenueSettings changes the Reporting currency and the Attribution window
// (Owner and Admin, Permission revenue:configure, ADR 0064).
func (h *Handlers) SiteWorkspacesUpdateRevenueSettings(ctx context.Context, req *siteapi.SiteUpdateRevenueSettingsInput, _ siteapi.SiteWorkspacesUpdateRevenueSettingsParams) (*siteapi.SiteRevenueSettingsResource, error) {
	s := workspaceScope(ctx)
	w, err := h.Workspaces.SetRevenueSettings(ctx, s, inputs.RevenueSettingsSet(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.RevenueSettingsToResource(w)), nil
}

// SiteWorkspacesGetSendingRules reads the Frequency caps and the Sending windows (every member,
// ADR 0134, ADR 0137).
func (h *Handlers) SiteWorkspacesGetSendingRules(ctx context.Context, _ siteapi.SiteWorkspacesGetSendingRulesParams) (*siteapi.SiteSendingRulesResource, error) {
	w, err := callerWorkspace(ctx)
	if err != nil {
		return nil, err
	}
	rules, err := h.SendingRules.RulesWith(ctx, workspaceScope(ctx), w)
	if err != nil {
		return nil, err
	}
	return new(mapper.SendingRulesToResource(rules)), nil
}

// SiteWorkspacesReplaceSendingRules replaces the Frequency caps and the Sending windows as a whole
// (Permission workspace:update, ADR 0137).
func (h *Handlers) SiteWorkspacesReplaceSendingRules(ctx context.Context, req *siteapi.SiteReplaceSendingRulesInput, _ siteapi.SiteWorkspacesReplaceSendingRulesParams) (*siteapi.SiteSendingRulesResource, error) {
	rules, err := h.SendingRules.Replace(ctx, workspaceScope(ctx), inputs.SendingRulesReplace(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.SendingRulesToResource(rules)), nil
}

// SiteWorkspacesGetConfirmedOptIn reads the confirmed opt-in settings: whether the policy is on and
// the confirmation email (Permission workspace:update, ADR 0013).
func (h *Handlers) SiteWorkspacesGetConfirmedOptIn(ctx context.Context, _ siteapi.SiteWorkspacesGetConfirmedOptInParams) (*siteapi.SiteConfirmedOptInResource, error) {
	v, err := h.callerView(ctx)
	if err != nil {
		return nil, err
	}
	return new(mapper.ConfirmedOptInToResource(v.Summary)), nil
}

// SiteWorkspacesSetConfirmedOptIn sets up the confirmation email and turns confirmed opt-in on or
// off (Permission workspace:update, ADR 0013), the email first, so one request may do both. Turning
// it on grandfathers the addresses mailable now; its From must be on a verified Sending domain.
func (h *Handlers) SiteWorkspacesSetConfirmedOptIn(ctx context.Context, req *siteapi.SiteSetConfirmedOptInInput, _ siteapi.SiteWorkspacesSetConfirmedOptInParams) (*siteapi.SiteConfirmedOptInResource, error) {
	if email, ok := req.ConfirmationEmail.Get(); ok {
		if _, err := h.ConfirmationEmailSaving.Save(ctx, workspaceScope(ctx), inputs.ConfirmationEmailSet(&email)); err != nil {
			return nil, err
		}
	}
	v, err := h.callerView(ctx)
	if err != nil {
		return nil, err
	}
	// The write takes the read, so it always names the switch: only a change of it is a turn on or off.
	if req.Enabled != v.Summary.Workspace.RequireConfirmedOptIn {
		in := workspaceview.SetConfirmedOptInInput{On: req.Enabled, StatesConsent: req.StatesConsent.Or(false)}
		if v, err = h.WorkspaceView.SetConfirmedOptIn(ctx, workspaceScope(ctx), callerOf(ctx), in); err != nil {
			return nil, err
		}
	}
	return new(mapper.ConfirmedOptInToResource(v.Summary)), nil
}

// SiteWorkspacesStateConsent records that the Workspace's list agreed to receive its marketing
// (Permission workspace:update, ADR 0268): stated once by the caller, never withdrawn, and answered
// as the first statement keeps it.
func (h *Handlers) SiteWorkspacesStateConsent(ctx context.Context, _ siteapi.SiteWorkspacesStateConsentParams) (*siteapi.SiteConsentStatement, error) {
	v, err := h.WorkspaceView.StateConsent(ctx, workspaceScope(ctx), callerOf(ctx))
	if err != nil {
		return nil, err
	}
	statement, _ := h.workspaceResource(v).ConsentStatement.Get()
	return &statement, nil
}

// SiteWorkspacesGetControlGroup reads the Control group (every member, ADR 0163).
func (h *Handlers) SiteWorkspacesGetControlGroup(ctx context.Context, _ siteapi.SiteWorkspacesGetControlGroupParams) (*siteapi.SiteControlGroupResource, error) {
	g, err := h.ControlGroups.ControlGroup(ctx, workspaceScope(ctx))
	if err != nil {
		return nil, err
	}
	return new(mapper.ControlGroupToResource(g)), nil
}

// SiteWorkspacesUpdateControlGroup turns the Control group on or off, changes its share or resets
// it (Permission revenue:configure, ADR 0163).
func (h *Handlers) SiteWorkspacesUpdateControlGroup(ctx context.Context, req *siteapi.SiteUpdateControlGroupInput, _ siteapi.SiteWorkspacesUpdateControlGroupParams) (*siteapi.SiteControlGroupResource, error) {
	g, err := h.ControlGroups.SetControlGroup(ctx, workspaceScope(ctx), inputs.ControlGroupSet(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.ControlGroupToResource(g)), nil
}

// SiteWorkspacesGetControlGroupReport reads the Control group report (every member, ADR 0163).
func (h *Handlers) SiteWorkspacesGetControlGroupReport(ctx context.Context, _ siteapi.SiteWorkspacesGetControlGroupReportParams) (*siteapi.ControlGroupReport, error) {
	periods, err := h.Revenues.ControlGroupReport(ctx, workspaceScope(ctx))
	if err != nil {
		return nil, err
	}
	return &siteapi.ControlGroupReport{Periods: mapper.ControlGroupPeriodsToResource(periods)}, nil
}
