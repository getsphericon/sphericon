package needsattentionreport_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
)

// noPresetIDs is the Integrations the items of the no-Preset kind are about.
func noPresetIDs(items []needsattentionreport.Item) []int64 {
	return lo.FilterMap(items, func(i needsattentionreport.Item, _ int) (int64, bool) {
		return lo.FromPtr(i.Subject).ID, i.Kind == needsattentionreport.KindIntegrationNoPreset
	})
}

// Fixtures: Acme's enabled Integrations without a Preset are its default and its login SMTP ones;
// its Test inbox is archived and its SES one is disabled (ADR 0232).
func TestAnEnabledEmailIntegrationWithoutAPresetIsADegradedItemUntilAPresetIsSet(t *testing.T) {
	env := testhelper.Setup(t)

	items := itemsOf(t, env, fixtures.AcmeID)

	ids := noPresetIDs(items)
	assert.Equal(t, []int64{fixtures.IntegrationAcmeDefaultID, fixtures.IntegrationAcmeSmtpLoginID}, ids)
	item, ok := itemAbout(items, needsattentionreport.KindIntegrationNoPreset, fixtures.IntegrationAcmeDefaultID)
	require.True(t, ok)
	assert.Equal(t, needsattentionreport.SeverityDegraded, item.Severity)
	assert.Equal(t, needsattentionreport.ObjectIntegration, item.Subject.Type)

	require.NoError(t, env.DB.Scoped(fixtures.AcmeID).Integration().UpdateOneID(fixtures.IntegrationAcmeDefaultID).SetPreset("generic").Exec(t.Context()))

	ids = noPresetIDs(itemsOf(t, env, fixtures.AcmeID))
	assert.Equal(t, []int64{fixtures.IntegrationAcmeSmtpLoginID}, ids)
}

func TestADisabledIntegrationWithoutAPresetIsNoItem(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)
	for _, id := range []int64{fixtures.IntegrationAcmeDefaultID, fixtures.IntegrationAcmeSmtpLoginID} {
		require.NoError(t, acme.Integration().UpdateOneID(id).SetEnabled(false).Exec(t.Context()))
	}

	ids := noPresetIDs(itemsOf(t, env, fixtures.AcmeID))

	assert.Empty(t, ids)
}

// An SMS Integration reads its callbacks with its own Preset; one that names none is not what the
// kind is about.
func TestAnSMSIntegrationWithoutAPresetIsNoItem(t *testing.T) {
	env := testhelper.Setup(t)
	require.NoError(t, env.DB.Scoped(fixtures.AcmeID).Integration().UpdateOneID(fixtures.IntegrationAcmeSmsID).ClearPreset().Exec(t.Context()))

	ids := noPresetIDs(itemsOf(t, env, fixtures.AcmeID))

	assert.NotContains(t, ids, int64(fixtures.IntegrationAcmeSmsID))
}

// Fixtures: Globex's Test inbox is enabled and has no Preset, as does its default SMTP Integration.
func TestTheTestInboxIsNeverAnItemWithoutAPreset(t *testing.T) {
	env := testhelper.Setup(t)

	ids := noPresetIDs(itemsOf(t, env, fixtures.GlobexID))

	assert.Equal(t, []int64{fixtures.IntegrationGlobexID}, ids)
}
