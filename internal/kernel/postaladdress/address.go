package postaladdress

import (
	"regexp"
	"slices"
	"strings"

	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Address is a Workspace's physical mailing address (ADR 0183).
type Address struct {
	Country     string
	Line1       string
	Line2       string
	Line3       string
	Sublocality string
	Locality    string
	Region      string
	PostalCode  string
}

// Normalize trims each field and refuses an address its country cannot use.
func Normalize(a Address) (Address, error) {
	a.Country = strings.TrimSpace(a.Country)
	format, err := FormatFor(a.Country)
	if err != nil {
		return Address{}, validation.RefuseField(validation.Nested(fieldname.PostalAddress, fieldname.Country), "postaladdress: unknown country", i18n.ErrorsPostalAddressUnknownCountry)
	}
	var refusals []error
	for _, field := range []struct {
		name  string
		value *string
	}{
		{fieldname.Line1, &a.Line1},
		{fieldname.Line2, &a.Line2},
		{fieldname.Line3, &a.Line3},
		{fieldname.Sublocality, &a.Sublocality},
		{fieldname.Locality, &a.Locality},
		{fieldname.Region, &a.Region},
		{fieldname.PostalCode, &a.PostalCode},
	} {
		v := strings.TrimSpace(*field.value)
		*field.value = v
		var key i18n.ID
		switch {
		case v == "" && slices.Contains(format.Required, field.name):
			key = i18n.ErrorsPostalAddressFieldRequired
		case v != "" && !slices.Contains(format.Fields, field.name):
			key = i18n.ErrorsPostalAddressFieldUnused
		case field.name == fieldname.Region && v != "" && len(format.Regions) > 0 && !slices.ContainsFunc(format.Regions, func(r Region) bool { return r.Code == v }):
			key = i18n.ErrorsPostalAddressRegionUnknown
		default:
			continue
		}
		refusals = append(refusals, validation.RefuseField(validation.Nested(fieldname.PostalAddress, field.name), "postaladdress: invalid "+field.name, key))
	}
	return a, validation.Fields(refusals...)
}

// HasPostalCodeWarning reports whether a saved address falls outside its country's usual pattern.
func (a *Address) HasPostalCodeWarning() bool {
	if a.PostalCode == "" {
		return false
	}
	format, err := FormatFor(a.Country)
	if err != nil || format.PostalCodePattern == nil {
		return false
	}
	matches, err := regexp.MatchString(*format.PostalCodePattern, a.PostalCode)
	return err == nil && !matches
}
