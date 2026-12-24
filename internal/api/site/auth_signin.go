package site

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/domain/identity/signinprovider"
	"github.com/getsphericon/sphericon/internal/domain/identity/signup"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/vocabulary/signinreason"
)

// SiteAuthSignInProvidersList lists the Sign-in providers the Instance enabled, for the buttons
// of the login and sign up pages (empty when none is configured), and whether sign-up is open
// (ADR 0237), asked at every request so that a Staff member's closing shows at once.
func (h *Handlers) SiteAuthSignInProvidersList(ctx context.Context) (*siteapi.SiteSigninProviders, error) {
	signUpOpen, err := h.SignUpSwitch.Open(ctx)
	if err != nil {
		return nil, err
	}
	// The widget's site key is empty unless the bot check is on (ADR 0237).
	return new(mapper.SigninProvidersListToResource(resources.SigninProviders{
		Items: h.Signin.Enabled(), SignUpOpen: signUpOpen, TurnstileSiteKey: h.BotCheck.SiteKey(),
	})), nil
}

// SiteAuthSignInProviderAuthorizationGet begins a provider sign-in (ADR 0048): it draws the flow, keeps it in
// the signed flow cookie with the `return_to` that survived validation, and redirects the
// browser to the provider.
func (h *Handlers) SiteAuthSignInProviderAuthorizationGet(_ context.Context, params siteapi.SiteAuthSignInProviderAuthorizationGetParams) (*siteapi.SiteAuthSignInProviderAuthorizationGetFound, error) {
	authURL, flow, err := h.Signin.Start(params.Provider, signinprovider.SafeReturnTo(params.ReturnTo.Or("")))
	if err != nil {
		return nil, err
	}
	flow.Invitation = params.Invitation.Or("")
	flow.JoinLink = params.Join.Or("")
	sealed, err := h.Signin.SealFlow(flow)
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteAuthSignInProviderAuthorizationGetFound{
		Location:  authURL,
		SetCookie: h.Sessions.SigninFlow(sealed, signinprovider.FlowTTL).String(),
	}, nil
}

// SiteAuthSignInProviderCallback is where the provider sends the browser back. Whatever happens it
// answers with a redirect: to the page the flow began from with the session cookie, or to
// the login page with the Reason, which the SPA renders. A callback that is not for a flow
// this browser began (no cookie, another state) is refused before the provider is asked
// anything. The sign-in itself is the Sign-up module's (signup.ProviderSignIn.SignInWithProvider); what it
// did becomes the cookie or the redirect here.
func (h *Handlers) SiteAuthSignInProviderCallback(ctx context.Context, params siteapi.SiteAuthSignInProviderCallbackParams) (*siteapi.SiteAuthSignInProviderCallbackFound, error) {
	if !h.Signin.Has(params.Provider) {
		return h.signinRefused(signinprovider.Flow{}, signinreason.ProviderUnavailable), nil
	}
	flow, err := h.Signin.OpenFlow(params.SIGNIN.Or(""), params.Provider)
	if err != nil || !flow.StateMatches(params.State.Or("")) {
		return h.signinRefused(signinprovider.Flow{}, signinreason.InvalidState), nil
	}
	if params.Error.Set {
		return h.signinRefused(flow, providerErrorReason(params.Error.Value)), nil
	}
	if params.Code.Or("") == "" {
		return h.signinRefused(flow, signinreason.ProviderError), nil
	}

	session := params.JWT.Or("")
	in := inputs.SigninCallback(params)
	in.Flow = flow
	in.Session = h.sessionHolder(session)
	res, err := h.ProviderSignIn.SignInWithProvider(ctx, in)
	if refused, ok := errors.AsType[*users.SigninRefusedError](err); ok {
		return h.signinRefused(flow, refused.Reason), nil
	}
	if err != nil {
		return nil, err
	}
	return h.signinAnswered(flow, session, res)
}

// SiteAuthSignInConfirmationsCreate follows the link mailed to confirm a provider sign-in
// (ADR 0048): the Sign-up module finishes the sign-in in the browser it began in, and what it did is
// answered as the callback answers it, as the page to go on to.
func (h *Handlers) SiteAuthSignInConfirmationsCreate(ctx context.Context, req *siteapi.SiteSigninConfirmationInput, params siteapi.SiteAuthSignInConfirmationsCreateParams) (*siteapi.SiteSigninConfirmationResultHeaders, error) {
	// A cookie that does not open is no cookie: the sign-in module refuses the browser.
	flow, err := h.Signin.OpenConfirmation(params.SIGNINCONFIRM.Or(""))
	if err != nil {
		flow = signinprovider.Flow{}
	}
	var found *siteapi.SiteAuthSignInProviderCallbackFound
	in := inputs.SigninConfirmation(req)
	in.BrowserPendingID = flow.PendingID
	res, err := h.ProviderSignIn.ConfirmSignIn(ctx, in)
	refused, isRefused := errors.AsType[*users.SigninRefusedError](err)
	switch {
	case isRefused:
		found = h.signinRefused(flow, refused.Reason)
	case err != nil:
		return nil, err
	default:
		// The browser's session, if any, plays no part: a confirmation is never a link flow.
		if found, err = h.signinAnswered(flow, "", res); err != nil {
			return nil, err
		}
	}
	answer := &siteapi.SiteSigninConfirmationResultHeaders{Response: siteapi.SiteSigninConfirmationResult{Location: found.Location}}
	// Only a session cookie is passed on: the flow cookie of another sign-in under way stays.
	if !isRefused && res.Outcome == signup.SignedIn {
		answer.SetCookie = found.SetCookie
	}
	return answer, nil
}

// signinAnswered is the redirect of what a sign-in did: the session cookie, or the screen it goes
// on at.
func (h *Handlers) signinAnswered(flow signinprovider.Flow, session string, res *signup.ProviderSignInResult) (*siteapi.SiteAuthSignInProviderCallbackFound, error) {
	switch res.Outcome {
	case signup.ConfirmationDue:
		return h.signinAwaitingLink(flow, res.Pending)
	case signup.PendingSignupKept:
		token, err := h.Links.PendingSignupReference(res.Pending)
		if err != nil {
			return nil, err
		}
		return h.signinHeld(flow, pagelinks.SignUpPending(), "token", token), nil
	case signup.SecondFactorDue:
		// The login page finishes it through the same second step as after a password.
		challenge, err := h.UserLogin.Challenge(res.User, res.ChallengeBinding, flow.Provider, res.At)
		if err != nil {
			return nil, err
		}
		// The Invitation or the Join link of the flow is left to the signed-in User (ADR 0048):
		// the second step leads to its page.
		if page, ok := admissionPage(flow); ok {
			flow.ReturnTo = page.String()
		}
		return h.signinHeld(flow, pagelinks.SignInSecondFactor(), "challenge", challenge), nil
	case signup.IdentityLinked, signup.SignedIn:
		current, _ := h.Sessions.SessionOf(session)
		return h.signinLanded(flow, res.Session(current), res)
	}
	return nil, fmt.Errorf("signin: unhandled outcome %d", res.Outcome)
}

// signinAwaitingLink is the redirect of a sign-in that waits for its mailed link: to the screen
// that says so, with the cookie that lets this browser, and no other, follow the link. With no
// pending sign-up no link was mailed (the address's mail budget is spent); the screen is the same, so
// it does not tell, and a cookie of an earlier link stays.
func (h *Handlers) signinAwaitingLink(flow signinprovider.Flow, pending *ent.PendingSignup) (*siteapi.SiteAuthSignInProviderCallbackFound, error) {
	cookie := h.Sessions.ClearedSigninFlow()
	if pending != nil {
		// One Set-Cookie per response: the spent flow cookie is left to expire, its code being used.
		value, err := h.Signin.SealConfirmation(flow, pending.ID, users.SigninConfirmationTTL)
		if err != nil {
			return nil, err
		}
		cookie = h.Sessions.SigninConfirmation(value, users.SigninConfirmationTTL)
	}
	return &siteapi.SiteAuthSignInProviderCallbackFound{
		Location:  pagelinks.SignInConfirm().String(),
		SetCookie: siteapi.NewOptString(cookie.String()),
	}, nil
}

// signinLanded is the redirect of a flow that succeeded: the session sess of the User the
// sign-in landed on, to the page the flow began from, or to the home page (the settings page
// for a link).
func (h *Handlers) signinLanded(flow signinprovider.Flow, sess sessions.Session, res *signup.ProviderSignInResult) (*siteapi.SiteAuthSignInProviderCallbackFound, error) {
	cookie, err := h.Sessions.Issue(res.User, sess)
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteAuthSignInProviderCallbackFound{
		Location:  cmp.Or(flow.ReturnTo, flowPage(flow, false).String()),
		SetCookie: siteapi.NewOptString(cookie.String()),
	}, nil
}

// flowPage is the page a flow lands on by default: the settings page for a link, and for a
// sign-in the home page, or when it was refused the page it began from: of its Invitation or
// Join link, which tells the person why they were not let in, else the login page.
func flowPage(flow signinprovider.Flow, refused bool) applink.Link {
	switch {
	case flow.LinkUserID != 0:
		return pagelinks.AccountSecurity()
	case !refused:
		return pagelinks.Home()
	}
	if page, ok := admissionPage(flow); ok {
		return page
	}
	return pagelinks.SignIn()
}

// admissionPage is the page of the Invitation or the Join link the flow began from, if any.
func admissionPage(flow signinprovider.Flow) (applink.Link, bool) {
	// The Join link comes first, as in the sign-in itself, which joins by it when a flow has both.
	switch {
	case flow.JoinLink != "":
		return pagelinks.JoinToken(flow.JoinLink), true
	case flow.Invitation != "":
		return pagelinks.InvitationsToken(flow.Invitation), true
	}
	return applink.Link{}, false
}

// signinRefused is the redirect of a flow that did not succeed: the login page with the
// Reason (the settings page for a link), and the flow cookie cleared so a finished flow
// leaves nothing behind. A refusal before any flow was opened passes the zero Flow.
func (h *Handlers) signinRefused(flow signinprovider.Flow, reason signinreason.Reason) *siteapi.SiteAuthSignInProviderCallbackFound {
	return &siteapi.SiteAuthSignInProviderCallbackFound{
		Location:  flowPage(flow, true).With(url.Values{"error": {string(reason)}}).String(),
		SetCookie: siteapi.NewOptString(h.Sessions.ClearedSigninFlow().String()),
	}
}

// providerErrorReason maps the `error` a provider sent back (RFC 6749 section 4.1.2.1) to the
// Reason shown: a person who said no is told so, anything else is the provider's failure.
func providerErrorReason(code string) signinreason.Reason {
	if code == "access_denied" {
		return signinreason.Denied
	}
	return signinreason.ProviderError
}
