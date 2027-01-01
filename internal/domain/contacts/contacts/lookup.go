package contacts

import (
	"context"
	"errors"
	"strings"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// AliasKey is which alias key of a Contact a Lookup reads its value as.
type AliasKey string

const (
	AliasKeyEmail     AliasKey = "email"
	AliasKeyPhone     AliasKey = "phone"
	AliasKeySubjectID AliasKey = "subject_id"
)

// Found is what a Lookup answers: the Contact, nil when there is none.
type Found struct {
	Contact *ent.Contact
}

// Lookup is the Contact whose alias key holds value, none when the Workspace has none (ADR 0021). The
// value is read as a write reads it; a blank one, an address that is none and a phone that is no
// international number are refused, where Resolve would only match nothing.
func (m *Module) Lookup(ctx context.Context, s *scoped.Scoped, key AliasKey, value string) (Found, error) {
	if err := validation.MinLength(fieldname.Value, strings.TrimSpace(value), 1); err != nil {
		return Found{}, err
	}
	var by AliasKeys
	switch key {
	case AliasKeyEmail:
		if _, err := validation.ParseEmail(fieldname.Value, value); err != nil {
			return Found{}, err
		}
		by.Email = &value
	case AliasKeyPhone:
		if err := lookupPhone(value); err != nil {
			return Found{}, err
		}
		by.Phone = &value
	case AliasKeySubjectID:
		by.SubjectID = &value
	}
	resolved, err := m.Resolve(ctx, s, by)
	if err != nil || resolved == nil {
		return Found{}, err
	}
	// Read as Get reads it, with what the Contact is shown with.
	c, err := m.Get(ctx, s, resolved.ID)
	if errors.Is(err, ErrNotFound) {
		return Found{}, nil
	}
	return Found{Contact: c}, err
}

// lookupPhone refuses a phone that is no international number. A write asks for a country code or for
// the Contact's country; a lookup has no country to set, so it asks for the code alone.
func lookupPhone(value string) error {
	_, err := e164(&value, nil)
	switch {
	case errors.Is(err, ErrPhoneExtension):
		return ErrPhoneExtension.On(fieldname.Value)
	case err != nil:
		return ErrPhoneInvalid.On(fieldname.Value)
	}
	return nil
}
