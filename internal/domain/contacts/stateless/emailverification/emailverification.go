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
}

// Write is what one write of a Contact does to the fact.
type Write struct {
	// NewAddress is true when the Contact holds another address after the write than before it, or
	// none.
	NewAddress bool
	// Said is what the write says of the address the Contact holds after it: a set verifies it that
	// way, a clear takes it back, and a keep says nothing.
	Said patch.Field[emailverifiedvia.Via]
	At   time.Time
}

// After is the fact once w is done to a Contact whose address had standing. A new address starts out
// not verified. An address verified already keeps how and when it first was, but that a Connection's
// word gives way to any other proof, which takes its place with its own time: the address then stays
// verified when that word is withdrawn. Such a replacement is not an address that became verified:
// it was before, so only a nil standing or a new address makes one.
func After(standing *Verification, w Write) *Verification {
	if w.NewAddress || w.Said.IsClear() {
		standing = nil
	}
	via, says := w.Said.Get()
	if !says || (standing != nil && !givesWay(standing.Via, via)) {
		return standing
	}
	return &Verification{Via: via, VerifiedAt: w.At}
}

// Became reports whether a write that turned the fact standing into after made the address a
// Verified address: one that was not verified, or one new to the Contact (Write.NewAddress) and
// verified by the same write. A stronger proof of a verified address does not.
func Became(standing, after *Verification, newAddress bool) bool {
	return after != nil && (standing == nil || newAddress)
}

// givesWay reports whether a standing fact is replaced by a new one: somebody's word for the
// subscribers of a Connection is the weakest proof, and the others are not ranked.
func givesWay(standing, via emailverifiedvia.Via) bool {
	return standing == emailverifiedvia.Connection && via != emailverifiedvia.Connection
}
