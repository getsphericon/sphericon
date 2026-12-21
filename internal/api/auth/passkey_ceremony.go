package auth

import (
	"net/http"
	"time"

	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

// PasskeyCeremonyCookie is the name of the cookie that carries a Passkey ceremony's challenge
// between `begin` and `finish` (ADR 0052).
const PasskeyCeremonyCookie = "PASSKEY"

// PasskeyCeremonyPath is the prefix of the registration and Passkey check operations that use the
// cookie: `/me` holds the challenges and what they end in, a path matches whole segments, and a
// ceremony is sealed for its purpose, so a registration's cookie finishes no check.
const PasskeyCeremonyPath = paths.Site + "/me"

// PasskeyLoginPath is the prefix of the Passkey challenge and sign-in operations that use the cookie: `/session`
// holds both, and a path matches whole segments, so `/session/passkey` would miss the challenge.
const PasskeyLoginPath = paths.Site + "/session"

// PasskeyCeremony wraps the sealed ceremony in its cookie: httpOnly, SameSite=Strict (a
// ceremony begins and finishes in one page), living for ttl and sent only to path.
func (s *Sessions) PasskeyCeremony(path, value string, ttl time.Duration) *http.Cookie {
	return &http.Cookie{
		Name: PasskeyCeremonyCookie, Value: value, Path: path, MaxAge: int(ttl.Seconds()),
		HttpOnly: true, Secure: s.secure, SameSite: http.SameSiteStrictMode,
	}
}
