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
func TestAnEnabledEmailIntegrationWithoutAPresetIsADegradedItem(t *testing.T) {
	env := testhelper.Setup(t)

	items := itemsOf(t, env, fixtures.AcmeID)

	ids := noPresetIDs(items)
	assert.Equal(t, []int64{fixtures.IntegrationAcmeDefaultID, fixtures.IntegrationAcmeSmtpLoginID}, ids)
	item, ok := itemAbout(items, needsattentionreport.KindIntegrationNoPreset, fixtures.IntegrationAcmeDefaultID)
	require.True(t, ok)
	assert.Equal(t, needsattentionreport.SeverityDegraded, item.Severity)
	assert.Equal(t, needsattentionreport.ObjectIntegration, item.Subject.Type)

	presetless := itemsOf(t, env, fixtures.PresetlessID)
	item, ok = itemAbout(presetless, needsattentionreport.KindIntegrationNoPreset, fixtures.IntegrationPresetlessDefaultID)
	require.True(t, ok, "Presetless's enabled default names no Preset")
	assert.Equal(t, needsattentionreport.SeverityDegraded, item.Severity)
}

// Fixtures: Retired's default Integration names a Preset.
func TestAnIntegrationThatNamesAPresetIsNoItem(t *testing.T) {
	env := testhelper.Setup(t)

	ids := noPresetIDs(itemsOf(t, env, fixtures.RetiredID))

	assert.Empty(t, ids, "Retired's default names a Preset, its SMS one is no email, its relay is archived")
}

// Fixtures: Acme's SES Integration without a Preset is disabled, and its Test inbox is archived.
func TestADisabledIntegrationWithoutAPresetIsNoItem(t *testing.T) {
	env := testhelper.Setup(t)

	ids := noPresetIDs(itemsOf(t, env, fixtures.AcmeID))

	assert.Equal(t, []int64{fixtures.IntegrationAcmeDefaultID, fixtures.IntegrationAcmeSmtpLoginID}, ids, "the disabled SES Integration is no item")
}

// An SMS Integration reads its callbacks with its own Preset; one that names none is not what the
// kind is about. Fixtures: Retired's Twilio Integration names no Preset.
func TestAnSMSIntegrationWithoutAPresetIsNoItem(t *testing.T) {
	env := testhelper.Setup(t)

	ids := noPresetIDs(itemsOf(t, env, fixtures.RetiredID))

	assert.Empty(t, ids, "the SMS Integration without a Preset is no item")
}

// Fixtures: Globex's Test inbox is enabled and has no Preset, as does its default SMTP Integration.
func TestTheTestInboxIsNeverAnItemWithoutAPreset(t *testing.T) {
	env := testhelper.Setup(t)

	ids := noPresetIDs(itemsOf(t, env, fixtures.GlobexID))

	assert.Equal(t, []int64{fixtures.IntegrationGlobexID}, ids)
}
