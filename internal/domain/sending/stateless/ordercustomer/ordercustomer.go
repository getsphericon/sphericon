// Package ordercustomer is the rule of what in a store's order names its customer (ADR 0337): the
// digest by which an unsettled delivery is found from its customer's email.
package ordercustomer

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// Digest is the digest a delivery keeps of its customer's email while it waits or has failed: the hex
// SHA-256 of the Workspace and the address in its Email case, so the same address digests apart in
// two Workspaces.
func Digest(workspaceID int64, address emailaddress.Address) string {
	sum := sha256.Sum256(fmt.Appendf(nil, "%d:%s", workspaceID, address))
	return hex.EncodeToString(sum[:])
}

// Of is the Digest of the customer an order names by email in the Workspace, and false when the email
// is no address: a customer nobody could look up by.
func Of(workspaceID int64, email string) (string, bool) {
	address, err := emailaddress.Parse(email)
	if err != nil {
		return "", false
	}
	return Digest(workspaceID, address), true
}
