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

// consentStatementItems are the items of a missing Consent statement among the items.
func consentStatementItems(items []siteapi.SiteAttentionItem) []siteapi.SiteAttentionItem {
	return lo.Filter(items, func(i siteapi.SiteAttentionItem, _ int) bool {
		return i.Kind == siteapi.AttentionKindConsentStatementMissing
	})
}

// A Workspace that must still state its Consent statement learns of it in Needs attention before the
// day of a send (ADR 0268). Fixtures: Postless is a saas Workspace with an email Integration, the verified
// address rule off and no statement. The rule excuses nobody from the statement (ADR 0428): a Verified
// address says nothing of consent. UnstatedConfirming has the rule on and no statement.
func TestAMissingConsentStatementNeedsAttention(t *testing.T) {
	for name, tc := range map[string]struct {
		email       string
		workspaceID int64
	}{
		"the verified address rule off": {fixtures.PostlessOwnerEmail, fixtures.PostlessID},
		"the verified address rule on":  {fixtures.UnstatedConfirmingOwnerEmail, fixtures.UnstatedConfirmingID},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, tc.email)
			params := siteapi.SiteAttentionGetParams{WorkspaceID: eid(tc.workspaceID)}

			attention, err := owner.SiteAttentionGet(t.Context(), params)

			require.NoError(t, err)
			missing := consentStatementItems(attention.Items)
			severities := lo.Map(missing, func(i siteapi.SiteAttentionItem, _ int) siteapi.AttentionSeverity { return i.Severity })
			require.Equal(t, []siteapi.AttentionSeverity{siteapi.AttentionSeverityBlocked}, severities)
			assert.Equal(t, int32(1), missing[0].Count)
		})
	}
}

// The item is gone once the statement is made, as StatedConfirming's is. Nothing is asked where the rule says
// nothing is required, and nothing is shown where the Workspace sends no email (ADR 0268): on a self-hosted
// Instance, and without an email Integration (PostlessSms has none and no statement).
func TestNoConsentStatementItemWhereNothingIsAsked(t *testing.T) {
	for name, tc := range map[string]struct {
		mode        config.Mode
		email       string
		workspaceID int64
	}{
		"stated":               {config.ModeSaaS, fixtures.StatedConfirmingOwnerEmail, fixtures.StatedConfirmingID},
		"self-hosted Instance": {config.ModeSelfHosted, fixtures.PostlessOwnerEmail, fixtures.PostlessID},
		"no email Integration": {config.ModeSaaS, fixtures.PostlessSmsOwnerEmail, fixtures.PostlessSmsID},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithMode(tc.mode))
			owner := env.SiteActor(t, tc.email)
			params := siteapi.SiteAttentionGetParams{WorkspaceID: eid(tc.workspaceID)}

			attention, err := owner.SiteAttentionGet(t.Context(), params)

			require.NoError(t, err)
			missing := consentStatementItems(attention.Items)
			assert.Empty(t, missing)
		})
	}
}

// The Workspace itself says the statement is required of it with the rule on too.
func TestTheConsentStatementIsAskedWithTheVerifiedAddressRuleOn(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.UnstatedConfirmingOwnerEmail)
	params := siteapi.SiteWorkspacesGetParams{WorkspaceID: eid(fixtures.UnstatedConfirmingID)}

	workspace, err := owner.SiteWorkspacesGet(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, workspace.RequireVerifiedAddress)
	assert.True(t, workspace.ConsentStatementRequired)
}
