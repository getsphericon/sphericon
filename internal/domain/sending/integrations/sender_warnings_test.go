package integrations_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// A sender whose use schema marks a setting as checked asks the account's Provider about it when
// it is saved, best effort: a setting the Provider does not know saves with a warning, and a check
// that gets no answer saves without one.

func createSESWithSet(t *testing.T, env *testhelper.TestEnv, set string) integrations.View {
	t.Helper()
	// test writes: Create is the save that asks the Provider whether the setting exists
	v, err := testhelper.Module[*integrations.Module](env).Create(t.Context(), scoped.New(env.DB, fixtures.AcmeID), integrations.CreateInput{
		Name:   "Marketing",
		Config: emailSender(providers.ID("ses"), fixtures.ConnectionAcmeSesID, "news@acme.test", "configurationSet", set),
	})
	require.NoError(t, err)
	return v
}

func TestASenderKeepsTheSettingTheProviderKnows(t *testing.T) {
	env := testhelper.Setup(t)

	v := createSESWithSet(t, env, "marketing")

	assert.Equal(t, "marketing", v.Config.Generic.Values["configurationSet"])
	assert.Empty(t, v.Config.Generic.Warnings)
}

func TestASettingTheProviderDoesNotKnowSavesWithAWarning(t *testing.T) {
	env := testhelper.Setup(t)
	env.SES.SetConfigurationSetMissing(true)
	want := []connections.CheckWarning{{Code: connections.WarningSettingNotFound, Property: "configurationSet"}}

	v := createSESWithSet(t, env, "marketing")

	assert.Equal(t, want, v.Config.Generic.Warnings)
	got, err := testhelper.Module[*integrations.Module](env).View(t.Context(), scoped.New(env.DB, fixtures.AcmeID), v.Row.ID)
	require.NoError(t, err)
	assert.Equal(t, want, got.Config.Generic.Warnings, "the warning stays until a save finds the setting")

	env.SES.SetConfigurationSetMissing(false)
	require.NoError(t, editConfig(env, fixtures.AcmeID, v.Row.ID, emailSender(providers.ID("ses"), fixtures.ConnectionAcmeSesID, "news@acme.test", "configurationSet", "marketing")))
	got, err = testhelper.Module[*integrations.Module](env).View(t.Context(), scoped.New(env.DB, fixtures.AcmeID), v.Row.ID)
	require.NoError(t, err)
	assert.Empty(t, got.Config.Generic.Warnings, "a save that finds the setting lifts the warning")
}

func TestACheckWithoutAnAnswerSavesWithoutAWarning(t *testing.T) {
	env := testhelper.Setup(t)
	env.SES.SetConfigurationSetErr(errors.New("AccessDeniedException: ses:GetConfigurationSet"))

	v := createSESWithSet(t, env, "marketing")

	assert.Equal(t, "marketing", v.Config.Generic.Values["configurationSet"])
	assert.Empty(t, v.Config.Generic.Warnings)
}

func TestAnEditWithoutTheSettingClearsIt(t *testing.T) {
	env := testhelper.Setup(t)
	id := int64(fixtures.IntegrationSesSetMissingID)

	require.NoError(t, editConfig(env, fixtures.SesSetMissingID, id, emailSender(providers.ID("ses"), fixtures.ConnectionSesSetMissingID, "news@acme.test")))

	got, err := testhelper.Module[*integrations.Module](env).View(t.Context(), scoped.New(env.DB, fixtures.SesSetMissingID), id)
	require.NoError(t, err)
	assert.NotContains(t, got.Config.Generic.Values, "configurationSet", "the account's default pool sends again")
	assert.Empty(t, got.Config.Generic.Warnings)
}
