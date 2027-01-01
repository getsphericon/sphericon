package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
)

// SiteWorkspacesList returns the workspaces the authenticated user is a member of.
func (h *Handlers) SiteWorkspacesList(ctx context.Context) ([]siteapi.SiteWorkspaceResource, error) {
	a := auth.GetSiteAuth(ctx)
	views, err := h.WorkspaceView.OfMembers(ctx, a.User.ID, a.Method.Strong())
	if err != nil {
		return nil, err
	}
	return mapper.WorkspacesToResources(views, h.instanceValues()), nil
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
		APIURL:       h.Origins.API,
		MCPURL:       h.Origins.MCP.String(),
		TrackerURL:   h.Origins.Tracker.String(),
		FormURL:      h.Origins.Form.String(),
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
	var lift workspaces.SetSecondFactorRequirementInput
	return h.switchSecondFactorRequirement(ctx, lift)
}

// switchSecondFactorRequirement switches the requirement of the Workspace the operation addresses
// on or off and answers it as it now reads. Switching it on tells the Users
// without a Second factor (workspaces.Module.SetSecondFactorRequirement publishes it). Neither names
// a revision (ADR 0205).
func (h *Handlers) switchSecondFactorRequirement(ctx context.Context, in workspaces.SetSecondFactorRequirementInput) (*siteapi.SiteSecondFactorRequirementResource, error) {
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
	w, err := callerWorkspace(ctx)
	if err != nil {
		return nil, err
	}
	return new(mapper.EngagementTrackingDefaultToResource(w)), nil
}

// SiteWorkspacesSetEngagementTrackingDefault sets the Workspace's Engagement tracking default
// (Permission workspace:update, ADR 0120).
func (h *Handlers) SiteWorkspacesSetEngagementTrackingDefault(ctx context.Context, req *siteapi.SiteSetEngagementTrackingDefaultInput, _ siteapi.SiteWorkspacesSetEngagementTrackingDefaultParams) (*siteapi.SiteEngagementTrackingDefaultResource, error) {
	v, err := h.WorkspaceView.SetEngagementTrackingDefault(ctx, workspaceScope(ctx), callerOf(ctx), inputs.EngagementTrackingDefaultSet(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.EngagementTrackingDefaultToResource(v.Summary.Workspace)), nil
}

// SiteWorkspacesGetTrackerConsent reads the Workspace's browser tracking policy (every member,
// ADR 0296).
func (h *Handlers) SiteWorkspacesGetTrackerConsent(ctx context.Context, _ siteapi.SiteWorkspacesGetTrackerConsentParams) (*siteapi.SiteTrackerConsentResource, error) {
	w, err := callerWorkspace(ctx)
	if err != nil {
		return nil, err
	}
	return new(mapper.TrackerConsentToResource(w)), nil
}

// SiteWorkspacesSetTrackerConsent changes the Workspace's browser tracking policy (ADR 0296).
func (h *Handlers) SiteWorkspacesSetTrackerConsent(ctx context.Context, req *siteapi.SiteSetTrackerConsentInput, _ siteapi.SiteWorkspacesSetTrackerConsentParams) (*siteapi.SiteTrackerConsentResource, error) {
	v, err := h.WorkspaceView.SetTrackerConsent(ctx, workspaceScope(ctx), callerOf(ctx), inputs.TrackerConsentSet(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.TrackerConsentToResource(v.Summary.Workspace)), nil
}

// SiteWorkspacesGetLinkIdentity reads the Workspace's Link identity token settings (every member,
// ADR 0160).
func (h *Handlers) SiteWorkspacesGetLinkIdentity(ctx context.Context, _ siteapi.SiteWorkspacesGetLinkIdentityParams) (*siteapi.SiteLinkIdentityResource, error) {
	w, err := callerWorkspace(ctx)
	if err != nil {
		return nil, err
	}
	return new(mapper.LinkIdentityToResource(w)), nil
}

// SiteWorkspacesSetLinkIdentity sets the Workspace's Link identity token settings (Permission
// workspace:update, ADR 0160).
func (h *Handlers) SiteWorkspacesSetLinkIdentity(ctx context.Context, req *siteapi.SiteSetLinkIdentityInput, _ siteapi.SiteWorkspacesSetLinkIdentityParams) (*siteapi.SiteLinkIdentityResource, error) {
	v, err := h.WorkspaceView.SetLinkIdentity(ctx, workspaceScope(ctx), callerOf(ctx), inputs.LinkIdentitySet(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.LinkIdentityToResource(v.Summary.Workspace)), nil
}

// SiteWorkspacesGetExcludedReferrers reads the hosts that are never a Source of the Workspace's Contacts
// (every member, ADR 0425).
func (h *Handlers) SiteWorkspacesGetExcludedReferrers(ctx context.Context, _ siteapi.SiteWorkspacesGetExcludedReferrersParams) (*siteapi.SiteExcludedReferrersResource, error) {
	w, err := callerWorkspace(ctx)
	if err != nil {
		return nil, err
	}
	return new(mapper.ExcludedReferrersToResource(w)), nil
}

// SiteWorkspacesSetExcludedReferrers sets the hosts that are never a Source of the Workspace's Contacts
// (Permission workspace:update, ADR 0425).
func (h *Handlers) SiteWorkspacesSetExcludedReferrers(ctx context.Context, req *siteapi.SiteSetExcludedReferrersInput, _ siteapi.SiteWorkspacesSetExcludedReferrersParams) (*siteapi.SiteExcludedReferrersResource, error) {
	v, err := h.WorkspaceView.SetExcludedReferrers(ctx, workspaceScope(ctx), callerOf(ctx), inputs.ExcludedReferrersSet(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.ExcludedReferrersToResource(v.Summary.Workspace)), nil
}

// SiteWorkspacesGetVisitorRetention reads how long the Workspace keeps a Visitor nobody identified (every
// member, ADR 0215).
func (h *Handlers) SiteWorkspacesGetVisitorRetention(ctx context.Context, _ siteapi.SiteWorkspacesGetVisitorRetentionParams) (*siteapi.SiteVisitorRetentionResource, error) {
	w, err := callerWorkspace(ctx)
	if err != nil {
		return nil, err
	}
	return new(mapper.VisitorRetentionToResource(w)), nil
}

// SiteWorkspacesSetVisitorRetention sets how long the Workspace keeps a Visitor nobody identified
// (Permission workspace:update, ADR 0215).
func (h *Handlers) SiteWorkspacesSetVisitorRetention(ctx context.Context, req *siteapi.SiteSetVisitorRetentionInput, _ siteapi.SiteWorkspacesSetVisitorRetentionParams) (*siteapi.SiteVisitorRetentionResource, error) {
	v, err := h.WorkspaceView.SetVisitorRetention(ctx, workspaceScope(ctx), callerOf(ctx), inputs.VisitorRetentionSet(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.VisitorRetentionToResource(v.Summary.Workspace)), nil
}

// SiteWorkspacesPreviewVisitorRetention counts the Visitors that are past a period (Permission
// workspace:update, ADR 0215).
func (h *Handlers) SiteWorkspacesPreviewVisitorRetention(ctx context.Context, params siteapi.SiteWorkspacesPreviewVisitorRetentionParams) (*siteapi.SiteVisitorRetentionPreview, error) {
	n, err := h.VisitorRetention.Past(ctx, workspaceScope(ctx), inputs.VisitorRetentionIn(params.VisitorRetention))
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteVisitorRetentionPreview{Visitors: narrow.Int32(n)}, nil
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
// frontend's dialog alone (ADR 0330).
func (h *Handlers) SiteWorkspacesDelete(ctx context.Context, _ siteapi.SiteWorkspacesDeleteParams) (*siteapi.SiteDeletedWorkspaceResource, error) {
	d, err := h.WorkspaceView.Delete(ctx, workspaceScope(ctx), h.actor(ctx))
	if err != nil {
		return nil, err
	}
	return new(mapper.DeletedWorkspaceToResource(d)), nil
}

// SiteWorkspacesDeleteMembership removes the caller's own Membership (Leaving, ADR 0050). Any Role may
// leave; the only Owner is refused.
func (h *Handlers) SiteWorkspacesDeleteMembership(ctx context.Context, _ siteapi.SiteWorkspacesDeleteMembershipParams) error {
	s := workspaceScope(ctx)
	userID := auth.GetSiteAuth(ctx).User.ID
	return h.TeamMembers.Leave(ctx, s, userID)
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

// SiteWorkspacesGetVerifiedAddressRule reads whether marketing email goes only to a Verified address
// (every member, ADR 0428).
func (h *Handlers) SiteWorkspacesGetVerifiedAddressRule(ctx context.Context, _ siteapi.SiteWorkspacesGetVerifiedAddressRuleParams) (*siteapi.SiteVerifiedAddressRuleResource, error) {
	w, err := callerWorkspace(ctx)
	if err != nil {
		return nil, err
	}
	return new(mapper.VerifiedAddressRuleToResource(w)), nil
}

// SiteWorkspacesSetVerifiedAddressRule sets whether marketing email goes only to a Verified address
// (Permission workspace:update, ADR 0428).
func (h *Handlers) SiteWorkspacesSetVerifiedAddressRule(ctx context.Context, req *siteapi.SiteSetVerifiedAddressRuleInput, _ siteapi.SiteWorkspacesSetVerifiedAddressRuleParams) (*siteapi.SiteVerifiedAddressRuleResource, error) {
	v, err := h.WorkspaceView.SetVerifiedAddressRule(ctx, workspaceScope(ctx), callerOf(ctx), inputs.VerifiedAddressRuleSet(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.VerifiedAddressRuleToResource(v.Summary.Workspace)), nil
}

// SiteWorkspacesGetConfirmationEmail reads the confirmation email (Permission workspace:update, ADR
// 0013).
func (h *Handlers) SiteWorkspacesGetConfirmationEmail(ctx context.Context, _ siteapi.SiteWorkspacesGetConfirmationEmailParams) (*siteapi.SiteConfirmationEmail, error) {
	w, err := callerWorkspace(ctx)
	if err != nil {
		return nil, err
	}
	return new(mapper.ConfirmationEmailToResource(workspaces.ConfirmationEmailSettingsOf(w))), nil
}

// SiteWorkspacesSetConfirmationEmail sets up the confirmation email, its From on a verified Sending
// domain (Permission workspace:update, ADR 0013).
func (h *Handlers) SiteWorkspacesSetConfirmationEmail(ctx context.Context, req *siteapi.SiteUpdateConfirmationEmailInput, _ siteapi.SiteWorkspacesSetConfirmationEmailParams) (*siteapi.SiteConfirmationEmail, error) {
	w, err := h.WorkspaceView.SetConfirmationEmail(ctx, workspaceScope(ctx), inputs.ConfirmationEmailSet(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.ConfirmationEmailToResource(workspaces.ConfirmationEmailSettingsOf(w))), nil
}

// SiteWorkspacesCreateConsentStatement records that the Workspace's list agreed to receive its marketing
// (Permission workspace:update, ADR 0268): stated once by the caller, never withdrawn, and answered
// as the first statement keeps it.
func (h *Handlers) SiteWorkspacesCreateConsentStatement(ctx context.Context, _ siteapi.SiteWorkspacesCreateConsentStatementParams) (*siteapi.SiteConsentStatement, error) {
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
	periods, err := h.WorkspaceResults.ControlGroupReport(ctx, workspaceScope(ctx))
	if err != nil {
		return nil, err
	}
	return mapper.ControlGroupReportPage(pagination.Whole(periods)), nil
}
