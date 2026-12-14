package postaladdress

import (
	"html"

	"github.com/bojanz/address"
	"golang.org/x/text/language"
	"golang.org/x/text/language/display"
)

// FooterHTML writes the address as its country writes it (ADR 0255): one line per line of the
// country's own format, in its order, the fields as the person typed them (a region picked from
// the list shows in the country's own script, no field is converted to another), and the country
// named in its own language. It takes no locale of the Instance. A Workspace with no address
// contributes no markup.
func (a *Address) FooterHTML() string {
	if a == nil {
		return ""
	}
	format := address.GetFormat(a.Country)
	formatter := address.NewFormatter(format.Locale)
	formatter.WrapperElement = "span"
	formatter.CountryMapper = func(code string, _ address.Locale) string { return ownCountryName(code) }
	return formatter.Format(address.Address{
		// The formatter escapes all address lines, but inserts the country code verbatim in an attribute.
		CountryCode: html.EscapeString(a.Country),
		Line1:       a.Line1,
		Line2:       a.Line2,
		Line3:       a.Line3,
		Sublocality: a.Sublocality,
		Locality:    a.Locality,
		Region:      a.Region,
		PostalCode:  a.PostalCode,
	})
}

// ownCountryName is the region's name in its primary language. Where the language data has no name
// the English one stands in (English is the only language of the Instance), so a name is never empty.
func ownCountryName(code string) string {
	region, err := language.ParseRegion(code)
	if err != nil {
		return address.GetCountryNames()[code]
	}
	if base, conf := language.Make("und-" + code).Base(); conf != language.No {
		if namer := display.Regions(language.Make(base.String())); namer != nil {
			if name := namer.Name(region); name != "" {
				return name
			}
		}
	}
	if name := display.English.Regions().Name(region); name != "" {
		return name
	}
	return address.GetCountryNames()[code]
}
