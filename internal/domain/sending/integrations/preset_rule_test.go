package integrations_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Telegram or Twilio Integration reads its callbacks with a Preset fixed to its provider, and no
// other Integration reads with either. These hold the rule on every write that names a Preset.

// refusal is the refusal err is, as its field and the key of its message.
func refusal(t *testing.T, err error) (field, text string) {
	t.Helper()
	r, ok := errors.AsType[*validation.RefusalError](err)
	require.True(t, ok, "got %v", err)
	return r.Field(), r.Error()
}

// edit applies in to the Acme Integration id, on its current revision.
func edit(t *testing.T, env *testhelper.TestEnv, id int64, in integrations.UpdateInput) (integrations.View, error) {
	t.Helper()
	in.Revision = new(env.Unscoped.Integration.GetX(t.Context(), id).Revision)
	// test writes: Update is the operation under test: every caller asserts the preset and params it stores or refuses
	return testhelper.Module[*integrations.Module](env).Update(t.Context(), env.DB.Scoped(fixtures.AcmeID), id, in)
}

// A Telegram Integration takes no Preset when it is created, not even its own: the app sets it up.
func TestATelegramIntegrationIsCreatedNamingNoPreset(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the refused Create is the operation under test
	_, err := testhelper.Module[*integrations.Module](env).Create(t.Context(), env.DB.Scoped(fixtures.AcmeID), integrations.CreateInput{
		Name:   "Bot",
		Config: integrations.ConfigInput{Telegram: &integrations.TelegramConfig{Token: "7001:AAfixturetokenacmebot00000000000000"}},
		Preset: new("telegram"),
	})

	field, text := refusal(t, err)
	assert.Equal(t, "preset", field)
	assert.Equal(t, "integrations: errors.integration_telegram_preset_fixed", text)
}

// An edit that sends a Telegram Integration's Preset back as it read it changes nothing.
func TestATelegramIntegrationKeepsItsPresetSentBack(t *testing.T) {
	env := testhelper.Setup(t)

	view, err := edit(t, env, fixtures.IntegrationAcmeTelegramID, integrations.UpdateInput{Preset: patch.Set("telegram")})

	require.NoError(t, err)
	assert.Equal(t, "telegram", *view.Row.Preset)
}

// An edit takes no params for a Telegram Integration: its one param is the webhook's secret, which
// the app generates.
func TestATelegramIntegrationTakesNoParamsOnAnEdit(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := edit(t, env, fixtures.IntegrationAcmeTelegramID, integrations.UpdateInput{Params: patch.Set(map[string]any{"secret": "mine"})})

	field, text := refusal(t, err)
	assert.Equal(t, "preset", field)
	assert.Equal(t, "integrations: errors.integration_telegram_preset_fixed", text)
}

// A Twilio Integration's Preset is not removed.
func TestATwilioIntegrationKeepsItsPreset(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := edit(t, env, fixtures.IntegrationAcmeSmsID, integrations.UpdateInput{Preset: patch.Clear[string]()})

	field, text := refusal(t, err)
	assert.Equal(t, "preset", field)
	assert.Equal(t, "integrations: errors.integration_twilio_preset_fixed", text)
}

// An email Integration is not edited onto the telegram Preset, as it is not created with it.
func TestAnEmailIntegrationIsNotEditedOntoTheTelegramPreset(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := edit(t, env, fixtures.IntegrationAcmeDefaultID, integrations.UpdateInput{
		Preset: patch.Set("telegram"), Params: patch.Set(map[string]any{"secret": "mine"}),
	})

	field, text := refusal(t, err)
	assert.Equal(t, "preset", field)
	assert.Equal(t, "integrations: errors.integration_preset_telegram_only", text)
}

// An email Integration is not edited onto the twilio Preset, as it is not created with it.
func TestAnEmailIntegrationIsNotEditedOntoTheTwilioPreset(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := edit(t, env, fixtures.IntegrationAcmeDefaultID, integrations.UpdateInput{
		Preset: patch.Set("twilio"), Params: patch.Set(map[string]any{"auth_token": "mine"}),
	})

	field, text := refusal(t, err)
	assert.Equal(t, "preset", field)
	assert.Equal(t, "integrations: errors.integration_preset_twilio_only", text)
}
