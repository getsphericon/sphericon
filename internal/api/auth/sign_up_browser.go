package auth

import (
	"net/http"
	"time"

	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

// SignUpBrowserCookie is the name of the cookie that makes a browser the Sign-up browser
// (ADR 0030, ADR 0358): a Sign-up and the sign-in of an Unverified User set it, the
// verification link keeps the stored password only when it comes back with it, and neither it nor
// a password reset link asks the Sign-up items again there (ADR 0062). Its value is
// users.Links.SignUpBrowser's.
const SignUpBrowserCookie = "SIGN_UP_BROWSER"

// signUpBrowserCookiePath is the `/site` prefix: the operations that set the cookie and the ones
// that read it (verify, password reset) share no narrower one. The cookie is httpOnly and SameSite=Strict, so the
// browser still sends it to nothing else.
const signUpBrowserCookiePath = paths.Site

// SignUpBrowser is the cookie that carries a Sign-up browser's value (httpOnly,
// SameSite=Strict, scoped to `/site`, living for ttl).
func (s *Sessions) SignUpBrowser(value string, ttl time.Duration) *http.Cookie {
	return s.cookie(SignUpBrowserCookie, value, signUpBrowserCookiePath, int(ttl.Seconds()), http.SameSiteStrictMode)
}
