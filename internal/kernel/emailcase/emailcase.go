// Package emailcase keeps the Email case (GLOSSARY "Email case"): every stored address is trimmed
// and lower-cased, so one address is one row whatever case it was typed in, and it matches the same
// address wherever it is stored. Every owner of an address column calls Of on each write and on each
// lookup by address (ADR 0107).
package emailcase

import (
	"strings"

	"github.com/getsphericon/sphericon/internal/kernel/emailaddress"
)

// Of is the address in its Email case: without surrounding spaces, lower-cased, its domain in
// ASCII (ADR 0244). It stays total: what is no address comes back trimmed and lower-cased.
func Of(address string) string {
	if parsed, err := emailaddress.Parse(address); err == nil {
		return parsed.String()
	}
	return strings.ToLower(strings.TrimSpace(address))
}
