package postaladdress_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/kernel/postaladdress"
)

// A postal code is held to its country's pattern without regard to case, as the address library
// matches it: a British code typed in lower case is the same code.
func TestPostalCodeWarning(t *testing.T) {
	for name, tc := range map[string]struct {
		address postaladdress.Address
		warns   bool
	}{
		"a code in the pattern":            {postaladdress.Address{Country: "GB", PostalCode: "SW1A 1AA"}, false},
		"a code in the pattern, lowercase": {postaladdress.Address{Country: "GB", PostalCode: "sw1a 1aa"}, false},
		"a Canadian code, lowercase":       {postaladdress.Address{Country: "CA", PostalCode: "k1a 0b1"}, false},
		"a code outside the pattern":       {postaladdress.Address{Country: "US", PostalCode: "x94103"}, true},
		"no code":                          {postaladdress.Address{Country: "GB"}, false},
		"a country without a pattern":      {postaladdress.Address{Country: "HK", PostalCode: "anything"}, false},
	} {
		t.Run(name, func(t *testing.T) {
			warns := tc.address.HasPostalCodeWarning()
			assert.Equal(t, tc.warns, warns)
		})
	}
}
