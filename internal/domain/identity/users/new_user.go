package users

import (
	"github.com/getsphericon/sphericon/internal/domain/identity/consentrecords"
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
