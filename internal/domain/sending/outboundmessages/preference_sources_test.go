package outboundmessages_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// The sources of a Destination are those whose message was sent to it: a skipped or a failed one names none.
func TestPreferenceSourcesRequireSentMessages(t *testing.T) {
	env := testhelper.Setup(t)
	scope := scoped.New(env.DB, fixtures.BrightpathID)
	welcome := sendingsource.Automation(fixtures.AutomationBrightpathWelcomeSeriesID)
	for _, scenario := range []struct {
		name, destination string
		received          bool
	}{
		{name: "skipped", destination: fixtures.BrightpathContactSofiaEmail},
		{name: "failed", destination: fixtures.BrightpathContactLucasEmail},
		{name: "sent", destination: fixtures.BrightpathContactAmaraEmail, received: true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			history, err := outboundmessages.NewMessages().DestinationHistory(t.Context(), scope, channels.Email, scenario.destination)
			require.NoError(t, err)
			assert.Equal(t, scenario.received, lo.Contains(history.Sources, welcome))
		})
	}
}
