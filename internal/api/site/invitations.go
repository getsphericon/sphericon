package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// SiteInvitationsList returns the workspace's pending (unaccepted) invitations.
func (h *Handlers) SiteInvitationsList(ctx context.Context, _ siteapi.SiteInvitationsListParams) ([]siteapi.SiteInvitationResource, error) {
	s := workspaceScope(ctx)

	invites, err := h.Invitations.PendingInvitations(ctx, s)
	if err != nil {
		return nil, err
	}

	return mapper.InvitationsToResources(invites), nil
}

// SiteInvitationsCreate invites email addresses to the workspace with one Role. Needs
// members:manage. Each Invitation's one-time accept link is returned (copy-link path), and its event
// mails it to the invitee through the System sender when the Instance has one. The addresses
// skipped are named in the answer.
func (h *Handlers) SiteInvitationsCreate(ctx context.Context, req *siteapi.SiteCreateInvitationInput, _ siteapi.SiteInvitationsCreateParams) (*siteapi.SiteCreateInvitationsResponse, error) {
	s := workspaceScope(ctx)
	a := auth.GetSiteAuth(ctx)
	in := inputs.InvitationCreate(req)
	in.InvitedBy = a.User.ID
	// Token, hash, expiry, the upsert and the daily limit are the invitations operation's; the
	// site only maps its refusals.
	invited, err := h.Invitations.Invite(ctx, s, h.actor(ctx), in)
	if err != nil {
		return nil, err
	}
	out := resources.InvitationsIssued{Skipped: invited.Skipped}
	for _, issued := range invited.Issued {
		out.Issued = append(out.Issued, h.invitationIssued(issued, a.User))
	}
	return new(mapper.InvitationsIssuedToResponse(out)), nil
}

// SiteInvitationsResend renews a pending invitation: a fresh link that ends the old one, shown once.
func (h *Handlers) SiteInvitationsResend(ctx context.Context, params siteapi.SiteInvitationsResendParams) (*siteapi.SiteIssuedInvitation, error) {
	s := workspaceScope(ctx)
	a := auth.GetSiteAuth(ctx)
	issued, err := h.Invitations.Resend(ctx, s, h.actor(ctx), resources.EntityKey(params.InvitationId))
	if err != nil {
		return nil, err
	}
	return new(mapper.InvitationIssuedToResource(h.invitationIssued(issued, a.User))), nil
}

// invitationIssued pairs an Invitation with its accept link. The copy-link is the invite's own
// delivery, so an Instance without outbound mail still invites; the Invitation's event mails the
// link too. The inviter shown is the caller, who made or renewed it.
func (h *Handlers) invitationIssued(issued invitations.Issued, inviter *ent.User) resources.InvitationIssued {
	inv := issued.Invitation
	inv.Edges.Inviter = inviter
	return resources.InvitationIssued{Invitation: inv, URL: pagelinks.InvitationsToken(issued.Token).On(h.AppURL)}
}

// SiteInvitationsDelete revokes a pending invitation. Owner/admin only.
func (h *Handlers) SiteInvitationsDelete(ctx context.Context, params siteapi.SiteInvitationsDeleteParams) error {
	s := workspaceScope(ctx)

	id := resources.EntityKey(params.InvitationId)

	return h.Invitations.RevokeInvitation(ctx, s, h.actor(ctx), id)
}

// SitePublicInvitationsLookup reveals a pending invite (workspace + email) so the
// public accept page can render. Session-less: the token is the authorization.
func (h *Handlers) SitePublicInvitationsLookup(ctx context.Context, params siteapi.SitePublicInvitationsLookupParams) (*siteapi.SiteInvitationLookupResult, error) {
	inv, err := h.Invitations.PendingInvitation(ctx, params.Token)
	if err != nil {
		return nil, err
	}

	return mapper.InvitationToLookupResult(inv), nil
}

// SitePublicInvitationsAccept turns an invite into a Membership: it attaches an
// Verified User (their own session) or sets up the account (name + password and the
// answers to the Sign-up items, ADR 0062), then joins them to the workspace. Link possession authorizes an address with no Verified
// User; a Verified User's address also needs that User's session.
func (h *Handlers) SitePublicInvitationsAccept(ctx context.Context, req *siteapi.SiteAcceptInvitationInput, params siteapi.SitePublicInvitationsAcceptParams) error {
	// A Verified User's own session is the proof of the address (ADR 0030); the
	// transaction decides whether the address is one, so the session is always passed.
	var sessionEmail emailaddress.Address
	if a := auth.GetSiteAuth(ctx); a != nil {
		sessionEmail = a.User.Email
	}
	name, _ := req.Name.Get()
	password, _ := req.Password.Get()
	// Whether a name and a password are needed at all, and their rules, are the acceptance's to
	// say (a Verified User's address needs neither).
	return h.Users.AcceptInvitationLink(ctx, params.Token, users.InvitationAcceptance{
		Name: string(name), Password: password, SignupItems: inputs.SignupAnswers(req.SignupItems), SessionEmail: sessionEmail,
	})
}
