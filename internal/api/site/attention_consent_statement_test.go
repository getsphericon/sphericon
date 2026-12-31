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
// Workspace with an email Integration, the verified address rule off and no statement.
func TestAMissingConsentStatementNeedsAttentionUntilItIsStated(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.PostlessOwnerEmail)
	id := testhelper.EID[siteapi.EntityID](fixtures.PostlessID)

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
// Workspace sends no email (ADR 0268): on a self-hosted Instance, and without an email
// Integration (PostlessSms has none and no statement).
func TestNoConsentStatementItemWhereNothingIsAsked(t *testing.T) {
	t.Run("self-hosted Instance", func(t *testing.T) {
		env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))

		_, ok := consentStatementItem(attentionOf(t, env.SiteActor(t, fixtures.PostlessOwnerEmail), testhelper.EID[siteapi.EntityID](fixtures.PostlessID)))

		assert.False(t, ok)
	})
	t.Run("no email Integration", func(t *testing.T) {
		env := testhelper.Setup(t)

		_, ok := consentStatementItem(attentionOf(t, env.SiteActor(t, fixtures.PostlessSmsOwnerEmail), testhelper.EID[siteapi.EntityID](fixtures.PostlessSmsID)))

		assert.False(t, ok)
	})
}

// The verified address rule excuses nobody from the statement (ADR 0428): a Verified address says
// nothing of consent. UnstatedConfirming has the rule on and no statement.
func TestTheConsentStatementIsAskedWithTheVerifiedAddressRuleOn(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.UnstatedConfirmingOwnerEmail)
	id := testhelper.EID[siteapi.EntityID](fixtures.UnstatedConfirmingID)

	ws := workspaceOf(t, owner, id)
	_, shown := consentStatementItem(attentionOf(t, owner, id))

	require.True(t, ws.RequireVerifiedAddress)
	assert.True(t, ws.ConsentStatementRequired)
	assert.True(t, shown)
}
