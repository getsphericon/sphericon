package site

import (
	"context"
	"net/url"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/signinprovider"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
)

// signinHeld is the redirect of a provider sign-in that goes on at a screen of the login flow: to
// page, with the signed value it asks for under param (the reference of a pending sign-up held for
// the Sign-up items, ADR 0062, or the second-factor challenge) and the page the flow began from. No
// session starts, and the spent flow cookie is cleared.
func (h *Handlers) signinHeld(flow signinprovider.Flow, page applink.Link, param, value string) *siteapi.SiteAuthSigninCallbackFound {
	next := url.Values{param: {value}}
	if flow.ReturnTo != "" {
		next.Set("redirect", flow.ReturnTo)
	}
	return &siteapi.SiteAuthSigninCallbackFound{
		Location:  page.With(next).String(),
		SetCookie: siteapi.NewOptString(h.Sessions.ClearedSigninFlow().String()),
	}
}

// SiteAuthSigninPending shows the screen of a pending sign-up who the provider proved.
func (h *Handlers) SiteAuthSigninPending(ctx context.Context, params siteapi.SiteAuthSigninPendingParams) (*siteapi.SitePendingSignup, error) {
	pending, err := h.Links.PendingSignup(ctx, params.Token)
	if err != nil {
		return nil, err
	}
	res := mapper.PendingSignupToResource(pending)
	res.Provider = h.Signin.DisplayName(pending.Provider)
	return res, nil
}

// SiteAuthSigninPendingSubmit completes a pending sign-up with the answers to the Sign-up items
// (ADR 0062): the Sign-up module resolves the reference, checks the answers as the provider
// screen's, creates the User and what comes with it in one transaction and records the login, and
// the session starts as at the end of a provider sign-in, at the time of that sign-in.
func (h *Handlers) SiteAuthSigninPendingSubmit(ctx context.Context, req *siteapi.SiteSigninPendingSubmitInput) (*siteapi.SiteAuthSigninPendingSubmitNoContent, error) {
	done, err := h.SignUp.CompletePendingSignup(ctx, req.Token, inputs.SignupAnswers(req.SignupItems))
	if err != nil {
		return nil, err
	}
	held := done.PendingSignup
	cookie, err := h.Sessions.Issue(done.User, auth.Session{Method: auth.MethodProvider, ProviderLoginAt: held.CreatedAt})
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteAuthSigninPendingSubmitNoContent{SetCookie: cookie.String()}, nil
}

// SiteAuthSigninPendingDecline deletes a pending sign-up: nothing is created. A reference that
// names nothing open any more is declined already.
func (h *Handlers) SiteAuthSigninPendingDecline(ctx context.Context, req *siteapi.SiteSigninPendingDeclineInput) error {
	return h.Links.DeclinePendingSignup(ctx, req.Token)
}

// sessionHolder is the User a raw session token of a public operation belongs to, and the epoch it
// was issued under: the zero holder for a token that does not verify.
func (h *Handlers) sessionHolder(raw string) users.SessionHolder {
	if id, epoch, ok := h.Sessions.Holder(raw); ok {
		return users.SessionHolder{UserID: id, Epoch: epoch}
	}
	return users.SessionHolder{}
}
