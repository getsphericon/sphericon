// Package emailverification decides whether a Contact's email address is a Verified address after a
// write (GLOSSARY, ADR 0428). It is a stateless package: the contacts module gathers the facts and
// applies the result.
package emailverification

import (
	"time"

	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
)

// Verification is how and when an address was verified; nil is an address that is not.
type Verification struct {
	Via        emailverifiedvia.Via
	VerifiedAt time.Time
	// Captured says the person's click was in a Captured message (ADR 0058): the address is verified
	// only for a send that is captured too, and is not for any other (CountsFor).
	Captured bool
	// ConnectionID is the Connection the word was given for, 0 for any other way.
	ConnectionID int64
}

// CountsFor reports whether the address is a Verified address for a send, captured saying that its
// sender keeps the message. Whatever is no send asks with false.
func (v *Verification) CountsFor(captured bool) bool {
	return v != nil && (captured || !v.Captured)
}

// Write is what one write of a Contact does to the fact.
type Write struct {
	// NewAddress is true when the Contact holds another address after the write than before it, or
	// none.
	NewAddress bool
	// Said is what the write says of the address the Contact holds after it: a set verifies it that
	// way, a clear takes it back, and a keep says nothing.
	Said patch.Field[emailverifiedvia.Via]
	// Captured says that Said is a click in a Captured message.
	Captured bool
	At       time.Time
	// ConnectionID is the Connection whose subscribers are vouched for, when Said is that word.
	ConnectionID int64
}

// After is the fact once w is done to a Contact whose address had standing. A new address starts out
// not verified. An address verified already keeps how and when it first was, but that a Connection's
// word gives way to any other proof, which takes its place with its own time: the address then stays
// verified when that word is withdrawn. A captured click is weaker than every other proof: it
// verifies only where nothing does, and gives way to any that is not captured. Became says which of
// these made a Verified address.
func After(standing *Verification, w Write) *Verification {
	if w.NewAddress || w.Said.IsClear() {
		standing = nil
	}
	via, says := w.Said.Get()
	if !says {
		return standing
	}
	given := &Verification{Via: via, VerifiedAt: w.At, Captured: w.Captured, ConnectionID: w.ConnectionID}
	if standing != nil && !standing.givesWay(given) {
		return standing
	}
	return given
}

// Withdrawn is the fact once nobody vouches for the subscribers of the Connection id any more: an
// address that rests on that word alone is not verified, and every other keeps its proof. One that
// other, a Connection somebody still vouches for, brought too rests on that one from then on, and was
// verified all along; 0 is none.
func Withdrawn(standing *Verification, id, other int64) *Verification {
	if standing == nil || standing.Via != emailverifiedvia.Connection || standing.ConnectionID != id {
		return standing
	}
	if other == 0 {
		return nil
	}
	moved := *standing
	moved.ConnectionID = other
	return &moved
}

// Became reports whether a write that turned the fact standing into after made the address a
// Verified address: one that was not verified, or one new to the Contact (Write.NewAddress) and
// verified by the same write. A stronger proof of a verified address does not. An address verified by
// a captured click alone is none (CountsFor): the click makes none, and the real proof after it does.
func Became(standing, after *Verification, newAddress bool) bool {
	return after.CountsFor(false) && (newAddress || !standing.CountsFor(false))
}

// givesWay reports whether a standing fact is replaced by a given one: a captured click is the
// weakest proof, then somebody's word for the subscribers of a Connection, and the others are not
// ranked.
func (v *Verification) givesWay(given *Verification) bool {
	if v.Captured || given.Captured {
		return !given.Captured
	}
	return v.Via == emailverifiedvia.Connection && given.Via != emailverifiedvia.Connection
}

// LeavesUnverified reports whether a write that ended in after left an address new to the Contact
// (Write.NewAddress) not verified: what the answer of the write says, whoever the Workspace mails.
func LeavesUnverified(after *Verification, newAddress bool) bool {
	return newAddress && !after.CountsFor(false)
}
