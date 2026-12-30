// Package testshare decides who receives the test share of a Split test, and which Variant (ADR 0152).
package testshare

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
)

// Share is how the plan splits the audience of one Split test.
type Share struct {
	BroadcastID int64
	// Percent of the audience that is in the test share.
	Percent int
	// Variants is how many Variants the test share is split over.
	Variants int
}

// Assign reports whether the Contact is in the test share and, when it is, the index of its Variant
// in the Broadcast's order. It reads nothing but the two ids, so a re-planned Broadcast assigns
// every Contact as before.
func (s Share) Assign(contactID int64) (inTest bool, variant int) {
	sum := sha256.Sum256(fmt.Appendf(nil, "split:%d:%d", s.BroadcastID, contactID))
	if int(binary.BigEndian.Uint32(sum[:4])%100) >= s.Percent {
		return false, 0
	}
	return true, int(binary.BigEndian.Uint32(sum[4:8])) % max(s.Variants, 1)
}
