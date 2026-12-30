package external_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Contact created via `data_source` gave no consent, so no Automation mails it until a
// Confirmation is recorded, though the Workspace does not require confirmed opt-in.
func TestAnAutomationDoesNotMailAContactCreatedViaADataSourceWithNoConfirmation(t *testing.T) {
	env := connectWhatsApp(t)
	c := automationClient(t, env)
	ctx := t.Context()
	a := createAutomation(ctx, t, c, testhelper.ExternalTrigger("cart_abandoned"), emailStep(t, "Still there?"))
	err := publishAutomation(ctx, c, a)
	require.NoError(t, err)

	// test writes: the Event of an unknown address creates the Contact and enrolls it.
	err = testhelper.RecordEvents(ctx, env.ExternalScoped(t, apitokens.ScopeEventsWrite), &externalapi.RecordEventsInput{
		Events: []externalapi.EventInput{{Action: "cart_abandoned", Email: externalapi.NewOptNilEmailAddress("created-by-an-event@example.com")}},
	})
	require.NoError(t, err)
	runTriggered(t, env)
	contact := exportOf(t, env.TestEnv, "created-by-an-event@example.com").Contact

	messages := messagesOf(t, env, a.ID)
	assert.Equal(t, externalapi.ContactCreatedViaDataSource, contact.CreatedVia)
	assert.Equal(t, []string{"email skipped no_confirmation"}, messages)
}
