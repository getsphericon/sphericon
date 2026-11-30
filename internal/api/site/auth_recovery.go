package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
)

// SiteAuthForgotPassword asks for a reset link to be mailed (users.Requests.PasswordReset). It
// answers 202 whether or not the address matches an account and whether or not the per-address
// budget is spent, so the endpoint cannot be used to enumerate the addresses that hold a User (the
// per-IP cap answers 429 in the rate limit middleware, before this runs).
func (h *Handlers) SiteAuthForgotPassword(ctx context.Context, req *siteapi.SiteForgotPasswordInput) error {
	return h.requests.PasswordReset(ctx, string(req.Email))
}

// SiteAuthResetPassword sets a new password from a reset link (users.Links, through the Sign-up
// module signup, which completes the Sign-up of an Unverified User and then welcomes them).
func (h *Handlers) SiteAuthResetPassword(ctx context.Context, req *siteapi.SiteResetPasswordInput) error {
	_, err := h.signUp.ResetPasswordLink(ctx, req.Token, req.Password)
	return err
}

// SiteAuthVerifyEmail completes a Sign-up from its link (ADR 0030, the Sign-up module signup): the
// token proves the address, so it stamps the Verified email, ends every earlier session,
// creates the User's first Workspace and welcomes the User, then starts the session through
// the login issuer. The password stored at Sign-up stays only when the request carries the
// Sign-up browser cookie the token was minted for; any other browser must send a password,
// which replaces it.
func (h *Handlers) SiteAuthVerifyEmail(ctx context.Context, req *siteapi.SiteVerifyEmailInput, params siteapi.SiteAuthVerifyEmailParams) (*siteapi.SiteVerifyEmailResultHeaders, error) {
	link := inputs.VerifyEmailLink(req)
	link.Browser = params.SIGNUPBROWSER.Or("")
	done, err := h.signUp.VerifyEmailLink(ctx, link)
	if err != nil {
		return nil, err
	}
	verified, landing := done.User, done.Landing
	// The session starts after the epoch bump VerifyEmailLink made, so it is the only one.
	cookie, err := h.sessions.Issue(verified, auth.Session{Method: auth.MethodEmail})
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteVerifyEmailResultHeaders{
		SetCookie: cookie.String(),
		Response:  mapper.VerifyEmailResultToResource(landing),
	}, nil
}

// SiteAuthConfirmEmailChange applies a requested email change once the new
// address is confirmed via the token sent to it. Public: the link may be opened
// from a browser without a session. The change ends every session of the User
// (ADR 0020); when the confirming request carries a valid session of that same
// User, it continues under a fresh token in the same response. The link alone
// never signs anyone in.
func (h *Handlers) SiteAuthConfirmEmailChange(ctx context.Context, req *siteapi.SiteConfirmEmailChangeInput, params siteapi.SiteAuthConfirmEmailChangeParams) (*siteapi.SiteAuthConfirmEmailChangeOK, error) {
	raw := params.JWT.Or("")
	// A token that records no known method is an invalid session: it is not continued.
	var holder users.SessionHolder
	sess, valid := h.sessions.SessionOf(raw)
	if id, epoch, ok := h.sessions.Holder(raw); ok && valid {
		holder = users.SessionHolder{UserID: id, Epoch: epoch}
	}
	confirmed, err := h.links.ConfirmEmailChange(ctx, req.Token, holder)
	if err != nil {
		return nil, err
	}
	res := &siteapi.SiteAuthConfirmEmailChangeOK{}
	if confirmed.Continues {
		cookie, err := h.sessions.Issue(confirmed.User, sess)
		if err != nil {
			return nil, err
		}
		res.SetCookie = siteapi.NewOptString(cookie.String())
	}
	return res, nil
}

// SiteAuthUndoEmailChange restores the former login address using its mailed link.
func (h *Handlers) SiteAuthUndoEmailChange(ctx context.Context, req *siteapi.SiteUndoEmailChangeInput) error {
	return h.links.UndoEmailChange(ctx, req.Token)
}
