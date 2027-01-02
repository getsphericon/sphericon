package callbackinterpretation_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/binding"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A user who deleted their account is out of reach, which is no opt-out.
func TestADeactivatedUserLosesTheBindingAndHasNoOptOut(t *testing.T) {
	env := testhelper.Setup(t)
	row := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationJlTgBobBotAID)
	user := fixtures.BindingJlTgBobBobDestination
	// Telegram sends no update for a deleted account (a send learns it), so the fact is handed to the
	// interpreter as an adapter would hand it.
	res := inboundfacts.Result{ReachabilityChanges: []inboundfacts.ReachabilityChange{
		{ID: "1", Destination: user, Reachable: false, Reason: inboundfacts.Deactivated},
	}}

	// test writes: interpreting the deactivation is the transition whose effects the test checks.
	err := callbackinterpretation.New(env.Bus, testhelper.Module[*integrations.Ingest](env), testhelper.Module[*outboundmessages.Module](env), bindings.NewChats(env.Bus, time.Now), testhelper.Module[*contacts.Module](env), time.Now).Interpret(t.Context(), events.Ingest(scoped.New(env.DB, fixtures.JlTgBobID)), callbackinterpretation.InterpretInput{Integration: row, Adapter: inboundadapter.Adapter("telegram"), Result: res})

	require.NoError(t, err)
	bound := env.Unscoped.Binding.Query().Where(binding.WorkspaceID(fixtures.JlTgBobID), binding.Destination(user)).AllX(t.Context())
	assert.Empty(t, bound)
	env.QueuedOne(t, systemevent.TelegramUnbound, map[string]any{"contactId": fixtures.ContactJlTgBobBobID, "via": "gone"})
	optOuts := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.ChannelEQ(channels.Telegram), unsubscribe.Destination(user)).IDsX(t.Context())
	assert.Empty(t, optOuts)
	unsubscribed := env.QueuedMatching(t, systemevent.TelegramUnsubscribed, nil)
	assert.Empty(t, unsubscribed)
}
