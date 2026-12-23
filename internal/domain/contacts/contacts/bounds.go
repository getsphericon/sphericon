package contacts

import (
	"github.com/getsphericon/sphericon/internal/kernel/bounds/contactbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// bounded are the values of a write that checked holds to the contract; a nil one is not set by it.
type bounded struct {
	firstName, lastName, city, country, locale, avatar *string
}

func (a Attributes) bounded() bounded {
	return bounded{a.FirstName, a.LastName, a.City, a.Country, a.Locale, a.Avatar}
}

func (c Core) bounded() bounded {
	return bounded{c.FirstName.Ptr(), c.LastName.Ptr(), c.City.Ptr(), c.Country.Ptr(), c.Locale.Ptr(), c.Avatar.Ptr()}
}

// checked refuses a Contact's address and the bounded core attributes a write sets, whoever made
// the write (ADR 0107): the address must be one bare address of the contract's length
// (validation.ParseEmail), the names, the city, the locale and the avatar within the contract's
// lengths, and the locale and the avatar of the contract's patterns. The address comes back in its
// Email case.
func checked(email *string, in bounded) (*string, error) {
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
		{fieldname.FirstName, "", in.firstName, contactbounds.NameMaxLength},
		{fieldname.LastName, "", in.lastName, contactbounds.NameMaxLength},
		{fieldname.City, "", in.city, contactbounds.CityMaxLength},
		{fieldname.Country, contactbounds.CountryCodePattern, in.country, len("US")},
		{fieldname.Locale, contactbounds.LocaleTagPattern, in.locale, contactbounds.LocaleMaxLength},
		{fieldname.Avatar, contactbounds.ImageURLPattern, in.avatar, contactbounds.AvatarMaxLength},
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
