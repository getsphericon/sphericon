package channelstop_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// An opt-out names how it was made, and a value that is no way of stopping is refused before
// anything is written.
func TestAnEmailStopRefusesAWayOfStoppingThatIsNone(t *testing.T) {
	env := testhelper.Setup(t)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	stops := testhelper.Module[*channelstop.Module](env)
	address, err := emailaddress.Parse(fixtures.ContactAliceEmail)
	require.NoError(t, err)

	_, err = stops.StopEmail(t.Context(), acme, channelstop.EmailStop{Destination: address, Source: sendingsource.Everything(), Via: "carrier-pigeon"})

	assert.ErrorContains(t, err, "is no way of stopping")
}
