// Package testsendreceipts names the opaque references a Test send leaves for callback
// correlation, Contact erasure and retention. No receipt holds a mailbox or provider id.
package testsendreceipts

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/getsphericon/sphericon/internal/kernel/emailcase"
)

// Destination is the Workspace-specific digest of a normalized mailbox.
func Destination(workspaceID int64, address string) string {
	sum := sha256.Sum256(fmt.Appendf(nil, "%d:%s", workspaceID, emailcase.Of(address)))
	return hex.EncodeToString(sum[:])
}

// Message is the digest of the opaque message reference the provider returned on acceptance.
func Message(id string) string {
	sum := sha256.Sum256([]byte(id))
	return hex.EncodeToString(sum[:])
}
