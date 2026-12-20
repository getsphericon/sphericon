package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteUserDeleteMe deletes the caller's own User at once (User deletion, ADR 0050) when the
// session holds a fresh proof (ADR 0176, ADR 0330): a Passkey check, a Sign-in provider login, or
// the proof of SiteUserPasswordProofsCreate or SiteUserDeletionLinkProofsCreate. The typed email
// is the console dialog's alone. The use case deletes in one transaction; the handler clears the
// session cookie.
func (h *Handlers) SiteUserDeleteMe(ctx context.Context) (*siteapi.SiteUserDeleteMeNoContent, error) {
	a := auth.GetSiteAuth(ctx)
	if !sessionProof(ctx, "").FreshForDeletionAt(h.Clock()) {
		return nil, users.ErrIdentityProofRequired
	}
	if err := h.UserDeletion.Delete(ctx, a.User.ID); err != nil {
		return nil, err
	}
	return &siteapi.SiteUserDeleteMeNoContent{SetCookie: h.Sessions.Cleared().String()}, nil
}

// SiteUserPasswordProofsCreate proves the User's password, and with a Second factor a code, and
// reissues the acting session with the time of the proof, which User deletion reads. A wrong one
// feeds the Login throttle.
func (h *Handlers) SiteUserPasswordProofsCreate(ctx context.Context, req *siteapi.SitePasswordProofInput) (*siteapi.SiteUserPasswordProofsCreateNoContent, error) {
	a := auth.GetSiteAuth(ctx)
	if err := h.UserDeletion.ProvePassword(ctx, a.User.ID, req.CurrentPassword, req.Code.Or("")); err != nil {
		return nil, err
	}
	cookie, err := h.Sessions.Issue(a.User, a.WithProof(h.Clock()))
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteUserPasswordProofsCreateNoContent{SetCookie: cookie.String()}, nil
}

// SiteUserDeletionLinkProofsCreate proves the mailbox of a User with no password with the token
// of the mailed deletion link, and with a Second factor a code, and reissues the acting session
// with the time of the proof.
func (h *Handlers) SiteUserDeletionLinkProofsCreate(ctx context.Context, req *siteapi.SiteDeletionLinkProofInput) (*siteapi.SiteUserDeletionLinkProofsCreateNoContent, error) {
	a := auth.GetSiteAuth(ctx)
	if err := h.UserDeletion.ProveLink(ctx, a.User.ID, req.Token, req.Code.Or("")); err != nil {
		return nil, err
	}
	cookie, err := h.Sessions.Issue(a.User, a.WithProof(h.Clock()))
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteUserDeletionLinkProofsCreateNoContent{SetCookie: cookie.String()}, nil
}

// SiteUserDeletionLinksCreate mails the one-time deletion link to a User with no password (ADR
// 0050): the link goes to the User's Verified address.
func (h *Handlers) SiteUserDeletionLinksCreate(ctx context.Context) error {
	return h.Requests.DeletionLink(ctx, auth.GetSiteAuth(ctx).User.ID)
}
