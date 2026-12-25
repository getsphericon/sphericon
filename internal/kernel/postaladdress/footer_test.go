package postaladdress_test

import (
	"html"
	"regexp"
	"strings"
	"testing"

	"github.com/bojanz/address"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/postaladdress"
)

var tag = regexp.MustCompile(`<[^>]*>`)

// linesOf reads the footer's HTML the way a recipient reads it: one line per <br>.
func linesOf(t *testing.T, markup string) []string {
	t.Helper()
	parts := regexp.MustCompile(`<br>`).Split(markup, -1)
	lines := make([]string, 0, len(parts))
	for _, l := range parts {
		lines = append(lines, strings.TrimSpace(html.UnescapeString(tag.ReplaceAllString(l, ""))))
	}
	return lines
}

func TestFooterHTMLWritesTheCountrysOwnLayout(t *testing.T) {
	for _, tc := range []struct {
		name string
		addr postaladdress.Address
		want []string
	}{
		{"United States", postaladdress.Address{Country: "US", Line1: "100 Market Street", Locality: "Springfield", Region: "IL", PostalCode: "62701"},
			[]string{"100 Market Street", "Springfield, IL 62701", "United States"}},
		{"Germany", postaladdress.Address{Country: "DE", Line1: "Hauptstraße 5", Locality: "Berlin", PostalCode: "10115"},
			[]string{"Hauptstraße 5", "10115 Berlin", "Deutschland"}},
		{"United Kingdom", postaladdress.Address{Country: "GB", Line1: "1 High St", Locality: "London", PostalCode: "SW1A 1AA"},
			[]string{"1 High St", "London", "SW1A 1AA", "United Kingdom"}},
		{"Brazil", postaladdress.Address{Country: "BR", Line1: "Rua A 10", Sublocality: "Centro", Locality: "São Paulo", Region: "SP", PostalCode: "01000-000"},
			[]string{"Rua A 10", "Centro", "São Paulo-SP", "01000-000", "Brasil"}},
		{"Japan, reverse order, region as typed", postaladdress.Address{Country: "JP", Line1: "1-1 Chiyoda", Locality: "Chiyoda-ku", Region: "Tokyo", PostalCode: "100-0001"},
			[]string{"日本", "〒100-0001", "TokyoChiyoda-ku", "1-1 Chiyoda"}}, //nolint:gosmopolitan // the test asserts the native-script layout
		{"China", postaladdress.Address{Country: "CN", Line1: "1 Jianguomen", Locality: "Beijing", Region: "Beijing", PostalCode: "100000"},
			[]string{"中国", "100000", "BeijingBeijing", "1 Jianguomen"}}, //nolint:gosmopolitan // the test asserts the native-script layout
		{"a line stays escaped", postaladdress.Address{Country: "US", Line1: "Acme <b>Inc</b>", Locality: "X", Region: "IL", PostalCode: "62701"},
			[]string{"Acme <b>Inc</b>", "X, IL 62701", "United States"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			markup := tc.addr.FooterHTML()
			got := linesOf(t, markup)
			assert.Equal(t, tc.want, got)
			assert.NotContains(t, markup, "<b>")
		})
	}
}

var countryLine = regexp.MustCompile(`<span class="country"[^>]*>([^<]*)</span>`)

// countryOf is the country line of the footer's markup, as a recipient reads it.
func countryOf(t *testing.T, markup string) string {
	t.Helper()
	m := countryLine.FindStringSubmatch(markup)
	require.NotNil(t, m, "no country line in %q", markup)
	return strings.TrimSpace(html.UnescapeString(m[1]))
}

// The country is named in its own language wherever the language data has it.
func TestFooterHTMLNamesTheCountryInItsOwnLanguage(t *testing.T) {
	for code, want := range map[string]string{
		"DE": "Deutschland",
		"JP": "日本", //nolint:gosmopolitan // the test asserts the native-script name
		"FR": "France",
		"ES": "España",
		"IT": "Italia",
		"RU": "Россия",
		"US": "United States",
	} {
		a := postaladdress.Address{Country: code, Line1: "x"}
		got := countryOf(t, a.FooterHTML())
		assert.Equal(t, want, got, code)
	}
}

func TestFooterHTMLNamesEveryCountry(t *testing.T) {
	for _, code := range address.GetCountryCodes() {
		a := postaladdress.Address{Country: code, Line1: "x"}
		country := countryOf(t, a.FooterHTML())
		assert.NotEmpty(t, country, "the country line of %s", code)
		lines := linesOf(t, a.FooterHTML())
		require.NotEmpty(t, lines, code)
		assert.NotEmpty(t, strings.TrimSpace(lines[0]+lines[len(lines)-1]), code)
		for _, l := range lines {
			assert.NotEmpty(t, l, code)
		}
	}
}

func TestFooterHTMLOfNoAddressIsEmpty(t *testing.T) {
	var a *postaladdress.Address
	assert.Empty(t, a.FooterHTML())
}

// On one line the address is the same fields in the same order, the layout's lines joined by a
// comma and a space, with no markup.
func TestFooterLineHTMLJoinsTheLayoutsLines(t *testing.T) {
	for _, tc := range []struct {
		name string
		addr postaladdress.Address
		want string
	}{
		{"United States", postaladdress.Address{Country: "US", Line1: "100 Market Street", Line2: "Suite 4", Locality: "Springfield", Region: "IL", PostalCode: "62701"},
			"100 Market Street, Suite 4, Springfield, IL 62701, United States"},
		{"Japan, the country first", postaladdress.Address{Country: "JP", Line1: "1-1 Chiyoda", Locality: "Chiyoda-ku", Region: "Tokyo", PostalCode: "100-0001"},
			"日本, 〒100-0001, TokyoChiyoda-ku, 1-1 Chiyoda"}, //nolint:gosmopolitan // the test asserts the native-script layout
		{"markup characters", postaladdress.Address{Country: "US", Line1: `Acme <b>"Inc" & Co</b>`, Locality: "X", Region: "IL", PostalCode: "62701"},
			"Acme &lt;b&gt;&#34;Inc&#34; &amp; Co&lt;/b&gt;, X, IL 62701, United States"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.addr.FooterLineHTML())
		})
	}
}

func TestFooterLineHTMLIsOneLineForEveryCountry(t *testing.T) {
	for _, code := range address.GetCountryCodes() {
		a := postaladdress.Address{Country: code, Line1: "x", Locality: "y"}
		line := a.FooterLineHTML()
		assert.NotContains(t, line, "<", code)
		assert.NotContains(t, line, "\n", code)
		for part := range strings.SplitSeq(line, ", ") {
			assert.NotEmpty(t, strings.TrimSpace(part), code)
		}
	}
}

func TestFooterLineHTMLOfNoAddressIsEmpty(t *testing.T) {
	var a *postaladdress.Address
	assert.Empty(t, a.FooterLineHTML())
}
