package frequencycap_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

const (
	bostonNumber = "+16175550142"
	berlinNumber = "+49301234567"
)

// A country's row outranks the Channel's for a number of that country, and one with no maximum
// removes the cap there. Both Workspaces cap SMS at three a day; Germany's row is one an hour in
// Globex and sets no maximum in DomUncapped (fixtures/frequency_caps.yml).
func TestTheRowOfACountryHoldsItsNumbersAndTheChannelsTheOthers(t *testing.T) {
	daily := frequencycap.Standing{Cap: frequencycap.Cap{Max: 3, Period: 24 * time.Hour}, Capped: true}
	for name, tc := range map[string]struct {
		workspace int64
		berlin    frequencycap.Standing
	}{
		"a cap of its own": {fixtures.GlobexID, frequencycap.Standing{Cap: frequencycap.Cap{Max: 1, Period: time.Hour}, Capped: true}},
		"no maximum":       {fixtures.DomUncappedID, frequencycap.Standing{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			got, err := testhelper.Module[*frequencycap.Module](env).Probe(t.Context(), scoped.New(env.DB, tc.workspace),
				frequencycap.ProbeInput{Channel: channels.SMS, Destinations: []string{berlinNumber, bostonNumber}, At: env.FixturesNow()})

			require.NoError(t, err)
			assert.Equal(t, frequencycap.Standings{berlinNumber: tc.berlin, bostonNumber: daily}, got)
		})
	}
}
