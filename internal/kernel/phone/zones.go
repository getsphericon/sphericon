package phone

import (
	"bufio"
	_ "embed"
	"slices"
	"strings"
	"sync"

	"github.com/nyaruka/phonenumbers/v2"
	"github.com/nyaruka/phonenumbers/v2/timezone"
)

// zoneTab is IANA's zone.tab (public domain), copied as it is from the time zone database 2026f:
// each row names a zone and the one country it lies in. It is the one source of every zone of a
// country, which the phone number library does not give. Refresh it from a newer tzdata release
// (its zone.tab), never by hand.
//
//go:embed zone.tab
var zoneTab string

// countryZones is zoneTab read: the zones of each country, by its ISO 3166-1 alpha-2 code, in the
// order of the table.
var countryZones = sync.OnceValue(func() map[string][]string {
	out := map[string][]string{}
	rows := bufio.NewScanner(strings.NewReader(zoneTab))
	for rows.Scan() {
		row := rows.Text()
		if row == "" || strings.HasPrefix(row, "#") {
			continue
		}
		// country code, coordinates, zone, comments
		cols := strings.Split(row, "\t")
		if len(cols) >= 3 {
			out[cols[0]] = append(out[cols[0]], cols[2])
		}
	}
	return out
})

// Zones is the IANA time zones the E.164 number may be in (ADR 0134): those the phone number
// library maps the number's prefix to, or, when it maps the prefix to none, every zone of the
// number's country. The library maps none when it knows no zone of the number, and when it knows
// only its calling code: its answer is then every zone of each country sharing the code (all of
// +1's, from Guam to Bermuda, for a US toll-free number), not the number's own. A country the zone
// table does not list keeps the library's answer. A number of no country whose prefix maps none,
// or one that does not parse, is in none.
func Zones(number string) []string {
	n, err := phonenumbers.Parse(number, "")
	if err != nil {
		return nil
	}
	zones, err := timezone.GetTimeZonesForGeographicalNumber(n)
	if err != nil {
		return nil
	}
	known := !slices.Equal(zones, []string{timezone.Unknown})
	if known && !callingCodeOnly(zones, n.GetCountryCode()) {
		return zones
	}
	if country, ok := countryZones()[countryOf(n)]; ok {
		return slices.Clone(country)
	}
	if known {
		return zones
	}
	return nil
}

// callingCodeOnly reports whether zones are those the library keeps for the calling code itself:
// what it answers for a number none of whose longer prefixes it maps.
func callingCodeOnly(zones []string, code int32) bool {
	byCode := callingCodeZones(code)
	return byCode != nil && slices.Equal(zones, byCode)
}

// byCallingCode holds every answer of lookupCallingCodeZones, by calling code: it parses example
// numbers, and a Broadcast's window asks for every Contact with a phone. A parsed number's code is
// one the library knows, so the map is bounded.
var byCallingCode sync.Map

// callingCodeZones is the zones the library keeps for the calling code, nil when it is not asked
// for them. The result is shared: a caller does not change it.
func callingCodeZones(code int32) []string {
	if v, ok := byCallingCode.Load(code); ok {
		if zones, ok := v.([]string); ok {
			return zones
		}
	}
	zones := lookupCallingCodeZones(code)
	byCallingCode.Store(code, zones)
	return zones
}

// lookupCallingCodeZones asks the library for the zones of the calling code. The library gives that
// answer by itself only for a non-geographical number (upstream's PhoneNumberToTimeZonesMapper), so
// it is asked with an example of one from the code's main country. A code with no such example is
// one country's alone, whose zones the library's answer already is.
func lookupCallingCodeZones(code int32) []string {
	region := phonenumbers.GetRegionCodeForCountryCode(int(code))
	for _, kind := range nonGeographicalTypes {
		example := phonenumbers.GetExampleNumberForTypeInRegion(region, kind)
		if example == nil || phonenumbers.IsNumberGeographical(example) {
			continue
		}
		byCode, err := timezone.GetTimeZonesForNumber(example)
		if err != nil {
			return nil
		}
		return byCode
	}
	return nil
}

// nonGeographicalTypes are the number types that may belong to no place of their country; a mobile
// number does in some countries only.
var nonGeographicalTypes = []phonenumbers.PhoneNumberType{
	phonenumbers.TOLL_FREE, phonenumbers.PREMIUM_RATE, phonenumbers.SHARED_COST, phonenumbers.UAN,
	phonenumbers.PERSONAL_NUMBER, phonenumbers.VOIP, phonenumbers.PAGER, phonenumbers.MOBILE,
}
