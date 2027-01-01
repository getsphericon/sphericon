package site_test

import (
	"slices"
	"testing"

	"github.com/bojanz/address"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSitePostalAddressFormatIsItsCountrys(t *testing.T) {
	lines := []siteapi.PostalAddressField{siteapi.PostalAddressFieldLine1, siteapi.PostalAddressFieldLine2, siteapi.PostalAddressFieldLine3}
	with := func(rest ...siteapi.PostalAddressField) []siteapi.PostalAddressField {
		return append(slices.Clone(lines), rest...)
	}
	for name, tc := range map[string]struct {
		country          siteapi.CountryCode
		fields, required []siteapi.PostalAddressField
		taken, refused   string
	}{
		"the US": {
			country:  "US",
			fields:   with(siteapi.PostalAddressFieldLocality, siteapi.PostalAddressFieldRegion, siteapi.PostalAddressFieldPostalCode),
			required: []siteapi.PostalAddressField{siteapi.PostalAddressFieldLine1, siteapi.PostalAddressFieldLocality, siteapi.PostalAddressFieldRegion, siteapi.PostalAddressFieldPostalCode},
			taken:    "94103-1234", refused: "x94103",
		},
		"the UK": {
			country:  "GB",
			fields:   with(siteapi.PostalAddressFieldLocality, siteapi.PostalAddressFieldPostalCode),
			required: []siteapi.PostalAddressField{siteapi.PostalAddressFieldLine1, siteapi.PostalAddressFieldLocality, siteapi.PostalAddressFieldPostalCode},
			taken:    "SW1A 1AA", refused: "xSW1A 1AA",
		},
		"Iceland, which requires the first line alone": {
			country:  "IS",
			fields:   with(siteapi.PostalAddressFieldPostalCode, siteapi.PostalAddressFieldLocality),
			required: []siteapi.PostalAddressField{siteapi.PostalAddressFieldLine1},
			taken:    "320", refused: "x320",
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SitePostalAddressFormatsGetParams{Country: tc.country}

			format, err := john.SitePostalAddressFormatsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.fields, format.Fields)
			assert.Equal(t, tc.required, format.Required)
			assert.Regexp(t, format.PostalCodePattern.Value, tc.taken)
			assert.NotRegexp(t, format.PostalCodePattern.Value, tc.refused)
		})
	}
}

func TestSitePostalAddressFormatNamesTheRegions(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SitePostalAddressFormatsGetParams{Country: "US"}

	format, err := john.SitePostalAddressFormatsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Contains(t, format.Regions, siteapi.PostalAddressRegion{Code: "CA", Name: "California"})
}

// Hong Kong and Angola have no postal codes: the layout has neither the field nor a pattern for it.
func TestSitePostalAddressFormatOfACountryWithoutPostalCodes(t *testing.T) {
	lines := []siteapi.PostalAddressField{siteapi.PostalAddressFieldLine1, siteapi.PostalAddressFieldLine2, siteapi.PostalAddressFieldLine3}
	for country, rest := range map[siteapi.CountryCode][]siteapi.PostalAddressField{
		"HK": {siteapi.PostalAddressFieldLocality, siteapi.PostalAddressFieldRegion},
		"AO": {siteapi.PostalAddressFieldLocality},
	} {
		t.Run(string(country), func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SitePostalAddressFormatsGetParams{Country: country}

			format, err := john.SitePostalAddressFormatsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, append(slices.Clone(lines), rest...), format.Fields)
			assert.False(t, format.PostalCodePattern.Set)
		})
	}
}

func TestSitePostalAddressCountriesAreEveryCountryByName(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	countries, err := john.SitePostalAddressFormatsListCountries(t.Context())

	require.NoError(t, err)
	codes := lo.Map(countries.Items, func(c siteapi.PostalAddressCountry, _ int) string { return string(c.Code) })
	assert.ElementsMatch(t, address.GetCountryCodes(), codes)
	unnamed := lo.Filter(countries.Items, func(c siteapi.PostalAddressCountry, _ int) bool { return c.Name == "" })
	assert.Empty(t, unnamed)
	assert.Contains(t, countries.Items, siteapi.PostalAddressCountry{Code: "DE", Name: "Germany"})
}
