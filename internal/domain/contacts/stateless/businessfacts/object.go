// Package businessfacts interprets input facts from Business events without resolving their identity.
package businessfacts

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/getsphericon/sphericon/internal/kernel/phone"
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
func UsesIdentify(subject, identifiedSubject, anonymous string, email, number *string) bool {
	subject = strings.TrimSpace(subject)
	return (subject == "" || subject == identifiedSubject) && email == nil && number == nil && anonymous == ""
}

// NamesPerson reports whether the operation can claim a Contact. A phone does only as an international
// number: one a person typed without a country code names nobody.
func NamesPerson(subject, email, number string) bool {
	if strings.TrimSpace(subject) != "" || strings.TrimSpace(email) != "" {
		return true
	}
	_, err := phone.Normalize(number, "")
	return err == nil
}
