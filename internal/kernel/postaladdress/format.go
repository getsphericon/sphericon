// Package postaladdress describes a Workspace's Postal address in the format of its country.
package postaladdress

import (
	"github.com/bojanz/address"
	"golang.org/x/text/language"
	"golang.org/x/text/language/display"

	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Country and Region are the choices shown in the console.
type Country struct {
	Code string
	Name string
}

type Region struct {
	Code string
	Name string
}

// Countries returns every country the address library knows, in code order.
func Countries(locale string) []Country {
	names := address.GetCountryNames()
	localized := display.Regions(language.Make(locale))
	countries := make([]Country, 0, len(names))
	for _, code := range address.GetCountryCodes() {
		name := names[code]
		if region, err := language.ParseRegion(code); locale != "en" && localized != nil && err == nil {
			if translated := localized.Name(region); translated != "" {
				name = translated
			}
		}
		countries = append(countries, Country{Code: code, Name: name})
	}
	return countries
}

type Format struct {
	Fields            []string
	Required          []string
	Regions           []Region
	PostalCodePattern *string
}

var fieldNames = map[address.Field]string{
	address.FieldLine1:       fieldname.Line1,
	address.FieldLine2:       fieldname.Line2,
	address.FieldLine3:       fieldname.Line3,
	address.FieldSublocality: fieldname.Sublocality,
	address.FieldLocality:    fieldname.Locality,
	address.FieldRegion:      fieldname.Region,
	address.FieldPostalCode:  fieldname.PostalCode,
}

var ErrUnknownCountry = validation.NotFound("postaladdress: unknown country", i18n.ErrorsPostalAddressUnknownCountry)

// FormatFor applies the country's layout and the requirement for a first address line in every country.
func FormatFor(country string) (Format, error) {
	if country == "" || !address.CheckCountryCode(country) {
		return Format{}, ErrUnknownCountry
	}
	source := address.GetFormat(country)
	var format Format
	// Addresses always use the format's Latin layout (spec #1731).
	layout := source.Layout
	for i := 0; i+1 < len(layout); i++ {
		if layout[i] != '%' {
			continue
		}
		field := address.Field(layout[i+1 : i+2])
		name, used := fieldNames[field]
		if !used {
			continue
		}
		format.Fields = append(format.Fields, name)
		if field == address.FieldLine1 || source.IsRequired(field) {
			format.Required = append(format.Required, name)
		}
	}
	regions := source.Regions
	for _, code := range regions.Keys() {
		name, _ := regions.Get(code)
		format.Regions = append(format.Regions, Region{Code: code, Name: name})
	}
	if source.PostalCodePattern != "" {
		// Matched without regard to case, as the library's CheckPostalCode does.
		format.PostalCodePattern = new(source.PostalCodeValidationPattern())
	}
	return format, nil
}
