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

// After is the fact once w is done to a Contact whose address had standing: a new address starts out
// not verified, and an address verified already keeps how and when it first was.
func After(standing *Verification, w Write) *Verification {
	if w.NewAddress || w.Said.IsClear() {
		standing = nil
	}
	via, says := w.Said.Get()
	if standing != nil || !says {
		return standing
	}
	return &Verification{Via: via, VerifiedAt: w.At}
}
