package messaging

import (
	"errors"

	"github.com/getsphericon/sphericon/internal/kernel/emailaddress"
)

// ErrUnverifiedSendingDomain is returned by the send path when a workspace
// message's From domain is not a verified sending domain (ADR 0010 slice 3): a
// verified domain is required to send. Callers translate it — RFC 7807 on the
// sync transactional API, a failed recipient/run on the async broadcast and
// automation surfaces.
var ErrUnverifiedSendingDomain = errors.New("the sending domain of the From is not verified")

// DomainOf returns the ASCII domain of an email address, or "" when it is no address.
func DomainOf(email string) string {
	address, err := emailaddress.Parse(email)
	if err != nil {
		return ""
	}
	return address.Domain()
}
