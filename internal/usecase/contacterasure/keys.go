package contacterasure

import (
	"crypto/sha256"
	"encoding/hex"
)

// hash is how Erasure names an address or a phone number to a consumer of the Erasures
// Export stream (ADR 0045): the lowercase hex SHA-256 of the value, and empty for an empty
// value. Erasure hashes before it publishes, so no address or phone reaches an event job; a
// consumer hashes its own copy of a value the same way to find the rows to delete.
func hash(value string) string {
	if value == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}
