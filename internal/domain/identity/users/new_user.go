package users

import (
	"github.com/getsphericon/sphericon/internal/domain/identity/consentrecords"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// NewUser is a User a Sign-up creates (internal/domain/identity/signup), with the Consent
// records its answers make, written in the transaction that creates the User.
type NewUser struct {
	Name         string
	Email        emailaddress.Address
	PasswordHash string
	// SurveyDue: the Instance asks the Sign-up survey, so the User owes it, unless a Join link
	// admits them (JoinLinkID).
	SurveyDue bool
	Consents  consentrecords.Consents
	// JoinLinkID is the Join link the Sign-up came from (ADR 0317), nil for none: the User joins
	// its Workspace when the address is verified, or at once on an install with verification off.
	JoinLinkID *int64
}

// BrowserHash is the hash of a Sign-up browser cookie's value, empty for no cookie.
func BrowserHash(value string) string {
	if value == "" {
		return ""
	}
	return credentials.HashSecret(value)
}

// SameBrowser reports whether a request's Sign-up browser cookie value is the one whose hash a
// verification token carries. A token minted without a hash (a link asked for from a browser
// that holds no cookie) matches no browser.
func SameBrowser(tokenHash, cookieValue string) bool {
	if tokenHash == "" || cookieValue == "" {
		return false
	}
	return credentials.VerifySecret(cookieValue, tokenHash)
}
