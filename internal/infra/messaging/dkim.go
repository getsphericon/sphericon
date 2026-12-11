package messaging

import (
	"errors"
	"strings"
)

// ErrUnverifiedSendingDomain is returned by the send path when a workspace
// message's From domain is not a verified sending domain (ADR 0010 slice 3): a
// verified domain is required to send. Callers translate it — RFC 7807 on the
// sync transactional API, a failed recipient/run on the async broadcast and
// automation surfaces.
var ErrUnverifiedSendingDomain = errors.New("the sending domain of the From is not verified")

// DomainOf returns the lower-cased domain of an email address, or "" when there
// is no single "@".
func DomainOf(email string) string {
	_, domain, _ := strings.CutLast(email, "@")
	return strings.ToLower(domain)
}
