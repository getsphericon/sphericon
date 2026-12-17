package integrations_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/ses"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An SES Integration names a configuration set to route its mail to a dedicated pool. Saving it
// asks SES whether the set exists, best effort: an unknown one saves with a warning, and a check
// that gets no answer saves without one.

// storedSES opens the config an SES Integration of the Workspace ws keeps, as the provider reads it.
func storedSES(t *testing.T, env *testhelper.TestEnv, ws, id int64) ses.Config {
	t.Helper()
	row := env.DB.Scoped(ws).Integration().Query().Where(integration.ID(id)).OnlyX(t.Context())
	plain, err := env.Cipher.Decrypt(row.ConfigEncrypted)
	require.NoError(t, err)
	var c ses.Config
	require.NoError(t, json.Unmarshal(plain, &c))
	return c
}

// editConfig saves the config c of the Integration id of the Workspace ws, on its current revision.
func editConfig(env *testhelper.TestEnv, ws, id int64, c integrations.ConfigInput) error {
	// test writes: Update is the operation under test: every caller asserts what the new config changed
	_, err := testhelper.Module[*integrations.Module](env).Update(context.Background(), env.DB.Scoped(ws), id,
		integrations.UpdateInput{Revision: new(env.Unscoped.Integration.GetX(context.Background(), id).Revision), Config: patch.Set(c)})
	return err
}

func createSESWithSet(t *testing.T, env *testhelper.TestEnv, set string) integrations.View {
	t.Helper()
	// test writes: Create is the save that asks SES whether the set exists
	v, err := testhelper.Module[*integrations.Module](env).Create(t.Context(), env.DB.Scoped(fixtures.AcmeID), integrations.CreateInput{
		Name: "Marketing",
		Config: integrations.ConfigInput{SES: &integrations.SESConfig{
			ConnectionID: fixtures.ConnectionAcmeSesID, From: "news@acme.test", ConfigurationSet: set,
		}},
	})
	require.NoError(t, err)
	return v
}

func TestAnSESIntegrationKeepsItsConfigurationSet(t *testing.T) {
	env := testhelper.Setup(t)

	v := createSESWithSet(t, env, "marketing")

	got := storedSES(t, env, fixtures.AcmeID, v.Row.ID)

	assert.Equal(t, "marketing", v.Config.SES.ConfigurationSet)
	assert.False(t, v.Config.SES.ConfigurationSetMissing)
	assert.Equal(t, "marketing", got.ConfigurationSet, "every send names it")
}

func TestAnUnknownConfigurationSetSavesWithAWarning(t *testing.T) {
	env := testhelper.Setup(t)
	env.SES.SetConfigurationSetMissing(true)

	v := createSESWithSet(t, env, "marketing")

	assert.True(t, v.Config.SES.ConfigurationSetMissing)
	got, err := testhelper.Module[*integrations.Module](env).View(t.Context(), env.DB.Scoped(fixtures.AcmeID), v.Row.ID)
	require.NoError(t, err)
	assert.True(t, got.Config.SES.ConfigurationSetMissing, "the warning stays until a save finds the set")

	env.SES.SetConfigurationSetMissing(false)
	require.NoError(t, editConfig(env, fixtures.AcmeID, v.Row.ID, integrations.ConfigInput{SES: &integrations.SESConfig{
		ConnectionID: fixtures.ConnectionAcmeSesID, From: "news@acme.test", ConfigurationSet: "marketing",
	}}))
	got, err = testhelper.Module[*integrations.Module](env).View(t.Context(), env.DB.Scoped(fixtures.AcmeID), v.Row.ID)
	require.NoError(t, err)
	assert.False(t, got.Config.SES.ConfigurationSetMissing, "a save that finds the set lifts the warning")
}

func TestACheckWithoutAnAnswerSavesWithoutAWarning(t *testing.T) {
	env := testhelper.Setup(t)
	env.SES.SetConfigurationSetErr(errors.New("AccessDeniedException: ses:GetConfigurationSet"))

	v := createSESWithSet(t, env, "marketing")

	assert.Equal(t, "marketing", v.Config.SES.ConfigurationSet)
	assert.False(t, v.Config.SES.ConfigurationSetMissing)
}

func TestAnEditWithoutTheSetClearsIt(t *testing.T) {
	env := testhelper.Setup(t)
	id := int64(fixtures.IntegrationSesSetMissingID)

	require.NoError(t, editConfig(env, fixtures.SesSetMissingID, id, integrations.ConfigInput{SES: &integrations.SESConfig{
		ConnectionID: fixtures.ConnectionSesSetMissingID, From: "news@acme.test",
	}}))

	got := storedSES(t, env, fixtures.SesSetMissingID, id)
	assert.Empty(t, got.ConfigurationSet, "the account's default pool sends again")
	assert.False(t, got.ConfigurationSetMissing)
}

func createSESNamed(t *testing.T, env *testhelper.TestEnv, set string) error {
	t.Helper()
	// test writes: the Create of a set SES would not take is the operation under test
	_, err := testhelper.Module[*integrations.Module](env).Create(t.Context(), env.DB.Scoped(fixtures.AcmeID), integrations.CreateInput{
		Name: "Marketing",
		Config: integrations.ConfigInput{SES: &integrations.SESConfig{
			ConnectionID: fixtures.ConnectionAcmeSesID, From: "news@acme.test", ConfigurationSet: set,
		}},
	})
	return err
}

// A configuration set is named as SES names one: up to 64 letters, digits, hyphens and underscores.
func TestAConfigurationSetSESWouldNotTakeIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	spaced := createSESNamed(t, env, "my set")
	long := createSESNamed(t, env, strings.Repeat("s", 65))
	longest := createSESNamed(t, env, strings.Repeat("s", 64))

	var refusal *validation.RefusalError
	require.ErrorAs(t, spaced, &refusal)
	assert.Equal(t, "config.configurationSet", refusal.Field())
	require.ErrorIs(t, spaced, validation.ErrPatternMismatch)
	require.ErrorAs(t, long, &refusal)
	assert.Equal(t, "config.configurationSet", refusal.Field())
	require.ErrorIs(t, long, validation.ErrTooLong)
	assert.NoError(t, longest)
}
