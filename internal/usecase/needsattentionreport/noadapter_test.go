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

// noAdapterIDs is the Integrations the items of the no-adapter kind are about.
func noAdapterIDs(items []needsattentionreport.Item) []int64 {
	return lo.FilterMap(items, func(i needsattentionreport.Item, _ int) (int64, bool) {
		return lo.FromPtr(i.Subject).ID, i.Kind == needsattentionreport.KindIntegrationNoInboundAdapter
	})
}

// Fixtures: Acme's enabled Integrations without an Inbound adapter are its default and its login SMTP ones;
// its Test inbox is archived and its SES one is disabled (ADR 0232).
func TestAnEnabledEmailIntegrationWithoutAnInboundAdapterIsADegradedItem(t *testing.T) {
	env := testhelper.Setup(t)

	items := itemsOf(t, env, fixtures.AcmeID)

	ids := noAdapterIDs(items)
	assert.Equal(t, []int64{fixtures.IntegrationAcmeDefaultID, fixtures.IntegrationAcmeSmtpLoginID}, ids)
	item, ok := itemAbout(items, needsattentionreport.KindIntegrationNoInboundAdapter, fixtures.IntegrationAcmeDefaultID)
	require.True(t, ok)
	assert.Equal(t, needsattentionreport.SeverityDegraded, item.Severity)
	assert.Equal(t, needsattentionreport.ObjectIntegration, item.Subject.Type)

	noadapter := itemsOf(t, env, fixtures.NoAdapterID)
	item, ok = itemAbout(noadapter, needsattentionreport.KindIntegrationNoInboundAdapter, fixtures.IntegrationNoAdapterDefaultID)
	require.True(t, ok, "NoAdapter's enabled default names no Inbound adapter")
	assert.Equal(t, needsattentionreport.SeverityDegraded, item.Severity)
}

// Fixtures: Retired's default Integration names an Inbound adapter.
func TestAnIntegrationThatNamesAnInboundAdapterIsNoItem(t *testing.T) {
	env := testhelper.Setup(t)

	ids := noAdapterIDs(itemsOf(t, env, fixtures.RetiredID))

	assert.Empty(t, ids, "Retired's default names an Inbound adapter, its SMS one is no email, its relay is archived")
}

// Fixtures: Acme's SES Integration without an Inbound adapter is disabled, and its Test inbox is archived.
func TestADisabledIntegrationWithoutAnInboundAdapterIsNoItem(t *testing.T) {
	env := testhelper.Setup(t)

	ids := noAdapterIDs(itemsOf(t, env, fixtures.AcmeID))

	assert.Equal(t, []int64{fixtures.IntegrationAcmeDefaultID, fixtures.IntegrationAcmeSmtpLoginID}, ids, "the disabled SES Integration is no item")
}

// An SMS Integration reads its callbacks with its own adapter; one that names none is not what the
// kind is about. Fixtures: Retired's Twilio Integration names no Inbound adapter.
func TestAnSMSIntegrationWithoutAnInboundAdapterIsNoItem(t *testing.T) {
	env := testhelper.Setup(t)

	ids := noAdapterIDs(itemsOf(t, env, fixtures.RetiredID))

	assert.Empty(t, ids, "the SMS Integration without an Inbound adapter is no item")
}

// Fixtures: Globex's Test inbox is enabled and has no Inbound adapter, as does its default SMTP Integration.
func TestTheTestInboxIsNeverAnItemWithoutAnInboundAdapter(t *testing.T) {
	env := testhelper.Setup(t)

	ids := noAdapterIDs(itemsOf(t, env, fixtures.GlobexID))

	assert.Equal(t, []int64{fixtures.IntegrationGlobexID}, ids)
}
