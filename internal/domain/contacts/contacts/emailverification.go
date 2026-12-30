package contacts

import (
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/emailverification"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/optional"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
)

// ErrEmailVerifiedWithoutEmail refuses a write that says whether the email address is verified and
// leaves the Contact with none (ADR 0428).
var ErrEmailVerifiedWithoutEmail = validation.RefuseField(fieldname.EmailVerified, "contacts: the contact has no email to verify", i18n.ErrorsContactEmailMissing)

// EmailVerified is what a write says of the Contact's email address (ADR 0428): a set is how it was
// verified, a clear takes that back and a keep says nothing. It is about the address the write
// asserts, else the one the Contact holds.
type EmailVerified = patch.Field[emailverifiedvia.Via]

// EmailVerifiedByServer is what the customer's server says of an address: true verifies it, false
// takes that back and nil says nothing.
func EmailVerifiedByServer(said *bool) EmailVerified {
	return patch.Of(emailverifiedvia.Server, said != nil, said != nil && !*said)
}

// EmailVerifiedTrait is what the emailVerified trait of a server's Identify says of the address
// (ADR 0428): a boolean as EmailVerifiedByServer reads it, and a null nothing. A value of another
// type says nothing either, and is the trait left out, nil when none was.
func EmailVerifiedTrait(traits map[string]any) (EmailVerified, *DroppedTrait) {
	switch value := traits[fieldname.EmailVerified].(type) {
	case nil:
		return patch.Keep[emailverifiedvia.Via](), nil
	case bool:
		return EmailVerifiedByServer(&value), nil
	default:
		return patch.Keep[emailverifiedvia.Via](), &DroppedTrait{Name: fieldname.EmailVerified, Value: value}
	}
}

// VerificationOf is how and when the Contact's email address was verified, nil when it is not a
// Verified address.
func VerificationOf(c *ent.Contact) *emailverification.Verification {
	if c.EmailVerifiedAt == nil || c.EmailVerifiedVia == nil {
		return nil
	}
	return &emailverification.Verification{Via: *c.EmailVerifiedVia, VerifiedAt: *c.EmailVerifiedAt}
}

// verification is the fact of a Contact that a write leaves with the address email, or the refusal
// of what it says of an address the Contact has not. before is nil for a new Contact.
func (m *Module) verification(before *ent.Contact, email *emailaddress.Address, said EmailVerified) (*emailverification.Verification, error) {
	if said.Changes() && email == nil {
		return nil, ErrEmailVerifiedWithoutEmail
	}
	var held *emailaddress.Address
	var standing *emailverification.Verification
	if before != nil {
		held, standing = before.Email, VerificationOf(before)
	}
	return emailverification.After(standing, emailverification.Write{
		NewAddress: !optional.Equal(held, email), Said: said, At: m.now(),
	}), nil
}

// createVerification sets the fact on a new Contact.
func createVerification(q *ent.ContactScopedCreate, v *emailverification.Verification) {
	if v == nil {
		return
	}
	q.SetEmailVerifiedAt(v.VerifiedAt)
	q.SetEmailVerifiedVia(v.Via)
}

// verificationWriter is an ent update of a Contact, as writeVerification sets the fact on it.
type verificationWriter[B any] interface {
	SetEmailVerifiedAt(at time.Time) B
	ClearEmailVerifiedAt() B
	SetEmailVerifiedVia(via emailverifiedvia.Via) B
	ClearEmailVerifiedVia() B
}

// writeVerification lays v over the fact existing holds: it sets nothing when they are one.
func writeVerification[B any](q verificationWriter[B], existing *ent.Contact, v *emailverification.Verification) {
	switch {
	case optional.Equal(VerificationOf(existing), v):
	case v == nil:
		q.ClearEmailVerifiedAt()
		q.ClearEmailVerifiedVia()
	default:
		q.SetEmailVerifiedAt(v.VerifiedAt)
		q.SetEmailVerifiedVia(v.Via)
	}
}

// saidOf is what the write says of the address email, the one its Contact would hold: nothing
// when there is none and the write leaves such a word out (UpsertInput.SkipsUnaddressedVerification).
func (in UpsertInput) saidOf(email *emailaddress.Address, said EmailVerified) EmailVerified {
	if email == nil && in.SkipsUnaddressedVerification {
		return patch.Keep[emailverifiedvia.Via]()
	}
	return said
}

// withoutEmail is the write without its email address and what it says of that address: the word is
// about the address the write names, never about another one the Contact holds.
func (in UpsertInput) withoutEmail() UpsertInput {
	in.Email, in.EmailVerified = nil, patch.Keep[emailverifiedvia.Via]()
	return in
}

// emailOver is the address existing holds once the write is done, and what the write says of it: a
// keep when the write names an address that existing does not take.
func (in UpsertInput) emailOver(existing *ent.Contact) (email *emailaddress.Address, said EmailVerified) {
	given := emailOf(in.Email)
	if given == nil {
		return existing.Email, in.EmailVerified
	}
	if existing.Email == nil || in.replaces(existing) || *given == *existing.Email {
		return given, in.EmailVerified
	}
	return existing.Email, patch.Keep[emailverifiedvia.Via]()
}
