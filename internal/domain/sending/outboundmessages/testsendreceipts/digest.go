// Package testsendreceipts names the opaque references a Test send leaves for callback
// correlation and Contact erasure. No receipt holds a mailbox or provider id.
package testsendreceipts

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// Destination is the Workspace-specific digest of a normalized mailbox.
func Destination(workspaceID int64, address string) string {
	sum := sha256.Sum256(fmt.Appendf(nil, "%d:%s", workspaceID, mailbox(address)))
	return hex.EncodeToString(sum[:])
}

// mailbox is address in its Email case, "" when it is no address.
func mailbox(address string) emailaddress.Address {
	if parsed, err := emailaddress.Parse(address); err == nil {
		return parsed
	}
	return ""
}

// Message is the digest of the opaque message reference the provider returned on acceptance.
func Message(id string) string {
	sum := sha256.Sum256([]byte(id))
	return hex.EncodeToString(sum[:])
}
