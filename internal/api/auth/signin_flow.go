package auth

import (
	"net/http"
	"time"

	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

// SigninFlowCookie is the name of the cookie that carries a provider sign-in's flow
// between `authorization` and `callback` (ADR 0048).
const SigninFlowCookie = "SIGNIN"

// signinFlowPath is the prefix of the two operations that use the cookie, start and
// callback; the browser sends it to nothing else.
const signinFlowPath = paths.Site + "/sign-in-providers"

// SigninFlow wraps the sealed flow in its cookie: httpOnly, living for ttl, and SameSite=Lax
// (not Strict like the Sign-up browser's): the provider sends the browser back with a
// cross-site top-level redirect, which Strict would withhold the cookie from.
func (s *Sessions) SigninFlow(value string, ttl time.Duration) *http.Cookie {
	return s.cookie(SigninFlowCookie, value, signinFlowPath, int(ttl.Seconds()), http.SameSiteLaxMode)
}

// ClearedSigninFlow is the cookie that removes the flow from the browser.
func (s *Sessions) ClearedSigninFlow() *http.Cookie {
	return s.expired(SigninFlowCookie, signinFlowPath, 0, http.SameSiteLaxMode)
}

// SigninConfirmationCookie is the name of the cookie that binds the mailed link of a provider
// sign-in to the browser the sign-in began in (ADR 0048). Its value is
// signinprovider.Providers.SealConfirmation's.
const SigninConfirmationCookie = "SIGNIN_CONFIRM"

// signinConfirmationPath is the one operation that reads the cookie.
const signinConfirmationPath = paths.Site + "/sign-in-confirmations"

// SigninConfirmation is the cookie that carries the value (httpOnly, SameSite=Strict, scoped to the
// operation that follows the link, living for ttl).
func (s *Sessions) SigninConfirmation(value string, ttl time.Duration) *http.Cookie {
	return s.cookie(SigninConfirmationCookie, value, signinConfirmationPath, int(ttl.Seconds()), http.SameSiteStrictMode)
}
