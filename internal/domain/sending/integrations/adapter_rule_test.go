package integrations_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
)

// A Telegram Integration reads its callbacks with the telegram adapter, and a Twilio one with the
// twilio adapter; no other Integration reads with either (ADR 0254).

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
	// test writes: Update is the operation under test: every caller asserts the adapter it stores or refuses
	return testhelper.Module[*integrations.Module](env).Update(t.Context(), env.DB.Scoped(fixtures.AcmeID), id, in)
}

// A Twilio Integration reads its callbacks with the twilio Inbound adapter, which it keeps for life:
// it takes no other adapter, and cannot lose it.
func TestATwilioIntegrationKeepsItsAdapter(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := edit(t, env, fixtures.IntegrationAcmeSmsID, integrations.UpdateInput{Inbound: patch.Clear[inbound.Settings]()})

	field, text := refusal(t, err)
	assert.Equal(t, "inbound", field)
	assert.Equal(t, "integrations: errors.inbound_adapter_fixed", text)
}

func TestATwilioIntegrationTakesNoOtherAdapter(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := edit(t, env, fixtures.IntegrationAcmeSmsID, integrations.UpdateInput{Inbound: patch.Set[inbound.Settings](inbound.SESSettings{Form: inbound.SESSNSForm{Topic: "arn:aws:sns:eu-west-1:123456789012:acme-ses-events"}})})

	field, text := refusal(t, err)
	assert.Equal(t, "inbound.adapter", field)
	assert.Equal(t, "integrations: errors.inbound_adapter_not_taken", text)
}

func TestNoOtherIntegrationTakesTheTwilioAdapter(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := edit(t, env, fixtures.IntegrationAcmeDefaultID, integrations.UpdateInput{Inbound: patch.Set[inbound.Settings](inbound.TwilioSettings{AuthToken: inbound.NewSecret("mine")})})

	field, text := refusal(t, err)
	assert.Equal(t, "inbound.adapter", field)
	assert.Equal(t, "integrations: errors.inbound_adapter_not_taken", text)
}

// A Twilio Integration that sends with its Auth Token is created reading its callbacks with the
// twilio adapter, signed with that token, though the write names no adapter.
func TestATwilioIntegrationIsCreatedWithTheTwilioAdapter(t *testing.T) {
	env := testhelper.Setup(t)
	account := env.Twilio.AddAccount()
	env.Twilio.AddNumber(account, testhelper.TwilioNumber)

	// test writes: the Create is the operation under test
	view, err := testhelper.Module[*integrations.Module](env).Create(t.Context(), env.DB.Scoped(fixtures.AcmeID), integrations.CreateInput{
		Name: "SMS",
		Config: integrations.ConfigInput{Twilio: &integrations.TwilioConfig{
			AccountSID: account.SID, Secret: account.AuthToken, From: testhelper.TwilioNumber,
		}},
	})

	require.NoError(t, err)
	assert.Equal(t, inboundadapter.Twilio, view.Inbound.Settings.Adapter())
	assert.Equal(t, []inbound.SecretName{inbound.SecretNameAuthToken}, view.Inbound.SecretsSet)
}
