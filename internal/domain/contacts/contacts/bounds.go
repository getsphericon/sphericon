package contacts

import (
	"github.com/getsphericon/sphericon/internal/kernel/bounds/contactbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// checked refuses a Contact's address and the bounded core attributes a write sets, whoever made
// the write (ADR 0107): the address must be one bare address of the contract's length
// (validation.ParseEmail), the city, the locale and the avatar within the contract's lengths, and the
// locale and the avatar of the contract's patterns. A nil value is not set by the write. The
// address comes back in its Email case.
func checked(email, city, country, locale, avatar *string) (*string, error) {
	if email != nil {
		address, err := validation.ParseEmail(FieldEmail, *email)
		if err != nil {
			return nil, err
		}
		email = new(address.String())
	}
	for _, f := range []struct {
		field, pattern string
		value          *string
		max            int
	}{
		{fieldname.City, "", city, contactbounds.CityMaxLength},
		{fieldname.Country, contactbounds.CountryCodePattern, country, len("US")},
		{fieldname.Locale, contactbounds.LocaleTagPattern, locale, contactbounds.LocaleMaxLength},
		{fieldname.Avatar, contactbounds.ImageURLPattern, avatar, contactbounds.AvatarMaxLength},
	} {
		if f.value == nil {
			continue
		}
		if err := validation.MaxLength(f.field, *f.value, f.max); err != nil {
			return nil, err
		}
		if f.pattern == "" {
			continue
		}
		if err := validation.Pattern(f.field, *f.value, f.pattern); err != nil {
			return nil, err
		}
	}
	return email, nil
}
