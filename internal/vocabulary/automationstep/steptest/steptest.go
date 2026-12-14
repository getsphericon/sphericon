// Package steptest names the Steps and paths of a test by a word: ID("A") is a stable UUID, the
// same in every run, so a test reads its tree by name.
package steptest

import (
	"crypto/sha256"
	"regexp"

	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// ID is the Step or path id named name: the first 16 bytes of its SHA-256 as an RFC 9562 version 8
// UUID.
func ID(name string) automationstep.ID {
	sum := sha256.Sum256([]byte(name))
	var id automationstep.ID
	copy(id[:], sum[:16])
	id[6] = id[6]&0x0f | 0x80
	id[8] = id[8]&0x3f | 0x80
	return id
}

var namedID = regexp.MustCompile(`"id":"([^"]*)"`)

// Doc is the JSON document doc with each `"id":"<name>"` written as the UUID ID(name), so a test
// writes the document it expects by the names of its Steps.
func Doc(doc string) string {
	return namedID.ReplaceAllStringFunc(doc, func(m string) string {
		return `"id":"` + ID(namedID.FindStringSubmatch(m)[1]).String() + `"`
	})
}
