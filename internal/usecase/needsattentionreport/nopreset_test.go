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

// Fixtures: Acme's default Integration is an enabled SMTP one with no Preset; its Test inbox is
// archived and its SES one is disabled (ADR 0232).
func TestAnEnabledEmailIntegrationWithoutAPresetIsADegradedItemUntilAPresetIsSet(t *testing.T) {
	env := testhelper.Setup(t)

	items := itemsOf(t, env, fixtures.AcmeID)

	item, ok := itemAbout(items, needsattentionreport.KindIntegrationNoPreset, fixtures.IntegrationAcmeDefaultID)
	require.True(t, ok)
	assert.Equal(t, needsattentionreport.SeverityDegraded, item.Severity)
	assert.Equal(t, needsattentionreport.ObjectIntegration, item.Subject.Type)

	require.NoError(t, env.DB.Scoped(fixtures.AcmeID).Integration().UpdateOneID(fixtures.IntegrationAcmeDefaultID).SetPreset("generic").Exec(t.Context()))

	items = itemsOf(t, env, fixtures.AcmeID)
	_, ok = itemAbout(items, needsattentionreport.KindIntegrationNoPreset, fixtures.IntegrationAcmeDefaultID)
	assert.False(t, ok)
}

func TestADisabledIntegrationWithoutAPresetIsNoItem(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)
	for _, id := range noPresetIDs(itemsOf(t, env, fixtures.AcmeID)) {
		require.NoError(t, acme.Integration().UpdateOneID(id).SetEnabled(false).Exec(t.Context()))
	}

	items := itemsOf(t, env, fixtures.AcmeID)

	assert.NotContains(t, kinds(items), needsattentionreport.KindIntegrationNoPreset)
}

// Fixtures: Globex's Test inbox is enabled and has no Preset, as does its default SMTP Integration.
func TestTheTestInboxIsNeverAnItemWithoutAPreset(t *testing.T) {
	env := testhelper.Setup(t)

	items := itemsOf(t, env, fixtures.GlobexID)

	assert.NotEmpty(t, noPresetIDs(items), "its default SMTP Integration is one")
	assert.NotContains(t, noPresetIDs(items), fixtures.IntegrationGlobexInboxID)
}
