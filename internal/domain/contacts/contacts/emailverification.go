package contacts

import (
	"context"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/emailverification"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/optional"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
)

// ErrEmailVerifiedNamesNoEmail refuses a write that verifies an address it does not name: a write
// verifies only the address it names itself, whatever the Contact holds (ADR 0428).
var ErrEmailVerifiedNamesNoEmail = validation.RefuseField(fieldname.EmailVerified, "contacts: the write names no email to verify", i18n.ErrorsContactEmailVerifiedUnnamed)

// ErrEmailVerifiedWithoutEmail refuses a write that takes a verification back and leaves the Contact
// with no email address (ADR 0428).
var ErrEmailVerifiedWithoutEmail = validation.RefuseField(fieldname.EmailVerified, "contacts: the contact has no email to verify", i18n.ErrorsContactEmailMissing)

// EmailVerified is what a write says of the Contact's email address (ADR 0428): a set is how it was
// verified, a clear takes that back and a keep says nothing. A set is about the address the write
// names; a clear about that one, else the one the Contact holds.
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

// VerificationOf is how and when the Contact's email address was verified, nil when nothing verified
// it. One given in a Captured message is there too, and is a Verified address for captured sends
// alone (Verification.CountsFor).
func VerificationOf(c *ent.Contact) *emailverification.Verification {
	if c.EmailVerifiedAt == nil || c.EmailVerifiedVia == nil {
		return nil
	}
	v := &emailverification.Verification{Via: *c.EmailVerifiedVia, VerifiedAt: *c.EmailVerifiedAt, Captured: c.EmailVerifiedCaptured}
	// The release before this one writes another way and leaves the id (ADR 0368).
	if v.Via == emailverifiedvia.Connection {
		v.ConnectionID = lo.FromPtr(c.EmailVerifiedConnectionID)
	}
	return v
}

// verifiesUnnamed reports whether said verifies an address the write does not name, named being
// the one it does, nil when none.
func verifiesUnnamed(said EmailVerified, named *emailaddress.Address) bool {
	_, verifies := said.Get()
	return verifies && named == nil
}

// verification is the fact of a Contact that a write leaves with the address email, or the refusal
// of what it says: of an address the write does not name (named), or of one the Contact has not.
// before is nil for a new Contact.
func (m *Module) verification(before *ent.Contact, email, named *emailaddress.Address, said EmailVerified) (*emailverification.Verification, error) {
	if verifiesUnnamed(said, named) {
		return nil, ErrEmailVerifiedNamesNoEmail
	}
	if said.IsClear() && email == nil {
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

// publishVerified records email.verified when the write that turned before into after made its
// address a Verified address (emailverification.Became). before is nil for a new Contact, whose
// Event says it is one (events.OfNewContact): a bulk load then asks for no Result credit of it.
func (m *Module) publishVerified(ctx context.Context, s *scoped.Scoped, before, after *ent.Contact) error {
	var standing *emailverification.Verification
	newAddress := true
	if before == nil {
		ctx = events.OfNewContact(ctx)
	} else {
		standing, newAddress = VerificationOf(before), !optional.Equal(before.Email, after.Email)
	}
	v := VerificationOf(after)
	if !emailverification.Became(standing, v, newAddress) {
		return nil
	}
	return m.bus.PublishIn(ctx, s, &contactevents.EmailVerified{
		WorkspaceID: s.WorkspaceID(), ContactID: after.ID, Email: lo.FromPtr(after.Email).String(), Via: v.Via,
	})
}

// leavesUnverified reports whether the write that turned before into after gave the Contact an
// address it did not have and left it not verified. before is nil for a new Contact.
func leavesUnverified(before, after *ent.Contact) bool {
	if after.Email == nil {
		return false
	}
	newAddress := before == nil || !optional.Equal(before.Email, after.Email)
	return emailverification.LeavesUnverified(VerificationOf(after), newAddress)
}

// createVerification sets the fact on a new Contact.
func createVerification(q *scoped.ContactScopedCreate, v *emailverification.Verification) {
	if v == nil {
		return
	}
	q.SetEmailVerifiedAt(v.VerifiedAt)
	q.SetEmailVerifiedVia(v.Via)
}

// verificationWriter is an ent update of a Contact, as WriteVerification sets the fact on it.
type verificationWriter[B any] interface {
	SetEmailVerifiedAt(at time.Time) B
	ClearEmailVerifiedAt() B
	SetEmailVerifiedVia(via emailverifiedvia.Via) B
	ClearEmailVerifiedVia() B
	SetEmailVerifiedCaptured(captured bool) B
	SetEmailVerifiedConnectionID(id int64) B
	ClearEmailVerifiedConnectionID() B
}

// WriteVerification lays v over the fact existing holds: it sets nothing when they are one.
func WriteVerification[B any](q verificationWriter[B], existing *ent.Contact, v *emailverification.Verification) {
	switch {
	case optional.Equal(VerificationOf(existing), v):
	case v == nil:
		q.ClearEmailVerifiedAt()
		q.ClearEmailVerifiedVia()
		q.ClearEmailVerifiedConnectionID()
		q.SetEmailVerifiedCaptured(false)
	default:
		q.SetEmailVerifiedAt(v.VerifiedAt)
		q.SetEmailVerifiedVia(v.Via)
		q.SetEmailVerifiedCaptured(v.Captured)
		if v.ConnectionID == 0 {
			q.ClearEmailVerifiedConnectionID()
		} else {
			q.SetEmailVerifiedConnectionID(v.ConnectionID)
		}
	}
}

// heard is what a write from origin says of the address email, the one its Contact would hold. An
// Event source's Identify takes back nothing from a Contact with no address instead of being
// refused: its platform drops a refused message for good.
func heard(origin intakemetrics.Origin, email *emailaddress.Address, said EmailVerified) EmailVerified {
	if origin == intakemetrics.OriginOf(createdvia.EventSource) && email == nil {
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
