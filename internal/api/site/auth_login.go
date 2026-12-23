package site

import (
	"context"
	"fmt"
	"net/http"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/login"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
)

// SiteAuthSessionCreate is the one route that starts a session (ADR 0020), by the User's Login
// (userlogin.Module.Password). It consults the Login throttle first (ADR 0025): while the
// address's delay runs it answers 429 even for a correct password, else guessing until one
// attempt succeeds would skip the delay. An unknown email, a wrong password and a User without a
// password all answer the same 401, after the same password hash work, and all count as a failure
// of the address. With the right password, an Unverified User is stopped by the gate (ADR 0030)
// with no session, no challenge and nothing counted: the outcome sends them to verify the address,
// and the browser becomes the Sign-up browser, so the link opened in it keeps the password
// (ADR 0358). The refusals are the login module's errors. A success resets the counter, is
// recorded as `user.login` in each of the User's Workspaces (ADR 0022) and sets the session cookie.
//
// A User with an active Second factor gets a challenge instead of the cookie, and
// the counter is not reset: only the second step resets it, else knowing the
// password would buy a fresh round of code guesses on every login.
func (h *Handlers) SiteAuthSessionCreate(ctx context.Context, req *siteapi.SiteLoginInput) (*siteapi.SiteLoginResultHeaders, error) {
	res, err := h.UserLogin.Password(ctx, req.Email, req.Password)
	if err != nil {
		return nil, err
	}
	switch res.Outcome {
	case login.SecondFactor:
		return &siteapi.SiteLoginResultHeaders{Response: siteapi.SiteLoginResult{
			Outcome:   siteapi.SiteLoginOutcomeChallenge,
			Challenge: siteapi.NewOptString(res.Challenge),
		}}, nil
	case login.Gated:
		return &siteapi.SiteLoginResultHeaders{
			SetCookie: siteapi.NewOptString(h.Sessions.SignUpBrowser(res.Browser, users.VerificationLinkTTL).String()),
			Response:  siteapi.SiteLoginResult{Outcome: siteapi.SiteLoginOutcomeUnverified},
		}, nil
	case login.Authenticated:
		return sessionResult(h.Sessions.Issue(res.Principal, res.Session))
	}
	return nil, fmt.Errorf("login: unhandled outcome %d", res.Outcome)
}

// sessionResult is the answer of a sign-in whose session was just issued: its cookie.
func sessionResult(cookie *http.Cookie, err error) (*siteapi.SiteLoginResultHeaders, error) {
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteLoginResultHeaders{
		SetCookie: siteapi.NewOptString(cookie.String()),
		Response:  siteapi.SiteLoginResult{Outcome: siteapi.SiteLoginOutcomeSession},
	}, nil
}

// SiteAuthSessionDelete ends the session on this browser by clearing its cookie. A token
// copied elsewhere stays valid until it expires or the User's epoch is bumped.
func (h *Handlers) SiteAuthSessionDelete(context.Context) (*siteapi.SiteAuthSessionDeleteNoContent, error) {
	return &siteapi.SiteAuthSessionDeleteNoContent{SetCookie: h.Sessions.Cleared().String()}, nil
}
