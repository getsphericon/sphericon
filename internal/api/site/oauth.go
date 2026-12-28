package site

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/oauthclients"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationtokens"
)

// SiteOAuthDescribe validates an OAuth authorization request for the consent
// screen (the client is untrusted: only its registered redirect URIs are honored).
func (h *Handlers) SiteOAuthDescribe(ctx context.Context, params siteapi.SiteOAuthDescribeParams) (*siteapi.SiteOAuthAuthorizationRequest, error) {
	req, err := h.OAuth.Describe(ctx, oauthclients.Authorization{
		ClientID: params.ClientID, RedirectURI: params.RedirectURI, Scope: params.Scope.Or(""),
	})
	if err != nil {
		return nil, err
	}
	res := mapper.OAuthRequestToResource(req)
	res.OrganizationScopes = lo.Map(organizationtokens.Scopes, func(s organizationtokens.Scope, _ int) siteapi.OrganizationTokenScope {
		return siteapi.OrganizationTokenScope(s)
	})
	return new(res), nil
}

// SiteOAuthConsent records the signed-in user's consent. For an Organization it creates an agent
// connection to it (ADR 0412), which only its Organization Owners may. For a Workspace it creates an
// Agent connection
// tied to the User's Membership of the chosen Workspace (ADR 0061), so any member may consent,
// but only scopes their Role may grant: oauthclients.Module.Decide refuses the rest with the Permission's
// refusal (403 permission_required). The Workspace is named in the body, not the path, so Access
// does not resolve it: Decide admits the User to it as Access admits the Membership of any
// operation of a Workspace.
func (h *Handlers) SiteOAuthConsent(ctx context.Context, req *siteapi.SiteOAuthConsentInput) (*siteapi.SiteOAuthDecisionResult, error) {
	admit := h.admissionOf(ctx, auth.GetSiteAuth(ctx))
	workspaceID, organizationID := consentedTo(req.WorkspaceID, req.OrganizationID)
	admit.WorkspaceID = workspaceID
	_, proof := h.identityProof(ctx, req.CurrentPassword)
	target, err := h.OAuth.Decide(ctx, oauthclients.Decision{
		OrganizationID: organizationID,
		Proof:          proof,
		ClientID:       req.ClientID,
		RedirectURI:    req.RedirectURI,
		State:          req.State.Or(""),
		CodeChallenge:  req.CodeChallenge,
		Scope:          req.Scope.Or(""),
		Admission:      admit,
		Consent:        true,
		AllowSend:      req.AllowSend.Or(false),
		AllowSetup:     req.AllowSetup.Or(false),

		AllowPersistentApproval: req.AllowPersistentApproval.Or(false),
	})
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteOAuthDecisionResult{RedirectURL: target}, nil
}

// SiteOAuthDenialsCreate records the signed-in user's denial: the answer sends the browser back to
// the client with access_denied. The User is admitted to the Workspace or the Organization as a
// consent admits them.
func (h *Handlers) SiteOAuthDenialsCreate(ctx context.Context, req *siteapi.SiteOAuthDenialInput) (*siteapi.SiteOAuthDecisionResult, error) {
	admit := h.admissionOf(ctx, auth.GetSiteAuth(ctx))
	workspaceID, organizationID := consentedTo(req.WorkspaceID, req.OrganizationID)
	admit.WorkspaceID = workspaceID
	target, err := h.OAuth.Decide(ctx, oauthclients.Decision{
		OrganizationID: organizationID,
		ClientID:       req.ClientID,
		RedirectURI:    req.RedirectURI,
		State:          req.State.Or(""),
		Admission:      admit,
	})
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteOAuthDecisionResult{RedirectURL: target}, nil
}

// consentedTo is what a decision names: a Workspace, an Organization, or neither, which admits
// nobody (workspaces.ErrNotFound).
func consentedTo(workspace, organization siteapi.OptEntityID) (workspaceID, organizationID int64) {
	if id, ok := workspace.Get(); ok {
		workspaceID = resources.EntityKey(id)
	}
	if id, ok := organization.Get(); ok {
		organizationID = resources.EntityKey(id)
	}
	return workspaceID, organizationID
}
