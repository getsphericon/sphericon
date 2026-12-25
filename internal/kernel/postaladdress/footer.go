package postaladdress

import (
	"html"
	"regexp"
	"strings"

	"github.com/bojanz/address"
	"golang.org/x/text/language"
	"golang.org/x/text/language/display"
)

// FooterHTML writes the address as its country writes it (ADR 0255): one line per line of the
// country's own format, in its order, the fields as the person typed them (a region picked from
// the list shows in the country's own script, no field is converted to another), and the country
// named in its own language, or in English where the language data has no own name for the country
// (ownCountryName). A Workspace with no address contributes no markup.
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

// markup matches a tag of the formatter's output. Every value in it is escaped, so no field holds
// one.
var markup = regexp.MustCompile(`<[^>]*>`)

// FooterLineHTML writes FooterHTML's address on one line: the same lines, joined by a comma and a
// space, as escaped text with no markup, so the text part of an email keeps it on one line too.
// The library's formatter writes only HTML and separates its lines with <br>, so the lines are read
// back from that markup.
func (a *Address) FooterLineHTML() string {
	var lines []string
	for line := range strings.SplitSeq(a.FooterHTML(), "<br>") {
		if text := strings.Join(strings.Fields(markup.ReplaceAllString(line, "")), " "); text != "" {
			lines = append(lines, text)
		}
	}
	return strings.Join(lines, ", ")
}

// ownCountryName is the region's name in its primary language. Where the language data has no name
// the region's English name stands in, so a name is never empty: the footer goes out in a message,
// where what the app words itself is English (ADR 0381).
func ownCountryName(code string) string {
	region, err := language.ParseRegion(code)
	if err != nil {
		return address.GetCountryNames()[code]
	}
	if base, conf := language.Make("und-" + code).Base(); conf != language.No {
		if name := regionName(display.Regions(language.Make(base.String())), region); name != "" {
			return name
		}
	}
	if name := regionName(display.Regions(language.English), region); name != "" {
		return name
	}
	return address.GetCountryNames()[code]
}

// regionName is the region's name in the namer's language, "" when the language data has none.
func regionName(namer display.Namer, region language.Region) string {
	if namer == nil {
		return ""
	}
	return namer.Name(region)
}
