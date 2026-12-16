package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// consentStatementItem is the item of a missing Consent statement among the items, if there is one.
func consentStatementItem(items []siteapi.SiteAttentionItem) (siteapi.SiteAttentionItem, bool) {
	return lo.Find(items, func(i siteapi.SiteAttentionItem) bool { return i.Kind == siteapi.AttentionKindConsentStatementMissing })
}

// A Workspace that must still state its Consent statement learns of it in Needs attention before the
// day of a send (ADR 0268), and the item is gone once it is stated. Fixtures: Postless is a saas
// Workspace with an email Integration, no confirmed opt-in and no statement.
func TestAMissingConsentStatementNeedsAttentionUntilItIsStated(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.PostlessOwnerEmail)
	id := testhelper.EID[siteapi.EntityId](fixtures.PostlessID)

	item, ok := consentStatementItem(attentionOf(t, owner, id))
	require.True(t, ok, "the statement is required and not given")
	assert.Equal(t, siteapi.AttentionSeverityBlocked, item.Severity)
	assert.EqualValues(t, 1, item.Count)

	_, err := stateConsent(t, owner, fixtures.PostlessID)
	require.NoError(t, err)

	_, ok = consentStatementItem(attentionOf(t, owner, id))
	assert.False(t, ok, "stated")
}

// Nothing is asked where the rule says nothing is required, and nothing is shown where the
// Workspace sends no email (ADR 0268): on a self-hosted Instance, under confirmed opt-in, and
// without an email Integration.
func TestNoConsentStatementItemWhereNothingIsAsked(t *testing.T) {
	t.Run("self-hosted Instance", func(t *testing.T) {
		env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))

		_, ok := consentStatementItem(attentionOf(t, env.SiteActor(t, fixtures.PostlessOwnerEmail), testhelper.EID[siteapi.EntityId](fixtures.PostlessID)))

		assert.False(t, ok)
	})
	t.Run("confirmed opt-in", func(t *testing.T) {
		env := testhelper.Setup(t)
		// test writes: confirmed opt-in is the precondition under test: the statement is asked only while it is off
		env.DB.Workspace.UpdateOneID(fixtures.PostlessID).SetRequireConfirmedOptIn(true).ExecX(t.Context())

		_, ok := consentStatementItem(attentionOf(t, env.SiteActor(t, fixtures.PostlessOwnerEmail), testhelper.EID[siteapi.EntityId](fixtures.PostlessID)))

		assert.False(t, ok)
	})
	t.Run("no email Integration", func(t *testing.T) {
		env := testhelper.Setup(t)
		// test writes: Sabre has a Telegram bot and no email Integration; clearing its statement makes the rule ask for one
		env.DB.Workspace.UpdateOneID(fixtures.SabreID).ClearConsentStatedAt().ExecX(t.Context())

		_, ok := consentStatementItem(attentionOf(t, env.SiteActor(t, fixtures.SabreOwnerSueEmail), testhelper.EID[siteapi.EntityId](fixtures.SabreID)))

		assert.False(t, ok)
	})
}
