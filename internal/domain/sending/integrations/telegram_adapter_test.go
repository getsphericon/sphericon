package integrations_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
)

// A Telegram Integration reads its bot's updates with the `telegram` Inbound adapter (ADR 0254),
// whose secret token the app generates; it takes no other adapter, and no other Integration takes
// this one. These hold the rule on every write that names an adapter.

func TestATelegramIntegrationReadsWithTheTelegramAdapter(t *testing.T) {
	env := testhelper.Setup(t)

	view, err := edit(t, env, fixtures.IntegrationAcmeTelegramID, integrations.UpdateInput{})

	require.NoError(t, err)
	require.NotNil(t, view.Inbound)
	assert.Equal(t, inboundadapter.Adapter("telegram"), view.Inbound.Settings.Adapter)
	assert.Equal(t, []string{"secret"}, view.Inbound.SecretsSet)
}

// An edit that sends the adapter back as it read it changes nothing: the secret token stays the
// one the bot's webhook was registered with.
func TestATelegramIntegrationKeepsItsSecretWhenItsAdapterIsSentBack(t *testing.T) {
	env := testhelper.Setup(t)
	mod := testhelper.Module[*integrations.Module](env)

	view, err := edit(t, env, fixtures.IntegrationAcmeTelegramID, integrations.UpdateInput{
		Inbound: patch.Set[inbound.Input](inbound.Input{Adapter: "telegram"}),
	})

	require.NoError(t, err)
	settings, err := mod.InboundSettings(view.Row)
	require.NoError(t, err)
	assert.Equal(t, inbound.NewSecret("fixture-acme-webhook-secret"), settings.Secrets["secret"])
}

func TestATelegramIntegrationTakesNoOtherAdapter(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := edit(t, env, fixtures.IntegrationAcmeTelegramID, integrations.UpdateInput{
		Inbound: patch.Set[inbound.Input](inbound.Input{Adapter: inboundadapter.SNS, Values: map[string]string{"topic": "arn:aws:sns:eu-west-1:123456789012:acme-ses-events"}}),
	})

	field, text := refusal(t, err)
	assert.Equal(t, "inbound.adapter", field)
	assert.Equal(t, "integrations: errors.inbound_adapter_not_taken", text)
}

func TestATelegramIntegrationKeepsItsAdapter(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := edit(t, env, fixtures.IntegrationAcmeTelegramID, integrations.UpdateInput{Inbound: patch.Clear[inbound.Input]()})

	field, text := refusal(t, err)
	assert.Equal(t, "inbound", field)
	assert.Equal(t, "integrations: errors.inbound_adapter_fixed", text)
}

func TestATelegramIntegrationIsCreatedNamingNoAdapterOtherThanItsOwn(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the refused Create is the operation under test
	_, err := testhelper.Module[*integrations.Module](env).Create(t.Context(), env.DB.Scoped(fixtures.AcmeID), integrations.CreateInput{
		Name:    "Bot",
		Config:  integrations.ConfigInput{Telegram: &integrations.TelegramConfig{}},
		Inbound: inbound.Input{Adapter: inboundadapter.Postmark, Values: map[string]string{"user": "hook", "password": "feedback-secret"}},
	})

	field, text := refusal(t, err)
	assert.Equal(t, "inbound.adapter", field)
	assert.Equal(t, "integrations: errors.inbound_adapter_not_taken", text)
}

func TestNoOtherIntegrationTakesTheTelegramAdapter(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := edit(t, env, fixtures.IntegrationAcmeDefaultID, integrations.UpdateInput{
		Inbound: patch.Set[inbound.Input](inbound.Input{Adapter: "telegram"}),
	})

	field, text := refusal(t, err)
	assert.Equal(t, "inbound.adapter", field)
	assert.Equal(t, "integrations: errors.inbound_adapter_not_taken", text)
}
