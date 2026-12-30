package businessfacts_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/businessfacts"
)

func TestAnOperationUsesTheIdentifyBeforeItUnlessItNamesAnother(t *testing.T) {
	tests := []struct {
		name      string
		subject   string
		anonymous string
		email     *string
		phone     *string
		want      bool
	}{
		{name: "names nobody", want: true},
		{name: "a blank subject", subject: " \t", want: true},
		{name: "the same subject, padded", subject: " user-1 ", want: true},
		{name: "another subject", subject: "user-2"},
		{name: "an anonymous id", anonymous: "anon-1"},
		{name: "the same subject with an anonymous id", subject: "user-1", anonymous: "anon-1"},
		{name: "an email", email: new("ann@example.com")},
		{name: "an email it clears", email: new("")},
		{name: "a phone", phone: new("+15550100")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, businessfacts.UsesIdentify(tt.subject, "user-1", tt.anonymous, tt.email, tt.phone))
		})
	}
}

func TestAnOperationNamesAPersonByAnyAliasKey(t *testing.T) {
	tests := []struct {
		name, subject, email, phone string
		want                        bool
	}{
		{"none", "", "", "", false},
		{"all blank", " ", "\t", " ", false},
		{"a subject", "user-1", "", "", true},
		{"an email", "", "ann@example.com", "", true},
		{"an international phone", "", "", "+1 415 555 0199", true},
		{"a phone without a country code", "", "", "(415) 555-0199", false},
		{"an email beside a phone that cannot be read", "", "ann@example.com", "call me", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, businessfacts.NamesPerson(tt.subject, tt.email, tt.phone))
		})
	}
}

func TestAPhoneTraitThatIsNotTextIsLeftOutUnlessThereIsAnotherPhone(t *testing.T) {
	tests := []struct {
		name  string
		own   *string
		trait any
		want  bool
	}{
		{name: "a number", trait: json.Number("14155550100"), want: true},
		{name: "a boolean", trait: false, want: true},
		{name: "an object", trait: map[string]any{}, want: true},
		{name: "none"},
		{name: "a text", trait: "call me"},
		{name: "a blank text", trait: " "},
		{name: "a number beside another phone", own: new("+15550100"), trait: json.Number("14155550100")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := businessfacts.PhoneNotText(tt.own, tt.trait)

			assert.Equal(t, tt.want, got)
		})
	}
}
