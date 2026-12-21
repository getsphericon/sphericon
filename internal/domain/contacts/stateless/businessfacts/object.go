// Package businessfacts interprets input facts from Business events without resolving their identity.
package businessfacts

import (
	"bytes"
	"encoding/json"
	"strings"
)

// ParseObject decodes an optional JSON object while preserving the lexical form of numbers.
func ParseObject(raw []byte) (map[string]any, bool) {
	if len(raw) == 0 {
		return nil, true
	}
	var value map[string]any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if !json.Valid(raw) || decoder.Decode(&value) != nil || value == nil {
		return nil, false
	}
	return value, true
}

// UsesIdentify reports whether an operation supplies no identity that contradicts its preceding Identify.
func UsesIdentify(subject, identifiedSubject, anonymous string, email, phone *string) bool {
	subject = strings.TrimSpace(subject)
	return (subject == "" || subject == identifiedSubject) && email == nil && phone == nil && anonymous == ""
}

// NamesPerson reports whether the operation can claim a Contact.
func NamesPerson(subject, email string) bool {
	return strings.TrimSpace(subject) != "" || strings.TrimSpace(email) != ""
}
