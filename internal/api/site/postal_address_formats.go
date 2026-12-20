package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/postaladdress"
)

func (h *Handlers) SitePostalAddressFormatsListCountries(context.Context) (*siteapi.PostalAddressCountries, error) {
	return mapper.PostalAddressCountriesPage(pagination.Whole(postaladdress.Countries(h.locale))), nil
}

func (h *Handlers) SitePostalAddressFormatsGet(_ context.Context, params siteapi.SitePostalAddressFormatsGetParams) (*siteapi.PostalAddressFormat, error) {
	format, err := postaladdress.FormatFor(string(params.Country))
	if err != nil {
		return nil, err
	}
	return new(mapper.PostalFormat(format)), nil
}
