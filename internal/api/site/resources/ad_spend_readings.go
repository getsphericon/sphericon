package resources

import (
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspendreadings"
)

// AdSpendReading is the reading of a Connection's ad spend as the contract shows it, null while it is off.
func AdSpendReading(c Converter, reading adspendreadings.Reading) *siteapi.SiteAdSpendReading {
	if !reading.TurnedOn {
		return &siteapi.SiteAdSpendReading{Reading: siteapi.NilSiteAdSpendReadingSettings{Null: true}}
	}
	return &siteapi.SiteAdSpendReading{Reading: siteapi.NewNilSiteAdSpendReadingSettings(c.AdSpendReadingToResource(reading))}
}
