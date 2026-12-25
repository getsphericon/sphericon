package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/oauthclients"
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
	return new(mapper.OAuthRequestToResource(req)), nil
}

// SiteOAuthConsent records the signed-in user's consent. It creates an Agent connection
// tied to the User's Membership of the chosen Workspace (ADR 0061), so any member may consent,
// but only scopes their Role may grant: oauthclients.Module.Decide refuses the rest with the Permission's
// refusal (403 permission_required). The Workspace is named in the body, not the path, so Access
// does not resolve it: Decide admits the User to it as Access admits the Membership of any
// operation of a Workspace.
func (h *Handlers) SiteOAuthConsent(ctx context.Context, req *siteapi.SiteOAuthConsentInput) (*siteapi.SiteOAuthDecisionResult, error) {
	admit := h.admissionOf(ctx, auth.GetSiteAuth(ctx))
	admit.WorkspaceID = resources.EntityKey(req.WorkspaceID)
	_, proof := h.identityProof(ctx, req.CurrentPassword)
	target, err := h.OAuth.Decide(ctx, oauthclients.Decision{
		Proof:         proof,
		ClientID:      req.ClientID,
		RedirectURI:   req.RedirectURI,
		State:         req.State.Or(""),
		CodeChallenge: req.CodeChallenge,
		Scope:         req.Scope.Or(""),
		Admission:     admit,
		Consent:       true,
		AllowSend:     req.AllowSend.Or(false),
		AllowSetup:    req.AllowSetup.Or(false),

		AllowPersistentApproval: req.AllowPersistentApproval.Or(false),
	})
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteOAuthDecisionResult{RedirectURL: target}, nil
}

// SiteOAuthDenialsCreate records the signed-in user's denial: the answer sends the browser back to
// the client with access_denied. The User is admitted to the Workspace as a consent admits them.
func (h *Handlers) SiteOAuthDenialsCreate(ctx context.Context, req *siteapi.SiteOAuthDenialInput) (*siteapi.SiteOAuthDecisionResult, error) {
	admit := h.admissionOf(ctx, auth.GetSiteAuth(ctx))
	admit.WorkspaceID = resources.EntityKey(req.WorkspaceID)
	target, err := h.OAuth.Decide(ctx, oauthclients.Decision{
		ClientID:    req.ClientID,
		RedirectURI: req.RedirectURI,
		State:       req.State.Or(""),
		Admission:   admit,
	})
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteOAuthDecisionResult{RedirectURL: target}, nil
}
