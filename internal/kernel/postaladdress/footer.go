package postaladdress

import (
	"html"

	"github.com/bojanz/address"
)

// FooterHTML writes the address in its country's Latin layout, with the English country name last.
// A Workspace with no address contributes no markup to the footer.
func (a *Address) FooterHTML() string {
	if a == nil {
		return ""
	}
	formatter := address.NewFormatter(address.NewLocale("en-Latn"))
	formatter.WrapperElement = "span"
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
