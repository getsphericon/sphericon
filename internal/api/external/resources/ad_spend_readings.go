package resources

import (
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspendreadings"
)

// AdSpendReading is the reading of a Connection's ad spend as the contract shows it, null while it is off.
func AdSpendReading(c Converter, reading adspendreadings.Reading) *externalapi.AdSpendReading {
	if !reading.TurnedOn {
		return &externalapi.AdSpendReading{Reading: externalapi.NilAdSpendReadingSettings{Null: true}}
	}
	return &externalapi.AdSpendReading{Reading: externalapi.NewNilAdSpendReadingSettings(c.AdSpendReadingToResource(reading))}
}
