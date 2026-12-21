package callbackinterpretation

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// CustomerHash is the digest a store order delivery keeps of its customer's email while it waits or
// has failed, by which an Erasure and a Privacy request find it (ADR 0337): the hex SHA-256 of the
// Workspace and the address in its Email case, so the same address hashes apart in two Workspaces.
// An address that does not parse names no customer it could be found by, and has no digest ("").
func CustomerHash(workspaceID int64, address string) string {
	parsed, err := emailaddress.Parse(address)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(fmt.Appendf(nil, "%d:%s", workspaceID, parsed))
	return hex.EncodeToString(sum[:])
}
