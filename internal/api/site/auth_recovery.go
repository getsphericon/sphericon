package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
)

// SiteAuthPasswordResetsCreate asks for a reset link to be mailed (users.Requests.PasswordReset). It
// answers 202 whether or not the address matches an account and whether or not the per-address
// budget is spent, so the endpoint cannot be used to enumerate the addresses that hold a User (the
// per-IP cap answers 429 in the rate limit middleware, before this runs).
func (h *Handlers) SiteAuthPasswordResetsCreate(ctx context.Context, req *siteapi.SiteForgotPasswordInput) error {
	return h.Requests.PasswordReset(ctx, string(req.Email), req.TurnstileToken.Or(""))
}

// SiteAuthPasswordUpdate sets a new password from a reset link (users.Links, through the Sign-up
// module signup, which completes the Sign-up of an Unverified User and then welcomes them). Such a
// completion outside the Sign-up browser asks the Sign-up items, as the verification link does.
func (h *Handlers) SiteAuthPasswordUpdate(ctx context.Context, req *siteapi.SiteResetPasswordInput, params siteapi.SiteAuthPasswordUpdateParams) error {
	link := inputs.ResetPasswordLink(req)
	link.Browser = params.SIGNUPBROWSER.Or("")
	_, err := h.Verification.ResetPasswordLink(ctx, link)
	return err
}

// SiteAuthEmailVerificationsCreate completes a Sign-up from its link (ADR 0030, the Sign-up module signup): the
// token proves the address, so it stamps the Verified email, ends every earlier session,
// joins what a Join link or a Join domain admits them to and welcomes the User, then starts the session through
// the login issuer. The stored password stays only when the request carries the Sign-up browser
// cookie of that password (ADR 0358); any other browser must send a password, which replaces it,
// and the answers to the Sign-up items, which replace the ones given at Sign-up (ADR 0062).
// The cookie is SameSite=Strict: the browser withholds it on the cross-site click from the mail,
// but sends it on the page's own request that follows (same site), which carries the token.
func (h *Handlers) SiteAuthEmailVerificationsCreate(ctx context.Context, req *siteapi.SiteVerifyEmailInput, params siteapi.SiteAuthEmailVerificationsCreateParams) (*siteapi.SiteVerifyEmailResultHeaders, error) {
	link := inputs.VerifyEmailLink(req)
	link.Browser = params.SIGNUPBROWSER.Or("")
	done, err := h.Verification.VerifyEmailLink(ctx, link)
	if err != nil {
		return nil, err
	}
	// The session starts after the epoch bump VerifyEmailLink made, so it is the only one.
	cookie, err := h.Sessions.Issue(done.User, done.Session)
	if err != nil {
		return nil, err
	}
	var landing resources.VerifyEmailLanding
	if done.Landing != nil {
		landing.WorkspaceID = &done.Landing.ID
	}
	return &siteapi.SiteVerifyEmailResultHeaders{
		SetCookie: cookie.String(),
		Response:  mapper.VerifyEmailResultToResource(landing),
	}, nil
}

// SiteAuthEmailChangeConfirmationsCreate applies a requested email change once the new
// address is confirmed via the token sent to it. Public: the link may be opened
// from a browser without a session. The change ends every session of the User
// (ADR 0020); when the confirming request carries a valid session of that same
// User, it continues under a fresh token in the same response. The link alone
// never signs anyone in.
func (h *Handlers) SiteAuthEmailChangeConfirmationsCreate(ctx context.Context, req *siteapi.SiteConfirmEmailChangeInput, params siteapi.SiteAuthEmailChangeConfirmationsCreateParams) (*siteapi.SiteAuthEmailChangeConfirmationsCreateOK, error) {
	raw := params.JWT.Or("")
	sess, _ := h.Sessions.SessionOf(raw)
	confirmed, err := h.Links.ConfirmEmailChange(ctx, req.Token, h.sessionHolder(raw))
	if err != nil {
		return nil, err
	}
	res := &siteapi.SiteAuthEmailChangeConfirmationsCreateOK{}
	if confirmed.Continues {
		cookie, err := h.Sessions.Issue(confirmed.User, sess)
		if err != nil {
			return nil, err
		}
		res.SetCookie = siteapi.NewOptString(cookie.String())
	}
	return res, nil
}

// SiteAuthEmailChangeReversalsCreate restores the former login address using its mailed link.
func (h *Handlers) SiteAuthEmailChangeReversalsCreate(ctx context.Context, req *siteapi.SiteUndoEmailChangeInput) error {
	return h.Verification.UndoEmailChange(ctx, req.Token)
}
