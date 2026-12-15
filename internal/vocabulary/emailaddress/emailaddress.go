// Package emailaddress holds Address, an email address in its Email case (GLOSSARY "Email case"):
// trimmed, lower-cased, its domain in ASCII, converted by UTS 46 (ADR 0244). An Address is made
// only by Parse, so one address typed two ways is one value.
package emailaddress

import (
	"errors"
	"net/mail"
	"strings"

	"golang.org/x/net/idna"

	"github.com/getsphericon/sphericon/internal/kernel/bounds/emailaddressbounds"
)

var (
	// ErrRequired is an address that is empty once trimmed.
	ErrRequired = errors.New("emailaddress: address is required")
	// ErrInvalid is an address that is no single bare address, whose domain does not convert to
	// ASCII, or whose ASCII form is longer than the contract's EmailAddress allows.
	ErrInvalid = errors.New("emailaddress: invalid address")
)

// Address is an email address in its Email case. Make one with Parse; the zero value is none.
type Address string

// Parse puts raw in its Email case, or refuses it with ErrRequired or ErrInvalid.
func Parse(raw string) (Address, error) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return "", ErrRequired
	}
	if i := strings.LastIndex(s, "@"); i >= 0 {
		domain, err := idna.Lookup.ToASCII(s[i+1:])
		if err != nil {
			return "", ErrInvalid
		}
		s = s[:i+1] + domain
	}
	if len(s) > emailaddressbounds.EmailAddressMaxLength {
		return "", ErrInvalid
	}
	if parsed, err := mail.ParseAddress(s); err != nil || parsed.Address != s {
		return "", ErrInvalid
	}
	return Address(s), nil
}

// MarshalText is the address in its Email case, the text UnmarshalText reads back.
func (a Address) MarshalText() ([]byte, error) { return []byte(a), nil }

// UnmarshalText reads text through Parse, so an address read from JSON (a provider's sealed
// config) is in its Email case or refused with ErrInvalid. Blank text is the zero Address, the one
// a config that names no address has: the reader of the config decides whether it needs one.
func (a *Address) UnmarshalText(text []byte) error {
	if strings.TrimSpace(string(text)) == "" {
		*a = ""
		return nil
	}
	parsed, err := Parse(string(text))
	if err != nil {
		return err
	}
	*a = parsed
	return nil
}

// String is the address in its Email case.
func (a Address) String() string { return string(a) }

// Local is the part before the last "@".
func (a Address) Local() string {
	local, _ := a.split()
	return local
}

// Domain is the ASCII domain after the last "@".
func (a Address) Domain() string {
	_, domain := a.split()
	return domain
}

func (a Address) split() (local, domain string) {
	i := strings.LastIndex(string(a), "@")
	if i < 0 {
		return "", ""
	}
	return string(a)[:i], string(a)[i+1:]
}
