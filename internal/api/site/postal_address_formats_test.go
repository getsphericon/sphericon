package site_test

import (
	"net/http"
	"testing"

	"github.com/bojanz/address"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSitePostalAddressFormat(t *testing.T) {
	c := testhelper.Setup(t).SiteActor(t, fixtures.OwnerJohnEmail)
	us, err := c.SitePostalAddressFormatsGet(t.Context(), siteapi.SitePostalAddressFormatsGetParams{Country: "US"})
	require.NoError(t, err)
	assert.Equal(t, []siteapi.PostalAddressField{siteapi.PostalAddressFieldLine1, siteapi.PostalAddressFieldLine2, siteapi.PostalAddressFieldLine3, siteapi.PostalAddressFieldLocality, siteapi.PostalAddressFieldRegion, siteapi.PostalAddressFieldPostalCode}, us.Fields)
	assert.Equal(t, []siteapi.PostalAddressField{siteapi.PostalAddressFieldLine1, siteapi.PostalAddressFieldLocality, siteapi.PostalAddressFieldRegion, siteapi.PostalAddressFieldPostalCode}, us.Required)
	assert.Contains(t, us.Regions, siteapi.PostalAddressRegion{Code: "CA", Name: "California"})
	require.True(t, us.PostalCodePattern.Set)
	assert.Regexp(t, us.PostalCodePattern.Value, "94103-1234")
	assert.NotRegexp(t, us.PostalCodePattern.Value, "x94103")

	gb, err := c.SitePostalAddressFormatsGet(t.Context(), siteapi.SitePostalAddressFormatsGetParams{Country: "GB"})
	require.NoError(t, err)
	assert.Regexp(t, gb.PostalCodePattern.Value, "SW1A 1AA")
	assert.NotRegexp(t, gb.PostalCodePattern.Value, "xSW1A 1AA")

	is, err := c.SitePostalAddressFormatsGet(t.Context(), siteapi.SitePostalAddressFormatsGetParams{Country: "IS"})
	require.NoError(t, err)
	assert.Equal(t, []siteapi.PostalAddressField{siteapi.PostalAddressFieldLine1}, is.Required)

	hk, err := c.SitePostalAddressFormatsGet(t.Context(), siteapi.SitePostalAddressFormatsGetParams{Country: "HK"})
	require.NoError(t, err)
	assert.NotContains(t, hk.Fields, siteapi.PostalAddressFieldPostalCode)
	assert.False(t, hk.PostalCodePattern.Set)

	ao, err := c.SitePostalAddressFormatsGet(t.Context(), siteapi.SitePostalAddressFormatsGetParams{Country: "AO"})
	require.NoError(t, err)
	assert.Equal(t, []siteapi.PostalAddressField{siteapi.PostalAddressFieldLine1, siteapi.PostalAddressFieldLine2, siteapi.PostalAddressFieldLine3, siteapi.PostalAddressFieldLocality}, ao.Fields)

	_, err = c.SitePostalAddressFormatsGet(t.Context(), siteapi.SitePostalAddressFormatsGetParams{Country: "ZZ"})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSitePostalAddressCountries(t *testing.T) {
	c := testhelper.Setup(t).SiteActor(t, fixtures.OwnerJohnEmail)
	countries, err := c.SitePostalAddressFormatsListCountries(t.Context())
	require.NoError(t, err)
	codes := make([]string, 0, len(countries.Items))
	for _, country := range countries.Items {
		codes = append(codes, string(country.Code))
		assert.NotEmpty(t, country.Name)
	}
	assert.ElementsMatch(t, address.GetCountryCodes(), codes)
	assert.Contains(t, countries.Items, siteapi.PostalAddressCountry{Code: "DE", Name: "Germany"})
}
